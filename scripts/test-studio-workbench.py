"""Exercise the visual capability editors, real checks, portable export and local models."""

import argparse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from pathlib import Path
import shutil
import subprocess
import tempfile
from threading import Thread
from urllib.parse import urlsplit
from playwright.sync_api import expect, sync_playwright

repo = Path(__file__).resolve().parents[1]
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--binary", type=Path, default=repo / "bin/guardgo")
parser.add_argument("--compat-binary", type=Path)
parser.add_argument("--screenshots", type=Path)
opt = parser.parse_args()
binary = opt.binary.resolve()
if opt.screenshots:
    opt.screenshots.mkdir(parents=True, exist_ok=True)


class LocalModel(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def reply(self, obj):
        body = json.dumps(obj).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if (
            self.path != "/v1/models"
            or self.headers.get("Authorization") != "Bearer sample-local-key"
        ):
            self.send_error(401)
            return
        self.reply({"data": [{"id": "tiny-chat"}, {"id": "tiny-embedding"}]})

    def do_POST(self):
        if self.headers.get("Authorization") != "Bearer sample-local-key":
            self.send_error(401)
            return
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.path == "/v1/chat/completions":
            assert body["model"] == "tiny-chat"
            self.reply(
                {
                    "choices": [
                        {
                            "message": {
                                "content": json.dumps(
                                    {
                                        "summary": "Inspect the bookshop boundaries.",
                                        "suggestions": [],
                                        "uncertainty": ["Small example."],
                                    }
                                )
                            }
                        }
                    ]
                }
            )
        elif self.path == "/v1/embeddings":
            assert body["model"] == "tiny-embedding"
            self.reply(
                {
                    "data": [
                        {"index": i, "embedding": [1, 1 + i * 0.01, 2]}
                        for i in range(len(body["input"]))
                    ]
                }
            )
        else:
            self.send_error(404)


def git(root, *args):
    return subprocess.check_output(["git", "-C", str(root), *args], text=True)


def validate(policy):
    for tool in filter(None, [binary, opt.compat_binary]):
        cmd = subprocess.run(
            [tool, "validate-policy", "--config", policy],
            capture_output=True,
            text=True,
        )
        assert cmd.returncode == 0, cmd.stderr


def shot(page, name):
    if opt.screenshots:
        page.screenshot(path=str(opt.screenshots / (name + ".png")))


with tempfile.TemporaryDirectory() as work, sync_playwright() as pw:
    work = Path(work)
    root = work / "bookshop"
    shutil.copytree(repo / "examples/studio-workbench", root)
    git(root, "init", "-q")
    git(root, "add", "-A")
    git(
        root,
        "-c",
        "user.name=Studio Test",
        "-c",
        "user.email=test@example.invalid",
        "commit",
        "-qm",
        "Base",
    )
    active = (root / ".guardgo.json").read_bytes()
    proc = subprocess.Popen(
        [binary, "studio", "--root", root, "--serve", "--view", "workbench"],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
        text=True,
    )
    model = ThreadingHTTPServer(("127.0.0.1", 0), LocalModel)
    Thread(target=model.serve_forever, daemon=True).start()
    try:
        url = proc.stdout.readline().strip()
        browser = pw.chromium.launch()
        page = browser.new_page(
            viewport={"width": 1280, "height": 920}, accept_downloads=True
        )
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("dialog", lambda d: d.accept())
        L = page.locator
        btn = lambda name: page.get_by_role("button", name=name, exact=True)
        page.goto(url)
        expect(L("#wb-title")).to_have_text("What do you want to do?")
        shot(page, "capabilities")

        def table():
            if not L("#workbench-section").is_visible():
                L('[data-tab="workbench"]').click()
            if L("#wb-back").is_visible():
                L("#wb-back").click()
            L("#wb-search").fill("")
            btn("Show all").click()

        def card(c):
            table()
            L('[data-capability="' + c + '"]').click()

        def edit(c):
            card(c)
            L("#wb-detail .primary").first.click()

        def save():
            L("#wb-submit").click()
            if L("#wb-dialog").is_visible() and L("#wb-error").inner_text():
                raise AssertionError(L("#wb-error").inner_text())
            expect(L("#wb-dialog")).not_to_be_visible()

        def tool(c, op):
            card(c)
            L("#wb-operation").select_option(op)

        def run(result):
            L("#wb-tool-run").click()
            expect(L("#wb-tool-output")).to_contain_text(result, timeout=14000)

        # Every catalog entry opens on the public-facing nav and every tool
        # operation can render, including with an empty rule collection.
        table()
        ids = page.evaluate("studioCatalog.cards.map(c=>c.id)")
        for cid in ids:
            card(cid)
            actions = page.evaluate("id=>studioCatalog.byId[id].actions||[]", cid)
            for op in actions:
                L("#wb-operation").select_option(op)
                if op not in ("task-builder", "fixture-builder"):
                    expect(L("#wb-copy-command")).to_have_count(1)
        assert not errors, errors

        # The matrix edits a real directed rule, including disconnection and undo.
        card("layers")
        edge = btn("app may import domain")
        expect(edge).to_have_attribute("aria-pressed", "true")
        edge.click()
        expect(edge).to_have_attribute("aria-pressed", "false")
        btn("Undo last change").click()
        expect(edge).to_have_attribute("aria-pressed", "true")
        btn("Add layer").click()
        L("#wb-name").fill("api")
        L("#wb-paths").fill("src/api/**")
        L("#wb-paths").press("Enter")
        page.get_by_role("checkbox", name="domain", exact=True).check()
        save()
        expect(btn("api may import domain")).to_have_attribute("aria-pressed", "true")
        shot(page, "architecture-matrix")
        # A filename convention can be tried before it enters the draft.
        edit("file_rules")
        namebox = L('#wb-fields [data-field="name_regex"]')
        namebox.locator("summary").click()
        example = namebox.get_by_role("textbox", name="Example for Allowed filename")
        example.fill("NewBook.py")
        namebox.get_by_role("button", name="Try example").click()
        expect(namebox.get_by_role("status")).to_contain_text("Does not match")
        example.fill("new-book.py")
        namebox.get_by_role("button", name="Try example").click()
        expect(namebox.get_by_role("status")).to_have_text("Matches the allowed name.")
        fmt = namebox.get_by_role("combobox")
        fmt.select_option("regex")
        L("#wb-name_regex").fill("(?=x)")
        L("#wb-submit").click()
        expect(L("#wb-error")).to_contain_text("error parsing regexp")
        fmt.select_option("underscores")
        L("#wb-message").fill("Use snake case for Python modules.")
        scope = L('#wb-fields [data-field="paths"]').first
        scope.get_by_role("button", name="Remove **", exact=True).click()
        L("#wb-paths").fill("src/*.py")
        L("#wb-paths").press("Enter")
        # Scope picker can navigate the live tree without typing a glob.
        scope.get_by_role("button", name="Pick from project").click()
        scope.get_by_role("button", name="Use src/", exact=True).click()
        expect(scope).to_contain_text("src/**")
        save()
        edit("quality")
        btn("Start with warnings").click()
        L("#wb-quality-max_file_lines").fill("150")
        save()
        edit("analysis")
        L("#wb-analysis-forbid_dynamic_imports").check()
        save()
        # Compose a component and nested content condition with no raw policy.
        edit("component_contracts")
        btn("README in each feature").click()
        L("#wb-fields summary").filter(has_text="Naming, content and isolation").click()
        btn("Add content rule").click()
        nested = L('[data-field="content"] .wb-nested details').first
        nested.locator('[data-field="require_regex"] input').fill("Getting started")
        nested.locator('[data-field="require_regex"] input').press("Enter")
        save()
        edit("standards")
        btn("Block an import").click()
        save()
        # Check chips preserve command argument boundaries and embedded spaces.
        edit("validation_checks")
        btn("Python tests").click()
        L("#wb-command").fill("tests with spaces")
        L("#wb-command").press("Enter")
        save()
        assert (
            page.evaluate("draft.validation_checks.at(-1).command.at(-1)")
            == "tests with spaces"
        )
        # Save then verify the exact artifact with both CLIs, including actual rule diagnosis.
        L("#save-now").click()
        expect(L("#notice")).to_contain_text("Saved draft")
        draft_path = root / ".guardgo/local/draft.json"
        validate(draft_path)
        assert (root / ".guardgo.json").read_bytes() == active
        for b in filter(None, [binary, opt.compat_binary]):
            got = subprocess.run(
                [
                    b,
                    "check",
                    "--root",
                    root,
                    "--static-only",
                    "--config",
                    draft_path,
                    "--format",
                    "json",
                ],
                text=True,
                capture_output=True,
            )
            assert got.returncode in (0, 1), got.stderr
            assert any(
                d["rule"] == "CUSTOM.TODO"
                for d in json.loads(got.stdout)["diagnostics"]
            )
        L("#test-now").click()
        finding = L(".scan-row").filter(has_text="CUSTOM.TODO")
        expect(finding).to_be_visible()
        finding.get_by_role("button", name="Create an exception").click()
        expect(L("#wb-fingerprint")).not_to_have_value("")
        L("#wb-reason").fill("Track the pricing follow-up.")
        L("#wb-expires").fill("2099-12-31")
        save()
        L("#test-now").click()
        expect(L(".scan-row").filter(has_text="CUSTOM.TODO")).to_contain_text("Waived")
        # Search, compare a real staged change, download a report.
        tool("reuse", "similar")
        L("#wb-tool-query").fill("book price")
        run("book_price")
        tool("explore", "doctor")
        run("Tool readiness")
        tool("review", "git-check")
        (root / "README.md").write_text("staged change\n")
        git(root, "add", "README.md")
        (root / "README.md").write_text("unstaged text\n")
        L("#wb-tool-mode").select_option("staged")
        run("GOV.PROTECTED")
        tool("review", "simulate")
        run("unchanged")
        tool("review", "report")
        L("#wb-tool-mode").select_option("json")
        run("Report ready")
        with page.expect_download() as downloaded:
            btn("Download JSON report").click()
        dest = work / downloaded.value.suggested_filename
        downloaded.value.save_as(dest)
        rep = json.loads(dest.read_text())
        assert rep["context"]["static_only"]
        # Task scope, retained form edits, exact JSON download and fixture plan.
        tool("runner", "task-builder")
        L("#wb-art-public_key").fill("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
        L("#wb-art-changed").fill("outside.txt")
        L("#wb-art-changed").press("Enter")
        btn("Try sample changes").click()
        expect(L("#wb-tool-output")).to_contain_text("break the task scope")
        L("#wb-operation").select_option("mcp")
        L("#wb-operation").select_option("task-builder")
        expect(L("#wb-art-public_key")).not_to_have_value("")
        with page.expect_download() as downloaded:
            btn("Download task").click()
        dest = work / "task.json"
        downloaded.value.save_as(dest)
        assert json.loads(dest.read_text())["allowed_paths"] == ["src/**", "docs/**"]
        tool("review", "fixture-builder")
        btn("Validate fixture plan").click()
        expect(L("#wb-tool-output")).to_contain_text("plan is valid")
        # Authenticated local discovery, advice and embeddings. Credentials must
        # never be written into command previews, downloads or project policy.
        tool("models", "models")
        L("#wb-tool-endpoint").fill(f"http://127.0.0.1:{model.server_port}/v1")
        L("#wb-tool-api_key").fill("sample-local-key")
        run("tiny-chat")
        L("#wb-operation").select_option("brain")
        btn("Find available models").click()
        page.get_by_role("combobox", name="Discovered models").select_option(
            "tiny-chat"
        )
        run("Inspect the bookshop boundaries")
        expect(L(".wb-code")).not_to_contain_text("sample-local-key")
        L("#wb-operation").select_option("semantic")
        L("#wb-tool-model").fill("tiny-embedding")
        L("#wb-tool-query").fill("book price")
        run("book_price")
        assert "sample-local-key" not in page.evaluate("JSON.stringify(draft)")
        # Hostile-looking text is a single, quoted shell argument. Studio never
        # executes prepared commands or forwards the entered token to a new URL.
        import shlex

        phrase = "Alice's book $(echo example)"
        L("#wb-tool-query").fill(phrase)
        argv = shlex.split(L(".wb-code").text_content())
        assert "--query" in argv and argv[argv.index("--query") + 1] == phrase, argv
        L("#wb-tool-endpoint").fill("http://127.0.0.1:12345/v1")
        expect(L("#wb-tool-api_key")).to_have_value("")
        L("#save-now").click()
        expect(L("#notice")).to_contain_text("Saved draft")
        validate(draft_path)
        page.reload()
        expect(L("#wb-title")).to_be_visible()
        # Real phone viewport, tap-sized navigation, usable horizontal matrix.
        page.set_viewport_size({"width": 390, "height": 844})
        L("#mobile-destination").select_option("workbench")
        btn("Show all").click()
        L('[data-capability="layers"]').click()
        expect(btn("api may import domain")).to_be_visible()
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        shot(page, "architecture-mobile")
        # Start a second browser draft from a minimal imported policy. Studio
        # can enable a parser from inside the layer form without detouring.
        clean = browser.new_page(viewport={"width": 1100, "height": 820})
        clean.on("dialog", lambda d: d.accept())
        clean.on("pageerror", lambda e: errors.append(str(e)))
        clean.goto(url)
        C = clean.locator
        C('[data-tab="files"]').click()
        C("#import-file").set_input_files(
            {
                "name": "minimal.json",
                "mimeType": "application/json",
                "buffer": b'{"version":1,"project":"Minimal"}',
            }
        )
        expect(C("#notice")).to_contain_text("Imported minimal.json")
        C('[data-tab="workbench"]').click()
        clean.get_by_role("button", name="Show all", exact=True).click()
        C('[data-capability="layers"]').click()
        clean.get_by_role("button", name="Add layer", exact=True).click()
        C("#wb-name").fill("books")
        C("#wb-paths").fill("src/domain/**")
        C("#wb-paths").press("Enter")
        expect(clean.get_by_role("checkbox", name="Python", exact=True)).to_be_checked()
        expect(C("#wb-edit-preview")).to_contain_text("books covers src/domain/**")
        C("#wb-submit").click()
        expect(C("#wb-dialog")).not_to_be_visible()
        assert clean.evaluate("draft.analysis.languages") == ["python"]
        C("#wb-back").click()
        C('[data-capability="review"]').click()
        C("#wb-operation").select_option("policy-diff")
        C("#wb-tool-run").click()
        expect(C("#wb-tool-output")).to_contain_text("Changes from the project policy")
        expect(C("#wb-tool-output")).to_contain_text("Added books")
        clean.close()
        # Portable HTML uses the same controls without contacting a server.
        offline = work / "portable.html"
        subprocess.run(
            [binary, "studio", "--root", root, "--out", offline],
            check=True,
            capture_output=True,
        )
        off = browser.new_page(accept_downloads=True)
        requests = []
        off.on(
            "request",
            lambda r: requests.append(r.url)
            if urlsplit(r.url).scheme in ("http", "https")
            else None,
        )
        off.on("pageerror", lambda e: errors.append(str(e)))
        off.goto(offline.as_uri() + "#workbench")
        off.get_by_role("button", name="Show all", exact=True).click()
        off.locator('[data-capability="quality"]').click()
        off.get_by_role("button", name="Edit settings").click()
        off.locator("#wb-quality-max_file_lines").fill("220")
        off.locator("#wb-submit").click()
        with off.expect_download() as downloaded:
            off.locator("#download").click()
        export = work / "export.json"
        downloaded.value.save_as(export)
        validate(export)
        assert json.loads(export.read_text())["quality"]["max_file_lines"] == 220
        assert not requests and not errors, (requests, errors)
        browser.close()
    finally:
        proc.terminate()
        proc.wait(timeout=10)
        model.shutdown()
        model.server_close()
print(
    "PASS · all capability cards and tools, edited rules, Git, reports, task scopes, fixture plans, authenticated models, mobile and offline CLI export"
)
