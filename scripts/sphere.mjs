// Offline artwork generator. Run at repository root with the lockfile's sharp.
import sharp from 'sharp';
import {readFileSync as read, writeFileSync as write} from 'node:fs';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
const dir='components/src/visuals/';
const index=JSON.parse(read(dir+'index.json'));
const hash=b=>createHash('sha256').update(b).digest('hex');
const mark=read(dir+'mark.webp');
assert.equal(hash(mark),index.assets.find(a=>a.id==='mark').sha256);
let seed=112358;
const rand=()=>((seed=Math.imul(seed,1664525)+1013904223>>>0)/4294967296);
const {PI,sin,cos,abs,exp,hypot,round,min,max}=Math;
const cold=[.024,.46,1], hot=[1,.38,.017];
const mix=t=>cold.map((v,i)=>v+(hot[i]-v)*max(0,min(1,t)));
function field(w,h){
  const raw=new Float32Array(w*h*3);
  function dot(x,y,r,c,p,ry=r){
    const a=2.5*r,b=2.5*ry;
    for(let j=max(0,Math.floor(y-b));j<=min(y+b,h-1);j++){
      const q=p*exp(-(((j-y)/ry)**2));
      for(let i=max(0,Math.floor(x-a));i<=min(x+a,w-1);i++){
        const t=q*exp(-(((i-x)/r)**2)),k=(j*w+i)*3;
        raw[k]+=c[0]*t;raw[k+1]+=c[1]*t;raw[k+2]+=c[2]*t;
      }
    }
  }
  function line([x,y],[a,b],c,p){
    const n=Math.ceil(hypot(a-x,b-y));
    for(let i=0;i<n;i++)dot(x+(a-x)*i/n,y+(b-y)*i/n,1,c,p*.56);
  }
  function star(x,y,c,p){
    dot(x,y,21,c,p*.3);dot(x,y,6,c,p);dot(x,y,2,[1,1,1],p*2);
    dot(x,y,23,c,p*.6,1);dot(x,y,1,c,p*.5,17);
  }
  async function save(id,label,overlay){
    let im=sharp(Buffer.from(raw.map(v=>round(255*(1-exp(-v))))),{raw:{width:w,height:h,channels:3}});
    if(overlay)im=im.composite([overlay]);
    const buf=await im.webp({quality:id==="sphere"?83:69,smartSubsample:true}).toBuffer();
    const file=id+'.webp';
    write(dir+file,buf);
    index.assets=index.assets.filter(x=>x.id!==id);
    index.assets.push({id,file,label,group:'Brand',width:w,height:h,sha256:hash(buf),source:'scripts/sphere.mjs'});
  }
  return {dot,line,star,save};
}
{
  const {dot,line,star,save}=field(1440,1344);
  const cx=720,cy=600,R=500;
  // Ground lights, elliptical contacts and reflections.
  for(const side of [-1,1]){
    const c=side<0?cold:hot;
    dot(cx+side*248,1114,205,c,1,33);
    dot(cx+side*248,1170,60,c,.45,87);
    for(let j=0;j<63;j++)dot(cx+side*248+rand()*90-45,1110+rand()*175,15+rand()*85,c,rand()*.35,1);
  }
  for(const [rx,ry,p] of [[635,59,1],[697,90,.3],[407,31,.42]]){
    for(let i=0;i<4200;i++){
      const t=i*2*PI/4200,x=cx+rx*cos(t),y=1092+ry*sin(t),c=mix(.5+cos(t)*2);
      if(y<1092&&hypot(x-cx,y-cy)<R)continue;
      dot(x,y,2.8,c,p);if(!(i%12))dot(x,y,22,c,.14*p);
    }
  }
  // Irregular polar tessellation. Keep the centre quiet for live type.
  let prev;
  for(const r of [285,354,409,452,481,497]){
    const ring=[];
    for(let i=0;i<32;i++){
      const t=2*PI*(i+rand()*.55+(prev?.length? .36:0))/32;
      const radius=r-(500-r)*rand()*.23;
      ring.push([cx+radius*cos(t),cy+radius*sin(t)]);
    }
    for(let i=0;i<32;i++){
      const [x,y]=ring[i], c=mix(.5+(x-cx)/235), p=((r-245)/270)**2*(.33+rand()*1.3);
      line(ring[i],ring[(i+1)%32],c,p);
      if(prev)for(let j of [i,(i+1)%32])line(ring[i],prev[j],c,p*.75);
      star(x,y,c,p);
    }
    prev=ring;
  }
  for(let i=0;i<4096;i++){
    const t=i*PI/2048,x=cx+R*cos(t),y=cy+R*sin(t),c=mix(.5+cos(t)*1.9);
    dot(x,y,2.8,c,1.5);dot(x,y,1.3,[1,1,1],.8);
    if(i%8===0)dot(x,y,18,c,.38);
    if(i%40===0)dot(x,y,67,c,.16);
    if(i%90===0)dot(x,y,129,c,.055);
    const a=rand()*130-100;
    dot(x+a*cos(t),y+a*sin(t),rand()*1.6,c,rand()*.85);
  }
  const input=await sharp(mark).resize(850).png().toBuffer();
  await save('sphere','Engineering sphere with Abakuc waveform',{input,left:295,top:179,blend:'screen'});
}
{
  const {dot,star,save}=field(2400,250);
  for(let x=0;x<2400;x++){
    const t=x/2400, y=119-42*sin(7*PI*t+.7)-35*sin(4.8*PI*t-2);
    const c=mix(.5+2.7*sin(6*PI*t-2.9)),power=min(1,abs(t-.60)*5);
    dot(x,y,1.4,c,1.5*power);dot(x,y,8,c,.052*power);
    if(x%6===0)dot(x,y,34,c,.024*power);
    for(let i=0;i<6;i++){
      const dy=sin(x/94+i*.42)*i*3;
      dot(x,y+dy,.85,c,.34*power);
      dot(x,y+dy+(rand()-.5)*rand()*165,rand()*1.45,c,rand()*1.6*power);
    }
    if(rand()<.012)star(x,y,c,rand()*power);
  }
  await save('particle-stream','Blue and amber particle stream');
}
write(dir+'index.json',JSON.stringify(index,null,2)+'\n');
