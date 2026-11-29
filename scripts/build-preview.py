from pathlib import Path
import shutil
from build import build
from design_system import ROOT
build();out=ROOT/'preview-dist'
if out.exists():shutil.rmtree(out)
out.mkdir();shutil.copytree(ROOT/'dist',out/'assets')
for ext in ('html','css','js'):shutil.copyfile(ROOT/'specimens/typography'/('index.'+ext),out/('index.'+ext))
(out/'_headers').write_text("/*\n  Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'\n  X-Content-Type-Options: nosniff\n  Referrer-Policy: no-referrer\n")
