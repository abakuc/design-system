"""Run the proof consumer in a bounded, network-disabled Linux ARM64 container."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import uuid

p=argparse.ArgumentParser(description=__doc__)
for key in ('docs','tools','kernel','output'):p.add_argument('--'+key,type=Path,required=True)
a=p.parse_args()
root=Path(__file__).resolve().parents[1]
for key in ('docs','tools','kernel','output'):setattr(a,key,getattr(a,key).resolve())
if a.output.exists():raise SystemExit('Evidence output must be new')
a.output.parent.mkdir(parents=True,exist_ok=True)
image=json.loads((a.docs/'proofs/portable/kernel-build.lock.json').read_text())['image']
name='design-system-proof-'+uuid.uuid4().hex
command=['docker','run','--rm','--platform','linux/arm64','--name',name,'--network','none','--read-only','--cap-drop','ALL','--security-opt','no-new-privileges','--user',f'{os.getuid()}:{os.getgid()}','--cpus','2','--memory','4g','--pids-limit','128','--tmpfs',f'/tmp:rw,noexec,nosuid,size=64m,uid={os.getuid()},gid={os.getgid()},mode=0700',
 '--mount',f'type=bind,src={root},dst=/design-system,readonly','--mount',f'type=bind,src={a.docs},dst=/docs,readonly','--mount',f'type=bind,src={a.tools},dst=/tools,readonly','--mount',f'type=bind,src={a.kernel},dst=/kernel,readonly','--mount',f'type=bind,src={a.output.parent},dst=/output',image,
 'python3','-B','/design-system/proofs/check.py','--docs','/docs','--tools','/tools','--kernel','/kernel','--output','/output/'+a.output.name]
try:subprocess.run(command,check=True,timeout=900)
finally:subprocess.run(['docker','rm','--force',name],capture_output=True,timeout=30)
