"""Exercise the Hugo preview at its configured project prefix in Chromium."""
import argparse
import mimetypes
from pathlib import Path
from urllib.parse import unquote, urlsplit
from playwright.sync_api import expect, sync_playwright

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("site", type=Path)
parser.add_argument("--screenshots", type=Path)
args = parser.parse_args()
root = args.site.resolve()
base = "https://preview.invalid/goguardian/"
errors = []

def serve(route):
    url = urlsplit(route.request.url)
    if url.netloc != "preview.invalid" or not url.path.startswith("/goguardian/"):
        errors.append("Unexpected request: " + route.request.url)
        return route.abort()
    target = (root / unquote(url.path[len("/goguardian/"):])).resolve()
    if target.is_dir(): target /= "index.html"
    if not target.is_relative_to(root) or not target.is_file():
        errors.append("Missing local file: " + url.path)
        return route.fulfill(status=404, body="missing")
    route.fulfill(path=target, content_type=mimetypes.guess_type(target)[0] or "application/octet-stream")

with sync_playwright() as pw:
    browser = pw.chromium.launch()
    page = browser.new_page(viewport={"width": 1380, "height": 900}, color_scheme="light")
    page.route("**/*", serve)
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.goto(base)
    assert "Project rules" in page.locator("h1").inner_text()
    if args.screenshots: page.screenshot(path=str(args.screenshots / "docs-desktop.png"))
    page.get_by_role("link", name="Start the tutorial").click()
    assert page.url.endswith("/docs/start/quickstart/")
    page.locator(".hextra-search-trigger:visible").first.click()
    page.locator(".hextra-search-input:visible").fill("oMLX")
    page.locator('.hextra-search-results a[href*="/local-models/"]:visible').first.click(timeout=10000)
    assert page.url.split("#")[0].endswith("/docs/guides/local-models/")
    page.goto(base + "docs/")
    page.locator(".gg-route").filter(has_text="Use it alongside Ruff").click()
    expect(page.get_by_role("heading", level=1)).to_have_text("Use GoGuardian with Ruff")
    page.goto(base + "docs/start/workspaces/")
    tree = page.locator('main img[src*="studio-folder-structure.png"]')
    tree.scroll_into_view_if_needed()
    tree.evaluate("img => img.decode()")
    assert tree.evaluate("img => img.naturalWidth > 0 && new URL(img.src).origin === location.origin")
    for width in (320, 375, 430):
        page.set_viewport_size({"width":width, "height":812})
        for path in ("docs/", "docs/start/installation/", "docs/reference/cli/", "docs/guides/python/"):
            page.goto(base + path)
            actual_width = page.evaluate("document.documentElement.scrollWidth")
            assert actual_width <= width, f"{path} spans {actual_width}px at a {width}px viewport"
            if width == 320 and path == "docs/":
                page.add_style_tag(content="html { font-family: Verdana, 'DejaVu Sans', sans-serif }")
                title = page.get_by_role("heading", level=1)
                assert title.evaluate("""heading => {
                    const text = document.createRange();
                    text.selectNodeContents(heading);
                    return text.getBoundingClientRect().right <= heading.getBoundingClientRect().right + 1;
                }"""), "The guide title exceeds its column with a wide system font"
    if args.screenshots: page.screenshot(path=str(args.screenshots / "python-guide-mobile.png"))
    for fragment, selector in (("structure", "#structure-title"), ("workbench", "#wb-title")):
        page.goto(base + "showcase/")
        page.locator(f'figcaption a[href$="#{fragment}"]').click()
        expect(page.locator(selector)).to_be_visible()
    page.set_viewport_size({"width": 375, "height": 812})
    page.goto(base)
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    if args.screenshots: page.screenshot(path=str(args.screenshots / "docs-mobile.png"))
    page.get_by_role("link", name="Try the editor").click()
    mobile = page.locator("#mobile-destination")
    if mobile.count(): mobile.select_option("setup")
    page.locator("#recipes button").first.click()
    assert page.locator("#wizard-path").is_visible()
    page.keyboard.press("Escape")
    if mobile.count(): mobile.select_option("flow")
    else: page.locator('[data-tab="flow"]').click()
    page.locator("#flow-sim").click()
    assert "Allow delivery" in page.locator("#flow-trace").inner_text()
    page.locator("#fact-pull_request").uncheck()
    page.locator("#flow-sim").click()
    assert "Hold delivery" in page.locator("#flow-trace").inner_text()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    assert not errors, errors
    browser.close()
print("PASS · tutorial, search, Python guide, guide screenshots, mobile tables and navigation, gallery deep links and delivery simulation")
