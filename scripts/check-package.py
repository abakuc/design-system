"""Check both archives against current dist and verify deterministic packing."""
import json,subprocess,sys,tarfile,zipfile
from design_system import ROOT,sha
subprocess.run([sys.executable,str(ROOT/'scripts/pack.py')],check=True,capture_output=True)
a=ROOT/'artifacts';before={p.name:sha(p.read_bytes()) for p in a.iterdir()}
subprocess.run([sys.executable,str(ROOT/'scripts/pack.py')],check=True,capture_output=True)
if before!={p.name:sha(p.read_bytes()) for p in a.iterdir()}:raise ValueError('archive bytes changed')
version=json.loads((ROOT/'package.json').read_text())['version']
with tarfile.open(a/f'abakuc-design-system-{version}.tgz') as tar,zipfile.ZipFile(a/f'design-system-{version}.zip') as archive:
    package=json.load(tar.extractfile('package/package.json'))
    if package.get('scripts') or package.get('dependencies') or package.get('devDependencies'):raise ValueError('unexpected npm install behavior')
    for p in (ROOT/'dist').rglob('*'):
        if p.is_file():
            rel=p.relative_to(ROOT/'dist').as_posix()
            if tar.extractfile('package/dist/'+rel).read()!=p.read_bytes() or archive.read(rel)!=p.read_bytes():raise ValueError('archive mismatch: '+rel)
print(json.dumps({'status':'pass','archives':before,'scope':'reproducible archives; identical asset bytes; no npm lifecycle hooks'}))
