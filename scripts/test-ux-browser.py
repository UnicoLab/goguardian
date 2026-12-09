"""Exercise the actual standalone HTML files in Chromium, including offline use."""
import argparse
import json
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("demo", type=Path)
parser.add_argument("--binary", type=Path, default=Path("bin/guardgo"))
parser.add_argument("--chromium", help="Optional path to an existing Chromium installation")
args = parser.parse_args()
demo, binary = args.demo.resolve(), args.binary.resolve()
with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=args.chromium)
    context = browser.new_context(viewport={"width": 1360, "height": 900}, accept_downloads=True)
    page = context.new_page()
    errors, network = [], []
    page.on("pageerror", lambda e: errors.append(str(e)))
    context.on("request", lambda r: network.append(r.url) if r.url.startswith(("http:", "https:")) else None)
    page.goto((demo / "policy-studio.html").as_uri())
    assert page.get_by_role("heading",name="Your project at a glance").is_visible()
    assert page.locator("#count-standards").text_content() == "5"
    page.screenshot(path=str(demo / "policy-studio-preview.png"))
    # Every form produces a schema-valid, additive policy without a JSON edit.
    for i in range(7):
        page.locator('[data-tab="setup"]').click()
        page.locator("#recipes button").nth(i).click()
        if i == 0:
            page.locator("#wizard-path").fill("../oops")
            page.get_by_role("button", name="Add to draft").click()
            assert page.locator("#wizard-error").inner_text()
            page.locator("#wizard-path").fill("CONTRIBUTING.md")
        page.get_by_role("button", name="Add to draft").click()
        assert not page.locator("#wizard").is_visible()
    page.locator('[data-tab="standards"]').click()
    page.locator("#rule-search").fill("PY_LOGURU")
    page.get_by_role("button", name="STD.PY_LOGURU", exact=False).first.click()
    page.locator("#quick-instruction").fill("Use Loguru and approved wrappers.")
    assert page.locator("#download").is_disabled()
    page.locator('[data-tab="packs"]').click()
    assert page.locator("#item-section").is_visible()
    page.get_by_role("button", name="Apply edit", exact=True).click()
    page.locator('[data-tab="packs"]').click()
    page.locator("#pack-search").fill("go-structured")
    page.get_by_role("button", name="Add go-structured-logging").click()
    page.get_by_role("button", name="Add go-structured-logging").click()
    assert "already exists" in page.locator("#notice").inner_text()
    page.locator('[data-tab="json"]').click()
    raw = page.locator("#raw")
    policy = json.loads(raw.input_value())
    assert "CONTRIBUTING.md" in policy["required_paths"]
    assert any(v["instruction"] == "Use Loguru and approved wrappers." for v in policy["standards"])
    raw.fill("{")
    page.get_by_role("button", name="Apply JSON", exact=True).click()
    assert page.locator("#notice").get_attribute("class") == "notice error"
    page.get_by_role("button", name="Discard JSON edit").click()
    with page.expect_download() as ev:
        page.locator("#download").click()
    with tempfile.TemporaryDirectory() as tmp:
        exported = Path(tmp) / "draft.guardgo.json"
        ev.value.save_as(exported)
        subprocess.run([binary, "validate-policy", "--config", exported], check=True)
    page.goto((demo / "validation-cockpit.html").as_uri())
    assert page.locator(".finding").count() == 6
    page.screenshot(path=str(demo / "validation-cockpit-preview.png"))
    page.locator("#search").fill("STD.PY_CLICK_CLI")
    assert page.locator(".finding:visible").count() == 2
    page.locator("#level").select_option("warning")
    assert page.locator("#empty-filter").is_visible()
    page.locator("#clear").click()
    assert page.locator(".finding:visible").count() == 6
    page.locator(".rule-filter").first.click()
    assert 0 < page.locator(".finding:visible").count() < 6
    for filename in ["validation-cockpit.html", "policy-studio.html"]:
        page.set_viewport_size({"width": 375, "height": 812})
        page.goto((demo / filename).as_uri())
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        if filename == "policy-studio.html":
            page.locator("#mobile-destination").select_option("setup")
            page.locator("#recipes button").first.click()
            assert page.evaluate("document.activeElement.id === 'wizard-path'")
            page.keyboard.press("Escape")
            assert not page.locator("#wizard").is_visible()
        page.screenshot(path=str(demo / ("mobile-" + filename.replace(".html", ".png"))))
    page.goto((demo / "policy-studio.html").as_uri()+"#flow")
    page.locator("#flow-section").wait_for(state="visible")
    for width in (320,375,430):
        page.set_viewport_size({"width":width,"height":812})
        assert page.locator("#flow-section").is_visible()
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        assert page.locator(".flow-map-wrap").evaluate("e => e.scrollWidth > e.clientWidth")
    page.locator("#flow-sim").click()
    assert "Allow delivery" in page.locator("#flow-trace").inner_text()
    assert not errors, errors
    assert not network, network
    browser.close()
print("PASS · seven guided forms, CLI-validated export, unsaved edits, pack conflicts, report filters, desktop and mobile, no network requests")
