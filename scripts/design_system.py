"""Offline source verification and deterministic typography generation."""
import hashlib
import json
import re
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]

def sha(data): return hashlib.sha256(data).hexdigest()

def read_json(path):
    def unique(pairs):
        result={}
        for key,value in pairs:
            if key in result: raise ValueError('duplicate JSON key: '+key)
            result[key]=value
        return result
    return json.loads(path.read_text(),object_pairs_hook=unique)

def verify_fonts(root=ROOT):
    p=root/'typography/katagami';lock=read_json(p/'fonts.lock.json');upstream=read_json(p/'upstream.lock.json')
    if lock['schema_version']!=1 or lock['license']!='OFL-1.1': raise ValueError('unsupported font lock')
    if not re.fullmatch('[a-f0-9]{40}',lock['commit']): raise ValueError('unpinned commit')
    for key in ('repository','release','commit','license','release_archive_sha256'):
        if lock[key]!=upstream[key]: raise ValueError('upstream identity mismatch')
    if sha((p/'OFL.txt').read_bytes())!=lock['license_sha256']: raise ValueError('license digest mismatch')
    if sha((p/'upstream.css').read_bytes())!=lock['stylesheet_sha256']: raise ValueError('stylesheet digest mismatch')
    originals={}
    for f in upstream['assets']:
        if not re.fullmatch(r'Katagami(?:Sans|Mono|Text)(?:-Italic)?\.[a-f0-9]{64}\.woff2',f['filename']): raise ValueError('unsafe upstream path')
        data=(p/'upstream'/f['filename']).read_bytes()
        if sha(data)!=f['sha256'] or len(data)!=f['bytes']: raise ValueError('upstream digest mismatch')
        if f['source'] in originals: raise ValueError('duplicate upstream source')
        originals[f['source']]=f
    expected=set();seen=set();origin_digest=sha((p/'subset-origin.py').read_bytes())
    for f in lock['assets']:
        name=f['filename']
        if not re.fullmatch(r'Katagami(?:Sans|Mono|Text)(?:-Italic)?(?:-common|-extended)?\.[a-f0-9]{64}\.woff2',name): raise ValueError('unsafe asset path')
        original=originals.get(f['source'])
        if not original or any(f[k]!=original[k] for k in ('family','style','weight')): raise ValueError('upstream metadata mismatch')
        if f['weight']!=[100,700 if f['family']=='Katagami Mono' else 900]: raise ValueError('invalid weights')
        if not re.fullmatch(r'U\+[A-F0-9]+(?:-[A-F0-9]+)?(?:,U\+[A-F0-9]+(?:-[A-F0-9]+)?)*',f['unicode_range']): raise ValueError('invalid unicode range')
        if f.get('source_sha256',f['sha256'])!=original['sha256']: raise ValueError('source hash mismatch')
        if isinstance(f['transformation'],dict):
            if f['transformation']['script_sha256']!=origin_digest: raise ValueError('transformation mismatch')
            partition=f['transformation']['partition']
            if partition not in ('common','extended'): raise ValueError('unknown partition')
        else:
            partition='whole'
            if f['sha256']!=original['sha256'] or f['unicode_range']!=original['unicode_range']: raise ValueError('modified untransformed face')
        key=(f['family'],f['style'],partition)
        if key in seen or name in expected: raise ValueError('duplicate face')
        seen.add(key);expected.add(name)
        data=(p/'assets'/name).read_bytes()
        if sha(data)!=f['sha256'] or f['sha256'] not in name or len(data)!=f['bytes'] or data[:4]!=b'wOF2': raise ValueError('font digest/size/signature mismatch')
    wanted={(family,style,part) for family in ('Katagami Sans','Katagami Mono','Katagami Text') for style in ('normal','italic') for part in (('common','extended') if style=='normal' and family!='Katagami Text' else ('whole',))}
    if seen!=wanted or {f.name for f in (p/'assets').iterdir()}!=expected: raise ValueError('incomplete or unrecorded assets')
    return lock

def resolve(tokens,name,trail=()):
    if name in trail: raise ValueError('cyclic token alias')
    if name not in tokens: raise ValueError('unresolved token: '+name)
    value=tokens[name]
    match=re.fullmatch(r'var\(--([a-z-]+)\)',value)
    return resolve(tokens,match[1],trail+(name,)) if match else value

def token_css(root=ROOT):
    document=read_json(root/'tokens/typography.json')
    if document['schema_version']!=1: raise ValueError('unsupported tokens')
    tokens=document['tokens']
    required=('font-interface','font-heading','font-documentation','font-code','font-terminal','font-financial','font-telemetry','font-editorial')
    from policy import step
    verify_fonts(root)
    for name in required: resolve(tokens,name)
    for name,role in [('font-interface','interface'),('font-heading','interface'),('font-code','machine'),('font-terminal','machine'),('font-financial','machine'),('font-telemetry','machine'),('font-documentation','documentation')]:
        first=resolve(tokens,name).split(',')[0].strip().strip('"')
        family={'Katagami Sans':'sans','Katagami Mono':'mono','Katagami Text':'text'}.get(first)
        _,accepted=step('typography',{'selected':'no','role':'interface','family':'sans','pinned':'no'},'Select',{'role':role,'family':family,'pinned':'yes'})
        if not accepted: raise ValueError('unapproved semantic font role: '+name)
    for name,value in tokens.items():
        if not re.fullmatch('[a-z][a-z0-9]*(?:-[a-z0-9]+)*',name) or not isinstance(value,str) or re.search(r'[;{}\n]|url\(|@',value): raise ValueError('invalid token')
        resolve(tokens,name)
    return ':root {\n'+''.join('  --'+k+': '+v+';\n' for k,v in sorted(tokens.items()))+'}\n'

def font_css(lock):
    return '/* Generated from the verified Katagami lock. */\n'+''.join('@font-face{font-family:"%s";src:url("./fonts/%s") format("woff2");font-style:%s;font-weight:%s;font-display:swap;unicode-range:%s}\n'%(f['family'],f['filename'],f['style'],' '.join(map(str,f['weight'])),f['unicode_range']) for f in lock['assets'])

def verify(root=ROOT):
    lock=verify_fonts(root)
    for path,expected in [('typography/fonts.css',font_css(lock)),('typography/tokens.css',token_css(root))]:
        if (root/path).read_text()!=expected: raise ValueError('stale generated CSS: '+path)
    return lock
