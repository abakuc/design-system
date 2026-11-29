"""Pinned Abakuc finite checker. Enumeration is never reported as a kernel proof."""
import argparse,hashlib,json,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
def sha(p):return 'sha256:'+hashlib.sha256(p.read_bytes()).hexdigest()
p=argparse.ArgumentParser();p.add_argument('--docs',type=Path,required=True);p.add_argument('--tools',type=Path,required=True);p.add_argument('--kernel',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--conformance-only',action='store_true');a=p.parse_args()
for key in ('docs','tools','output'):setattr(a,key,getattr(a,key).resolve())
if a.output.exists():raise SystemExit('Evidence output must be new')
for name,digest in json.loads((ROOT/'proofs/dependencies.lock.json').read_text())['files'].items():
    if sha(a.docs/name)!=digest:raise ValueError('shared checker pin mismatch: '+name)
for name,digest in json.loads((ROOT/'contracts.lock.json').read_text())['files'].items():
    if sha(a.docs/name)!=digest:raise ValueError('shared lifecycle pin mismatch: '+name)
sys.path.insert(0,str(a.docs/'proofs/portable'));sys.path.insert(0,str(ROOT/'scripts'))
from gate import compile_case,proof
from prepare import verify_tools
from policy import step
target='linux-x64' if a.conformance_only else 'linux-arm64'
tools=verify_tools(a.tools,target)
if not a.conformance_only:
    if not a.kernel or not a.kernel.is_file():raise ValueError('pinned Linux ARM64 BendTT kernel is required')
    expected=json.loads((a.docs/'proofs/portable/kernel-build.lock.json').read_text())['binary_sha256']
    if sha(a.kernel)!=expected:raise ValueError('BendTT kernel digest mismatch')
a.output.mkdir(parents=True);summary={'status':'failed','scope':'finite models only','models':{}}
try:
    for model,record in json.loads((ROOT/'proofs/manifest.json').read_text()).items():
        source=ROOT/'specs'/f'{model}.allium';initial=ROOT/'specs'/f'{model}.initial.json'
        if sha(source)!=record['source_sha256'] or sha(initial)!=record['initial_sha256']:raise ValueError('model input mismatch')
        ir=compile_case(tools,source.read_bytes(),json.loads(initial.read_text()),a.output/model)
        def mismatches(ir):
            found=0
            for row in ir['transitions']:
                event=ir['inputs'][row['event']];actual,accepted=step(model,ir['states'][row['state']],event['name'],event['values'])
                found+=actual!=ir['states'][row['next']] or accepted!=row['accepted']
            return found
        if mismatches(ir):raise ValueError('implementation differs from model')
        if not a.conformance_only:
            proof(tools['bend'],a.output/model/'PROOF.bend',a.output/model,'invariants',kernel=a.kernel)
            proof(tools['bend'],a.output/model/'REFERENCE.bend',a.output/model,'reference',kernel=a.kernel)
        for i,mutation in enumerate(record['mutations']):
            text=source.read_text()
            if text.count(mutation['remove'])!=1:raise ValueError('ambiguous negative control')
            changed=compile_case(tools,text.replace(mutation['remove'],'',1).encode(),json.loads(initial.read_text()),a.output/f'{model}-mutant-{i}')
            if not mismatches(changed):raise ValueError('negative control survived')
            if not a.conformance_only:proof(tools['bend'],a.output/f'{model}-mutant-{i}'/'PROOF.bend',a.output/f'{model}-mutant-{i}','negative-control',('- expected :','- observed :'))
        summary['models'][model]={'rows':len(ir['transitions']),'negative_controls':len(record['mutations']),'source_sha256':sha(source),'initial_sha256':sha(initial)}
    summary['status']='conformance-only' if a.conformance_only else 'checked'
    summary['checker_sha256']=sha(Path(__file__));summary['dependencies_sha256']=sha(ROOT/'proofs/dependencies.lock.json')
finally:
    (a.output/'result.json').write_text(json.dumps(summary,indent=2)+'\n')
print(json.dumps(summary))
