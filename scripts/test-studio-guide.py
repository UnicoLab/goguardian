"""Follow the first-run guide in Chromium and verify what actually changed on disk."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile
from urllib.parse import urlsplit
from playwright.sync_api import expect, sync_playwright

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--binary", type=Path, default=Path(__file__).resolve().parents[1] / "bin/guardgo")
parser.add_argument("--screenshots", type=Path)
opts = parser.parse_args()
binary = opts.binary.resolve()
if opts.screenshots:
    opts.screenshots.mkdir(parents=True, exist_ok=True)

with tempfile.TemporaryDirectory() as work, sync_playwright() as pw:
    root = Path(work)
    active = root / ".guardgo.json"
    saved = root / ".guardgo/local/draft.json"
    saved.parent.mkdir(parents=True)
    seed = {"version":1,"project":"Bookshop","go_module":"example.org/bookshop","required_paths":["README.md"],
            "go":{"forbid_cycles":True},"quality":{"max_function_lines":32},
            "validation_checks":[{"id":"tests","description":"Run unit tests","command":["go","test","./..."]}]}
    active.write_text(json.dumps(seed))
    saved.write_text(json.dumps({"version":1,"project":"My draft","required_paths":["DRAFT.md"]}))
    (root / "README.md").touch()
    (root / "DRAFT.md").touch()
    proc = subprocess.Popen([binary,"studio","--serve","--root",root],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
    browser = pw.chromium.launch()
    try:
        url = proc.stdout.readline().strip()
        page = browser.new_page(viewport={"width":1280,"height":920})
        errors, foreign = [], []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("request", lambda r: foreign.append(r.url) if urlsplit(r.url).netloc!=urlsplit(url).netloc else None)
        page.goto(url)
        expect(page.get_by_role("heading",name="Your project at a glance")).to_be_visible()
        expect(page.locator("#home-rule-count")).to_have_text("4 configured rules")
        expect(page.locator("#home-rule-preview")).to_contain_text("README.md")
        expect(page.locator("#home-rule-preview")).not_to_contain_text("DRAFT.md")
        if opts.screenshots: page.screenshot(path=str(opts.screenshots/"overview.png"))
        page.locator("#home-rules").click()
        expect(page.locator("#rule-inventory")).to_contain_text("Prevent Go import cycles")
        page.locator("#inventory-filter").fill("32")
        expect(page.locator("#inventory-count")).to_contain_text("1 of 4")
        page.locator("#inventory-filter").fill("")
        page.locator("#source-draft").click()
        expect(page.locator("#rule-inventory")).to_contain_text("DRAFT.md")
        expect(page.locator("#rule-inventory")).not_to_contain_text("README.md")
        if opts.screenshots: page.screenshot(path=str(opts.screenshots/"rule-inventory.png"))
        page.locator("#rules-guide").click()
        expect(page.get_by_role("heading",name="Choose one thing to check")).to_be_visible()
        page.locator("#guide-field-path").fill("../oops")
        page.locator("#guide-continue").click()
        expect(page.locator("#guide-error")).to_contain_text("inside this project")
        page.locator("#guide-field-path").fill("DESIGN.md")
        expect(page.locator("#guide-error")).to_be_empty()
        if opts.screenshots: page.screenshot(path=str(opts.screenshots/"guided-setup.png"))
        page.locator("#guide-continue").click()
        expect(page.locator(".guide-steps [aria-current=step]")).to_contain_text("Test")
        page.get_by_role("button",name="Run test",exact=True).click()
        expect(page.locator(".guide-result")).to_contain_text("DESIGN.md")
        expect(page.locator(".guide-result")).to_contain_text("1 error")
        assert json.loads(active.read_text()) == seed
        page.get_by_role("button",name="Save draft for later").click()
        expect(page.locator("#guide-content")).to_contain_text("Draft saved.")
        assert "DESIGN.md" in json.loads(saved.read_text())["required_paths"]
        assert json.loads(active.read_text()) == seed
        page.reload()
        expect(page.locator("#home-rule-count")).to_have_text("4 configured rules")
        page.locator("#home-guide").click()
        page.get_by_role("button",name="Use my existing draft").click()
        (root / "DESIGN.md").touch()
        page.get_by_role("button",name="Run test",exact=True).click()
        expect(page.locator(".guide-result")).to_contain_text("The file scan passed")
        page.once("dialog",lambda d:d.dismiss())
        page.get_by_role("button",name="Use for this project").click()
        assert json.loads(active.read_text()) == seed
        page.once("dialog",lambda d:d.accept())
        page.get_by_role("button",name="Use for this project").click()
        expect(page.locator("#guide-content")).to_contain_text("now active")
        assert set(json.loads(active.read_text())["required_paths"]) == {"DRAFT.md","DESIGN.md"}
        page.get_by_role("button",name="Back to overview").click()
        expect(page.locator("#home-rule-count")).to_have_text("2 configured rules")
        for width in (320,375,430):
            page.set_viewport_size({"width":width,"height":812})
            for view in ("overview","rules","guide"):
                page.locator("#mobile-destination").select_option(view)
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"),(width,view)
                if width==375 and opts.screenshots:
                    page.screenshot(path=str(opts.screenshots/("mobile-"+view+".png")))
        # Defaults and broken-active-with-valid-draft must be distinguishable.
        active.unlink()
        page.reload()
        expect(page.locator("#policy-badge")).to_have_text("Automatic starter rules")
        active.write_text("invalid")
        page.reload()
        expect(page.locator("#policy-badge")).to_contain_text("needs repair")
        page.locator("#home-rules").click()
        expect(page.locator("#inventory-help")).to_contain_text("until it is repaired")
        page.locator("#source-draft").click()
        expect(page.locator("#rule-inventory")).to_contain_text("DESIGN.md")
        assert not errors and not foreign,(errors,foreign)
        # Portable HTML should explain the missing live connection and offer an export.
        active.write_text(json.dumps(seed))
        export = root / "example.html"
        subprocess.run([binary,"studio","--root",root,"--out",export],check=True,capture_output=True)
        off=browser.new_page()
        off.goto(export.as_uri())
        off.locator("#home-guide").click()
        off.get_by_role("button",name="Use my existing draft").click()
        expect(off.locator("#guide-content")).to_contain_text("no access to your project files")
        off.get_by_role("button",name="Continue to download").click()
        with off.expect_download():
            off.get_by_role("button",name="Download draft",exact=True).click()
    finally:
        browser.close()
        proc.terminate()
        proc.wait(timeout=10)
print("PASS · real active/draft inventory, guided failing and passing tests, save, reload, apply, mobile and portable export")
