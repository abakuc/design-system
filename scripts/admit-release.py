"""Exact manifest/version admission after CI has passed the required verification jobs."""
import argparse,json,re
from design_system import ROOT,sha
from policy import step
p=argparse.ArgumentParser();p.add_argument('--reviewed-manifest',required=True);p.add_argument('--tag',required=True);p.add_argument('--proof',required=True);a=p.parse_args()
package=json.loads((ROOT/'package.json').read_text());proof=json.loads(open(a.proof).read())
current=a.tag=='v'+package['version'] and re.fullmatch(r'[a-f0-9]{64}',a.reviewed_manifest) is not None
reviewed=sha((ROOT/'dist/manifest.json').read_bytes())==a.reviewed_manifest
verified=proof.get('status')=='checked' and proof.get('checker_sha256')=='sha256:'+sha((ROOT/'proofs/check.py').read_bytes()) and proof.get('dependencies_sha256')=='sha256:'+sha((ROOT/'proofs/dependencies.lock.json').read_bytes())
for model in ('typography','design-system'):
    evidence=proof.get('models',{}).get(model,{})
    verified=verified and evidence.get('source_sha256')=='sha256:'+sha((ROOT/'specs'/f'{model}.allium').read_bytes()) and evidence.get('initial_sha256')=='sha256:'+sha((ROOT/'specs'/f'{model}.initial.json').read_bytes())
_,accepted=step('design-system',{'stage':'candidate','current':'no','verified':'no','reviewed':'no'},'Admit',{k:'yes' if v else 'no' for k,v in dict(current=current,verified=verified,reviewed=reviewed).items()})
if not accepted:raise SystemExit('Release denied: stale version/manifest or missing exact checked proof')
print('Exact candidate admitted under workflow-dispatch review; not independent visual or production approval')
