"""Build and check a project layout in live Studio, the CLI and portable HTML."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--binary", type=Path, default=Path(__file__).resolve().parents[1] / "bin/guardgo")
parser.add_argument("--compat-binary", type=Path, help="Also check the exported policy with an earlier release")
parser.add_argument("--screenshots", type=Path)
opts = parser.parse_args()
binary = opts.binary.resolve()
if opts.screenshots:
    opts.screenshots.mkdir(parents=True, exist_ok=True)


def write(root, path, text="example\n"):
    dest = root / path
    dest.parent.mkdir(parents=True, exist_ok=True)
    dest.write_text(text)


def cli_report(tool, root, *args):
    r = subprocess.run([tool, "check", "--root", root, "--static-only", "--format", "json", *args], capture_output=True, text=True)
    assert r.returncode in (0, 1), r.stderr
    return json.loads(r.stdout)


def gate(tool, root, *args):
    return {(d["rule"], d["path"]) for d in cli_report(tool, root, *args)["diagnostics"]}


def exercise(page, root, url):
    L = page.locator
    btn = lambda name: page.get_by_role("button", name=name, exact=True)
    row = lambda path: L('[role="treeitem"]').and_(L("[data-path="+json.dumps(path)+"]"))
    def select(path): row(path).click()
    def name(action, value):
        btn(action).click()
        L("#structure-name").fill(value)
        L("#structure-submit").click()
    def shot(name):
        if opts.screenshots:
            page.screenshot(path=str(opts.screenshots / (name+".png")))
    def expect_rules():
        return page.evaluate("draft.required_paths")
    page.goto(url)
    page.evaluate("""() => {
      const r=structureRules, seed=['docs/api/x.md','docs/**/*.yaml','deps/**','__proto__'];
      const moved=r.move(seed,'docs/api','docs/guides');
      if(JSON.stringify(moved)!==JSON.stringify(['docs/guides/x.md','docs/**/*.yaml','deps/**','__proto__']))throw Error("A move changed an unrelated pattern");
      for(const [operation,label] of [
        [()=>r.insert(seed,[{path:'docs',kind:'file'}]),'file hiding a folder'],
        [()=>r.insert(seed,[{path:'docs/api/x.md/y',kind:'file'}]),'child under a file'],
        [()=>r.move(seed,'docs','docs/api/docs'),'move into a descendant'],
        [()=>r.insert(seed,[{path:'ok',kind:'file'},{path:'../away',kind:'folder'}]),'invalid batch']
      ]){
        let failed=false;try{operation()}catch{failed=true}
        if(!failed||seed.length!==4)throw Error(label);
      }
      for(const path of ['routes/[user]/a*?.ts','__proto__','src/a b/[x]']) {
        for(const kind of ['file','folder']) {const item=r.parse(r.encode(path,kind));if(item.path!==path||item.kind!==kind)throw Error(path);}
      }
    }""")
    page.get_by_role("button", name="Design a folder structure", exact=False).click()
    expect(L("#structure-title")).to_be_visible()
    btn("Check structure").click()
    expect(L("#structure-feedback")).to_contain_text("3 of 6 path requirements met")
    expect(row("src")).to_contain_text("Found")
    select("docs/guides")
    shot("folder-structure")
    row("docs/guides").press("ArrowLeft")
    expect(row("docs/guides/getting-started.md")).to_have_count(0)
    row("docs/guides").press("ArrowRight")
    expect(row("docs/guides/getting-started.md")).to_be_visible()
    row("docs/guides").press("ArrowDown")
    expect(row("docs/guides/getting-started.md")).to_be_focused()

    select("docs")
    name("＋ New folder", "api")
    expect(L("#structure-feedback")).to_contain_text("draft changed")
    name("＋ New file", "../outside")
    expect(L("#structure-error")).to_contain_text("one name")
    L("#structure-name").fill("item.md")
    L("#structure-submit").click()
    name("Rename", "reference.md")
    assert "docs/api/reference.md" in expect_rules()
    btn("Move…").click()
    L("#structure-destination").select_option("docs/guides")
    L("#structure-submit").click()
    expect(row("docs/guides/reference.md")).to_be_visible()
    row("docs/guides/reference.md").drag_to(row(""))
    expect(row("reference.md")).to_be_visible()
    btn("Undo").click()
    expect(row("docs/guides/reference.md")).to_be_visible()
    select("docs/api")
    btn("Remove…").click()
    btn("Remove from draft").click()
    expect(row("docs/api")).to_have_count(0)
    btn("Undo").click()
    expect(row("docs/api")).to_be_visible()
    assert not (root/"docs").exists(), "editing the tree wrote project files"

    select("")
    btn("Use a template").click()
    L("#structure-layout").select_option("2")
    expect(L(".structure-preview")).to_contain_text("main.go")
    btn("Add layout").click()
    expect(row("cmd/app/main.go")).to_be_visible()
    select("")
    btn("Use a template").click()
    L("#structure-layout").select_option("3")
    L("#structure-paste").fill("new/README.md\n../bad")
    expect(L("#structure-error")).to_contain_text("one name")
    assert L("#structure-submit").is_disabled()
    L("#structure-paste").fill("routes/[id]/README.md\nassets/")
    btn("Add layout").click()
    assert "routes/[[]id]/README.md" in expect_rules()
    expect(row("routes/[id]/README.md")).to_be_visible()
    assert not (root/"routes").exists()

    btn("Pick from project").click()
    expect(page.get_by_role("button",name="Open folder src",exact=True)).to_be_visible()
    expect(page.get_by_role("button",name="Open folder build",exact=True)).to_have_count(0)
    if (root/"linked").is_symlink(): expect(page.get_by_role("checkbox",name="Require linked",exact=True)).to_have_count(0)
    btn("Open folder src").click()
    page.get_by_role("checkbox",name="Require src/app.py",exact=True).check()
    page.get_by_role("checkbox",name="Require src/features",exact=True).check()
    btn("Up one folder").click()
    btn("Require selected (2)").click()
    assert {"src/app.py","src/features/**/*","**/*.md"} <= set(expect_rules())
    select("src/features")
    btn("Require a file in every subfolder").click()
    expect(L("#guide-parent-folder")).to_have_value("src/features")
    expect(L("#guide-rule-picture")).to_contain_text("Each folder in src/features")
    L("#guide-field-file").fill("HANDOFF.md")
    expect(L("#guide-rule-picture")).to_contain_text("HANDOFF.md")
    L("#guide-need-folder").check()
    btn("Continue to test →").click()
    btn("Run test").click()
    btn("See all test results").click()
    expect(L("#scan-findings")).to_contain_text("COMP.")
    expect(L("#scan-findings")).to_contain_text("src/features/catalog")
    page.get_by_role("button",name="Show in folder tree",exact=True).first.click()
    expect(L("#structure-section")).to_be_visible()
    L("#structure-repeat summary").click()
    expect(L("#structure-repeat-list")).to_contain_text("HANDOFF.md")
    L("#save-now").click()
    expect(L("#notice")).to_contain_text("Saved draft")
    active = json.loads((root/".guardgo.json").read_text())
    saved = json.loads((root/".guardgo/local/draft.json").read_text())
    assert len(active["required_paths"])==6 and saved["protected_paths"]==active["protected_paths"]
    assert saved["component_contracts"][0]["roots"]==["src/features/*"]
    assert saved["component_contracts"][0]["min_instances"]==1
    page.reload()
    L('[data-tab="structure"]').click()
    expect(row("routes/[id]/README.md")).to_be_visible()

    # Real checked paths agree with both CLIs, including the published release.
    draft_path=".guardgo/local/draft.json"
    before=gate(binary,root,"--config",draft_path)
    assert ("ARCH.REQUIRED_PATH","tests/**/*") in before and ("ARCH.REQUIRED_PATH","src/**/*") not in before
    if opts.compat_binary: assert gate(opts.compat_binary.resolve(),root,"--config",draft_path)==before
    if (root/"linked").is_symlink():
        assert ("SYS.SPECIAL_FILE","linked") in before
        (root/"linked").unlink()
    (root/"tests").mkdir()
    btn("Check structure").click()
    expect(row("tests")).to_contain_text("Missing")
    # Fix every expected literal item without changing the draft.
    items=page.evaluate("draft.required_paths.map(structureRules.parse).filter(Boolean)")
    for item in items:
        target=root/item["path"]
        if item["kind"]=="folder":
            write(root,item["path"]+"/.keep")
        elif not target.exists():
            write(root,item["path"],"package main\n" if item["path"].endswith(".go") else "example\n")
    write(root,"go.mod","module example.org/bookshop\n\ngo 1.23\n")
    write(root,"src/features/catalog/HANDOFF.md","# Handoff\n")
    btn("Check structure").click()
    expect(L("#structure-feedback")).to_contain_text("0 missing")
    assert not gate(binary,root,"--config",draft_path)
    L('[data-tab="files"]').click()
    page.once("dialog",lambda d:d.accept())
    L("#adopt").click()
    expect(L("#notice")).to_contain_text("Project policy updated.")
    subprocess.run(["git","-C",root,"add","."],check=True)
    subprocess.run(["git","-C",root,"-c","user.name=Studio Test","-c","user.email=test@example.invalid","commit","-qm","Layout passes"],check=True)
    committed=("--head","HEAD","--base","none","--policy-ref","HEAD")
    assert not gate(binary,root,*committed)
    if opts.compat_binary: assert not gate(opts.compat_binary.resolve(),root,*committed)

    # The layer builder offers named choices and shows the direction of imports.
    L('[data-tab="overview"]').click()
    page.get_by_role("button",name="Set code boundaries",exact=False).click()
    L("#guide-field-name").fill("web")
    L("#guide-field-scope").fill("web/**")
    page.get_by_role("checkbox",name="core",exact=True).check()
    expect(L("#guide-rule-picture")).to_contain_text("May import core")
    btn("Continue to test →").click()
    assert page.evaluate('draft.layers.find(x=>x.name==="web").may_import')==["core"]

    for width in (320,375,430):
        page.set_viewport_size({"width":width,"height":812})
        L("#mobile-destination").select_option("structure")
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        select("docs")
        btn("＋ New file").click()
        expect(L("#structure-name")).to_be_focused()
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        page.keyboard.press("Escape")
        if width==375: shot("folder-structure-mobile")


with tempfile.TemporaryDirectory() as work, sync_playwright() as pw:
    root=Path(work)/"bookshop"
    root.mkdir()
    seed={"version":1,"project":"Bookshop","go_module":"example.org/bookshop","layers":[{"name":"core","paths":["core/**"]}],"protected_paths":["release.yml"],"ignore":["build/**"],"required_paths":["README.md","docs/README.md","docs/guides/getting-started.md","src/**/*","tests/**/*","**/*.md"]}
    write(root,".guardgo.json",json.dumps(seed))
    write(root,"README.md");write(root,"src/app.py");write(root,"src/features/catalog/item.py")
    write(root,"build/ignored.txt")
    try: (root/"linked").symlink_to(root/"README.md")
    except OSError: pass
    subprocess.run(["git","init","-q",root],check=True)
    p=subprocess.Popen([binary,"studio","--serve","--root",root],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
    try:
        url=p.stdout.readline().strip()
        assert url.startswith("http://127.0.0.1:")
        browser=pw.chromium.launch();page=browser.new_page(viewport={"width":1365,"height":950})
        errors=[]; foreign=[]
        page.on("pageerror",lambda e: errors.append(str(e)))
        page.on("request",lambda r: foreign.append(r.url) if urlsplit(r.url).netloc!=urlsplit(url).netloc else None)
        exercise(page,root,url)
        assert not errors and not foreign,(errors,foreign)
        dest=Path(work)/"portable.html"
        subprocess.run([binary,"studio","--root",root,"--out",dest],check=True,capture_output=True)
        off=browser.new_page(accept_downloads=True); off.on("pageerror",lambda e:errors.append(str(e)))
        offline_requests=[]
        off.on("request",lambda req: offline_requests.append(req.url) if urlsplit(req.url).scheme in ("http","https") else None)
        off.goto(dest.resolve().as_uri()+"#structure")
        expect(off.locator("#structure-title")).to_be_visible()
        assert not off.locator("#structure-check").count() and not off.locator("#structure-browse").count()
        off.locator("#structure-new-folder").click();off.locator("#structure-name").fill("portable");off.locator("#structure-submit").click()
        with off.expect_download() as downloaded: off.locator("#download").click()
        output=Path(work)/"export.json";downloaded.value.save_as(output)
        assert "portable/**/*" in json.loads(output.read_text())["required_paths"]
        subprocess.run([opts.compat_binary or binary,"validate-policy","--config",output],check=True,capture_output=True)
        assert not errors and not offline_requests,(errors,offline_requests)
        browser.close()
    finally:
        p.terminate();p.wait(timeout=10)
print("PASS · tree editing, moves and undo, templates, file picker, repeated folders, CLI and Git checks, mobile and offline export")
