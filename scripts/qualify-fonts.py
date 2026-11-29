"""Reproduce the preserved transformation in an isolated temporary legacy layout."""
import hashlib,json,shutil,subprocess,sys,tempfile
from pathlib import Path
from design_system import ROOT,verify,sha
from fontTools.ttLib import TTFont
lock=verify();p=ROOT/'typography/katagami';upstream=json.loads((p/'upstream.lock.json').read_text())
for source in upstream['assets']:
    original=TTFont(p/'upstream'/source['filename']);cmap=original.getBestCmap();observed=set()
    for f in [f for f in lock['assets'] if f['source']==source['source']]:
        font=TTFont(p/'assets'/f['filename']);points=set(font.getBestCmap())
        if observed&points:raise ValueError('overlapping source partitions')
        observed|=points
        axis=next(a for a in font['fvar'].axes if a.axisTag=='wght')
        if [axis.minValue,axis.maxValue]!=f['weight']:raise ValueError('weight mismatch')
        for c,g in font.getBestCmap().items():
            if font['hmtx'][g][0]!=original['hmtx'][cmap[c]][0]:raise ValueError('advance changed')
    if observed!=set(cmap):raise ValueError('coverage changed')
with tempfile.TemporaryDirectory() as tmp:
    root=Path(tmp);legacy=root/'design/typography';legacy.mkdir(parents=True)
    shutil.copytree(p/'upstream',legacy/'upstream');shutil.copyfile(p/'upstream.lock.json',legacy/'upstream.lock.json');shutil.copyfile(p/'subset-origin.py',legacy/'subset.py')
    assets=root/'site/assets/fonts/katagami';assets.mkdir(parents=True)
    subprocess.run([sys.executable,str(legacy/'subset.py')],check=True)
    if (legacy/'fonts.lock.json').read_bytes()!=(p/'fonts.lock.json').read_bytes():raise ValueError('manifest reproduction failed')
    for f in lock['assets']:
        if sha((assets/f['filename']).read_bytes())!=f['sha256']:raise ValueError('binary reproduction failed')
print(json.dumps({'status':'pass','faces':len(lock['assets']),'lock_sha256':sha((p/'fonts.lock.json').read_bytes()),'python_sha256':sha(Path(sys.executable).read_bytes()),'scope':'binary reproduction, cmap union, character advances and weights; not browser shaping'}))
