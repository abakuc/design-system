#!/usr/bin/env python3
"""Build the runtime-independent package. Never fetch assets or invoke font tools."""
import json
import shutil
from pathlib import Path
from design_system import ROOT,verify,sha,read_json

def build(root=ROOT,output=None):
    lock=verify(root);package=read_json(root/'package.json');out=output or root/'dist'
    if out.exists():shutil.rmtree(out)
    (out/'fonts').mkdir(parents=True);(out/'licences').mkdir()
    typography=root/'typography'
    combined=''.join((typography/name).read_text() for name in ('fonts.css','tokens.css','fallbacks.css','utilities.css'))
    for name in ('abakuc.css','typography.css'):(out/name).write_text(combined)
    shutil.copyfile(typography/'tokens.css',out/'tokens.css')
    shutil.copyfile(root/'tokens/typography.json',out/'tokens.json')
    for f in lock['assets']:shutil.copyfile(typography/'katagami/assets'/f['filename'],out/'fonts'/f['filename'])
    shutil.copyfile(typography/'katagami/OFL.txt',out/'licences/OFL.txt')
    shutil.copyfile(root/'LICENSE',out/'licences/ABAKUC.txt')
    shutil.copyfile(typography/'katagami/fonts.lock.json',out/'fonts.lock.json')
    files={str(p.relative_to(out)):sha(p.read_bytes()) for p in sorted(out.rglob('*')) if p.is_file()}
    manifest={'schema_version':1,'name':package['name'],'version':package['version'],'font_release':lock['release'],'font_commit':lock['commit'],'files':files}
    (out/'manifest.json').write_text(json.dumps(manifest,sort_keys=True,indent=2)+'\n')
    files['manifest.json']=sha((out/'manifest.json').read_bytes())
    (out/'checksums.sha256').write_text(''.join(digest+'  '+name+'\n' for name,digest in sorted(files.items())))
    return manifest
if __name__=='__main__':print(json.dumps(build(),sort_keys=True))
