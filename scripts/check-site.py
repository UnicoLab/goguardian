"""Verify same-origin anchors, links and assets in a generated Pages tree."""
import sys
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urljoin, urlsplit

class Page(HTMLParser):
    def __init__(self):
        super().__init__()
        self.ids, self.links = set(), []
    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if a.get("id"):
            self.ids.add(a["id"])
        for attr in ("href", "src"):
            if a.get(attr):
                self.links.append(a[attr])

root = Path(sys.argv[1]).resolve()
base = sys.argv[2].rstrip("/") + "/"
prefix = urlsplit(base)
pages = {}
for path in root.rglob("*.html"):
    page = Page()
    page.feed(path.read_text(encoding="utf-8"))
    pages[path] = page
errors, count = set(), 0
for path, page in pages.items():
    source = urljoin(base, path.relative_to(root).as_posix())
    for link in page.links:
        url = urlsplit(urljoin(source, link))
        if (url.scheme, url.netloc) != (prefix.scheme, prefix.netloc):
            continue
        count += 1
        decoded = unquote(url.path)
        if not decoded.startswith(prefix.path):
            errors.add(f"{path.relative_to(root)}: outside Pages prefix: {link}")
            continue
        target = (root / decoded[len(prefix.path):]).resolve()
        if target.is_dir(): target /= "index.html"
        if not target.is_relative_to(root) or not target.is_file():
            errors.add(f"{path.relative_to(root)}: missing {link}")
        elif url.fragment and target in pages and unquote(url.fragment) not in pages[target].ids:
            errors.add(f"{path.relative_to(root)}: missing anchor {link}")
if errors: sys.exit("\n".join(sorted(errors)))
if not pages or not count: sys.exit("No pages or internal links checked")
print(f"Verified {count} internal links and assets across {len(pages)} HTML files.")
