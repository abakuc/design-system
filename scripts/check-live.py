"""Compare published catalogue bytes and headers with the exact downloaded artifact."""
import hashlib
import difflib
from pathlib import Path
import sys
import time
from urllib.request import Request, urlopen

root = Path('preview-dist')
files = sorted(p for p in root.rglob('*') if p.is_file() and p.name != '_headers')
if not files:
    raise SystemExit('No verified catalogue artifact')
for origin in sys.argv[1:]:
    if origin not in ('https://design.abakuc.com', 'https://abakuc-design-system.pages.dev'):
        raise SystemExit('Unapproved deployment origin')
    for path in files:
        route = str(path.relative_to(root))
        if route == 'index.html':
            route = ''
        for attempt in range(12):
            try:
                with urlopen(Request(origin + '/' + route, headers={'Cache-Control': 'no-cache', 'User-Agent': 'Abakuc-Catalogue-Verification/1.0'}), timeout=30) as response:
                    body = response.read()
                    if body != path.read_bytes():
                        if attempt == 11 and path.suffix == '.html':
                            print(''.join(difflib.unified_diff(path.read_text().splitlines(True), body.decode('utf-8', errors='replace').splitlines(True))), flush=True)
                        raise AssertionError(f'Byte mismatch: {route or "/"}')
                    assert response.headers.get('X-Content-Type-Options') == 'nosniff'
                    assert "font-src 'self'" in response.headers.get('Content-Security-Policy', '')
                    if path.suffix == '.woff2':
                        assert response.headers.get_content_type() == 'font/woff2'
                        assert 'immutable' in response.headers.get('Cache-Control', '')
                break
            except Exception:
                if attempt == 11:
                    raise
                time.sleep(5)
        print(origin, route or '/', hashlib.sha256(body).hexdigest(), flush=True)
