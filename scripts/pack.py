#!/usr/bin/env python3
"""Reproducible npm tarball and non-npm archive of the exact same dist bytes."""
import gzip,io,json,tarfile,zipfile
from pathlib import Path
from build import build
from design_system import ROOT,sha
build();package=json.loads((ROOT/'package.json').read_text());version=package['version']
out=ROOT/'artifacts';out.mkdir(exist_ok=True)
files=[p for p in sorted((ROOT/'dist').rglob('*')) if p.is_file()]
with zipfile.ZipFile(out/f'design-system-{version}.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as archive:
    for p in files:
        info=zipfile.ZipInfo(str(p.relative_to(ROOT/'dist')),(1980,1,1,0,0,0));info.compress_type=zipfile.ZIP_DEFLATED;info.external_attr=0o100644<<16
        archive.writestr(info,p.read_bytes())
buffer=io.BytesIO()
with tarfile.open(fileobj=buffer,mode='w',format=tarfile.USTAR_FORMAT) as archive:
    for p in sorted(files+[ROOT/'package.json',ROOT/'README.md',ROOT/'LICENSE']):
        info=tarfile.TarInfo('package/'+str(p.relative_to(ROOT)));data=p.read_bytes()
        if p==ROOT/'package.json':
            data=(json.dumps({k:v for k,v in package.items() if k not in ('scripts','devDependencies','engines')},sort_keys=True,indent=2)+'\n').encode()
        info.size=len(data);info.mode=0o644;info.mtime=0
        archive.addfile(info,io.BytesIO(data))
with (out/f'abakuc-design-system-{version}.tgz').open('wb') as file:
    with gzip.GzipFile(filename='',mode='wb',fileobj=file,mtime=0,compresslevel=9) as zipped:zipped.write(buffer.getvalue())
(out/'checksums.sha256').write_text(''.join(sha(p.read_bytes())+'  '+p.name+'\n' for p in sorted(out.iterdir()) if p.suffix in ('.zip','.tgz')))
print((out/'checksums.sha256').read_text(),end='')
