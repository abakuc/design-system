"""Explicit update-only transformation; never invoked by an application build.
Run with Python 3.14.4, fonttools 4.61.1 and brotli 1.2.0 in an isolated venv.
Retain input bytes and lock; output is deterministic and preserves cmap union.
"""
import hashlib
import io
import json
from pathlib import Path
import fontTools
import brotli
from fontTools.ttLib import TTFont
from fontTools import subset

ROOT=Path(__file__).resolve().parents[2]
PACKAGE=ROOT/'design/typography'
assert fontTools.__version__=='4.61.1' and brotli.__version__=='1.2.0'

def ranges(points):
    runs=[]
    for n in sorted(points):
        if runs and n==runs[-1][1]+1: runs[-1][1]=n
        else: runs.append([n,n])
    return ','.join('U+%X'%a+('-%X'%b if a!=b else '') for a,b in runs)

def run():
    lock=json.loads((PACKAGE/'upstream.lock.json').read_text())
    faces=[]
    common=set(range(0x100))|set(range(0x2000,0x2070))|set(range(0x20a0,0x20d0))|set(range(0x2190,0x2200))|{0x2713,0x2717,0x25cb}
    script_hash=hashlib.sha256(Path(__file__).read_bytes()).hexdigest()
    assets=ROOT/'site/assets/fonts/katagami'
    for original in lock['assets']:
        source=PACKAGE/'upstream'/original['filename']
        assert hashlib.sha256(source.read_bytes()).hexdigest()==original['sha256']
        if original['style']=='italic' or original['family']=='Katagami Text':
            (assets/original['filename']).write_bytes(source.read_bytes())
            faces.append(original)
            continue
        cmap=set(TTFont(str(source)).getBestCmap())
        covered=set()
        for label,points in [('common',cmap&common),('extended',cmap-common)]:
            font=TTFont(str(source),recalcTimestamp=False)
            options=subset.Options();options.layout_features=['*']
            cutter=subset.Subsetter(options=options);cutter.populate(unicodes=points);cutter.subset(font)
            assert set(font.getBestCmap())==points
            covered.update(points)
            font.flavor='woff2';out=io.BytesIO();font.save(out);data=out.getvalue();digest=hashlib.sha256(data).hexdigest()
            face=dict(original);face.update(filename=original['filename'].split('.')[0]+'-'+label+'.'+digest+'.woff2',sha256=digest,bytes=len(data),unicode_range=ranges(points),source_sha256=original['sha256'],transformation={'tool':'fonttools 4.61.1; brotli 1.2.0; Python 3.14.4','script_sha256':script_hash,'partition':label,'coverage':'disjoint cmap partition; union equals upstream core'})
            (assets/face['filename']).write_bytes(data);faces.append(face)
        assert covered==cmap
    lock['assets']=faces
    (PACKAGE/'fonts.lock.json').write_text(json.dumps(lock,indent=2)+'\n')

if __name__=='__main__':run()
