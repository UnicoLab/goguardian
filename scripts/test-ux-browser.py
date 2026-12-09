import argparse
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright
import json, subprocess
parser = argparse.ArgumentParser(description='Optional Chromium verification of the generated UX demo (requires Playwright).')
parser.add_argument('demo', type=Path)
parser.add_argument('--binary', type=Path, default=Path('bin/guardgo'))
parser.add_argument('--chromium', default='/usr/bin/chromium')
parser.add_argument('--no-sandbox', action='store_true', help='Use only in an already isolated disposable test environment.')
args = parser.parse_args()
root = args.demo.resolve()
bin = args.binary.resolve()
with sync_playwright() as p:
    browser=p.chromium.launch(executable_path=args.chromium,headless=True,args=['--disable-dev-shm-usage'] + (['--no-sandbox'] if args.no_sandbox else []))
    page=browser.new_page(viewport={'width':1400,'height':1000},accept_downloads=True)
    errors=[]; requests=[]
    page.on('pageerror',lambda e: errors.append(str(e)))
    page.on('request',lambda r: requests.append(r.url) if r.url.startswith(('http:','https:')) else None)
    page.set_content((root/'policy-studio.html').read_text());page.wait_for_selector('#count-standards');page.wait_for_function("document.getElementById('count-standards').textContent==='5'")
    page.get_by_role('button',name='STD.PY_LOGURU',exact=False).first.click()
    page.screenshot(path=str(root/'policy-studio-preview.png'),full_page=False)
    page.locator('#quick-instruction').fill('Use Loguru and approved wrappers for structured logs.')
    assert page.locator('#download').is_disabled()
    page.get_by_role('button',name='Apply edit',exact=True).click()
    assert page.locator('#download').is_enabled()
    # Add an unrelated pack as a draft: not recommended in Python, but valid.
    page.get_by_role('button',name='Add go-structured-logging').click()
    page.wait_for_function("Number(document.getElementById('count-standards').textContent)>5")
    page.get_by_role('button',name='Add go-structured-logging').click()
    assert 'already exists' in page.locator('#notice').inner_text()
    page.get_by_role('button',name='Full JSON',exact=True).click()
    raw=page.locator('#raw'); policy=json.loads(raw.input_value())
    assert any(x['instruction']=='Use Loguru and approved wrappers for structured logs.' for x in policy['standards'])
    raw.fill('{');page.get_by_role('button',name='Apply JSON',exact=True).click();assert page.locator('#notice').get_attribute('class')=='notice error'
    page.get_by_role('button',name='Discard JSON edit',exact=True).click();assert page.locator('#download').is_enabled()
    with page.expect_download() as ev:
        page.get_by_role('button',name='Download draft JSON',exact=True).click()
    with tempfile.TemporaryDirectory(prefix='guardgo-studio-test-') as tmp:
        exported = Path(tmp) / 'draft.guardgo.json'
        ev.value.save_as(exported)
        check = subprocess.run([str(bin), 'validate-policy', '--config', str(exported)], capture_output=True, text=True)
        assert check.returncode == 0, (check.stdout, check.stderr)
    # report filter and mobile overflow
    page.set_content((root/'validation-cockpit.html').read_text());page.wait_for_selector('.finding')
    assert page.locator('.finding').count()==6
    page.screenshot(path=str(root/'validation-cockpit-preview.png'),full_page=False)
    page.locator('#search').fill('STD.PY_CLICK_CLI');assert page.locator('.finding:visible').count()==2
    page.locator('#level').select_option('warning');assert page.locator('.finding:visible').count()==0
    page.locator('#search').fill('');page.locator('#level').select_option('all');assert page.locator('.finding:visible').count()==6
    page.set_viewport_size({'width':390,'height':844});assert page.evaluate('document.documentElement.scrollWidth <= window.innerWidth')
    mobile=browser.new_page(viewport={'width':390,'height':844});mobile.on('pageerror',lambda e: errors.append(str(e)));mobile.set_content((root/'policy-studio.html').read_text());assert mobile.locator('#count-standards').inner_text()=='5';assert mobile.evaluate('document.documentElement.scrollWidth <= window.innerWidth')
    assert not errors,errors;assert not requests,requests
    browser.close()
print('PASS: offline Chromium studio editing, draft dirty-state protection, additive pack composition, duplicate rejection, malformed JSON rejection, draft download + authoritative CLI schema validation, cockpit severity/search filters, mobile layout, no outbound network requests or page errors.')
