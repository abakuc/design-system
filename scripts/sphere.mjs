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
let seed;
const rand=()=>((seed=Math.imul(seed,1664525)+1013904223>>>0)/4294967296);
const {PI,sin,cos,abs,exp,hypot,round,min,max}=Math;
const cold=[.024,.46,1], hot=[1,.38,.017];
const mix=t=>cold.map((v,i)=>v+(hot[i]-v)*max(0,min(1,t)));
// Project wave fronts into a shallow plane. Alternating broken highlights
// and dark troughs widen in the foreground as the viewing angle increases.
function water(dot,cx,horizon,halfWidth,depth){
  const scale=halfWidth/1200;
  for(let row=0;row<depth;row++){
    const z=row/depth,drift=rand()-.5;
    const swell=sin(row*.41+sin(row*.12))+sin(row*1.43);
    for(let x=0;x<2*halfWidth;x+=2){
      const u=(x-cx)/scale;
      const d=z+.014*sin(u/31+row*.11)+.01*sin(u/64-row*.07);
      const r=hypot(u,1150*d/(.75+d))+7*sin(u/97+d*10);
      const phase=42*Math.log(1+r/240)+.24*sin(u/34+row*.03)+.08*swell;
      const ridge=(.5+.5*cos(phase))**9;
      const shimmer=.35+.65*rand()**2;
      const fade=min(1,z/.18)*exp(-((u/920)**2));
      const power=(.09+.56*ridge)*shimmer*(1-z)**1.4*fade;
      const c=mix(.5+u/330+sin(r/82)*.32);
      const y=horizon+row+4*sin(u/85+row*.04)+3*cos(u/47-row*.06);
      dot(x,y,2.4,c,power,.96);
      if(rand()<.04)dot(x,y,rand()*15+2,c,power*rand()*3,.65);
      // Light from the rim fragments into two diverging paths.
      const delta=abs(u)-(55+170*Math.sqrt(z)+drift*85+24*swell);
      const light=min(1,z*32)*exp(-((delta/(70+90*z))**2))*(1-z)**2;
      if(light>.002)dot(x,y,3,c,light*shimmer*(.6+ridge+drift),1.1);
    }
  }
  for(let j=0;j<24;j++){
    const radius=50+j*32+rand()*13,phase=rand()*PI*2;
    for(let i=0;i<1200;i++){
      const a=PI*i/1200,u=radius*cos(a);
      const y=horizon+depth*(radius/850)**1.45*sin(a)+3*sin(a*12+phase)+rand()*3;
      const p=min(1,5*sin(a))*(1-radius/870)*(.5+.5*sin(a*8+phase))*rand()**2;
      dot(cx+scale*u,y,.6+rand(),mix(.5+u/230),p*2.2);
    }
  }
}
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
    let im=sharp(Buffer.from(raw.map((v,i)=>{
      const x=Math.floor(i/3)%w,y=Math.floor(i/(3*w));
      // Feather the edges and reserve contrast where labels can wrap over the orbit.
      const clear=min(1,max(0,(x-190)/80,(680-y)/90,(y-913)/80));
      const upperLeft=min(1,max(0,(x-230)/110,(y-325)/110));
      const fade=id==="sphere"?min(.25+.75*upperLeft,.25+.75*clear,x/60,(w-1-x)/60):1;
      return round(255*fade*(1-exp(-v)));
    })),{raw:{width:w,height:h,channels:3}});
    if(overlay)im=im.composite([overlay]);
    const buf=await im.webp({quality:id==="sphere"?74:54,effort:6,smartSubsample:true}).toBuffer();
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
  // Keep the globe and stream independent of the number of floor samples.
  seed=2592589174;
  // Alternate offsets keep the triangular facets staggered across the limb.
  let prev;
  for(const [k,r] of [258,344,411,461,489,501].entries()){
    const ring=[];
    for(let i=0;i<31;i++){
      const t=2*PI*(i+rand()*.52+(k%2)*.5)/31;
      const radius=r-(508-r)*rand()*.24;
      ring.push([cx+radius*cos(t),cy+radius*sin(t)]);
    }
    for(let i=0;i<31;i++){
      const [x,y]=ring[i],c=mix(.5+(x-cx)/270);
      const p=((r-240)/265)**2*(.12+rand()**2*2);
      line(ring[i],ring[(i+1)%31],c,p);
      if(prev)for(const j of [i,i+(k%2?1:-1)])line(ring[i],prev[(j+31)%31],c,p*.8);
      star(x,y,c,p*1.55);
    }
    prev=ring;
  }
  // Thin, offset arcs converge only in bright patches. No continuous outline.
  for(let j=0;j<72;j++){
    const start=rand()*2*PI,span=.24+rand()*1.6,dr=rand()*38-21;
    for(let i=0;i<520;i++){
      const u=i/520,t=start+span*u,r=R+dr*sin(PI*u);
      const x=cx+r*cos(t),y=cy+r*sin(t),c=mix(.5+cos(t)*2);
      const p=(.18+.82*sin(t*2)**2)*rand();
      dot(x,y,1.25,c,p*2);
      if(i%8===0)dot(x,y,13,c,p*.17);
      if(i%60===0)dot(x,y,60,c,p*.12);
      const d=(rand()-.45)*rand()**2*180;
      dot(x+d*cos(t),y+d*sin(t),.5+rand()*1.2,c,rand()**7*3);
    }
  }
  // Project a twisted ribbon behind the globe, emerging below the live type.
  for(let j=0;j<85;j++){
    const phase=rand()*2*PI,offset=rand()-.5;
    for(let i=0;i<980;i++){
      const t=(i+rand())*2*PI/980;
      const x=cx+(cos(t)<0?573:653)*cos(t)+offset*55*cos(t);
      const y=673+312*sin(t)-79*cos(t)+offset*113*cos(3*t+.4)+8*sin(t*4+phase);
      if(sin(t)<0&&hypot(x-cx,y-cy)<R)continue;
      const c=mix(.45+(x-cx)/400),p=(.15+.85*cos(3*t+.7)**2)*max(0,min(1,(x-115)/125,(1430-x)/80));
      const dust=(rand()-.5)*rand()**3*145;
      dot(x+dust*.35,y+dust,1+rand()*.55,c,p*rand()**4*2.3);
      if(j%12===0&&sin(t)>0)dot(x,y,1.65,c,p*3.1);
      if(i%13===0)dot(x,y,10,c,p*.087);
      if(rand()<.0006)star(x,y,c,p);
    }
  }
  const waveSeed=seed;
  // Fold a fan of particle paths around each limb. Keep the brightest
  // caustics below the signature and carry their colour into the floor.
  for(const side of [-1,1]){
    const c=side<0?cold:hot;
    for(let j=0;j<32;j++){
      const phase=rand()*2*PI,spread=rand();
      for(let i=0;i<630;i++){
        const t=PI*(i+rand())/630;
        const x=cx+side*(260+(275+spread*160)*sin(t)+10*sin(5*t+phase));
        const y=579-(432-spread*91)*cos(t)+45*sin(3*t+phase);
        if(hypot(x-cx,y-cy)<R-6)continue;
        const p=(1-spread*.75)*min(1,(y-100)/200);
        dot(x,y+rand()*6,.75+rand(),c,rand()**3*p*.97);
        if(i%12===0)dot(x,y,20,c,p*.032);
      }
    }
  }
  water(dot,720,1078,720,250);
  seed=waveSeed;
  const input=await sharp(mark).resize(850).png().toBuffer();
  await save('sphere','Engineering sphere with Abakuc waveform',{input,left:295,top:179,blend:'screen'});
}
{
  const {dot,star,save}=field(2400,250);
  water(dot,1462,34,1200,216);
  // Independent filaments fan out between crossings. Leave space for the globe.
  for(let i=0;i<54;i++){
    const strand=rand()-.5,phase=rand()*PI*2;
    for(let x=0;x<2400;x+=1+rand()*2){
      const t=x/2400;
      const crest=135+39*sin(7*PI*t-.8)-62*exp(-(((t-.31)/.056)**2))-65*exp(-(((t-.90)/.054)**2))
        +strand*74*sin(21*t-1)+5*cos(28*t+phase);
      const edge=min(1,abs(t-.609)*4);
      const y=crest*edge+(42+strand*28+9*sin(42*t+phase))*(1-edge);
      const c=mix(.1+1.8*sin(6*PI*t-2.85+strand*.85)-1.7*exp(-(((t-.31)/.057)**2)));
      const dy=(rand()-.5)*rand()**3*156;
      const p=(.11+.89*edge)*min(1,(y+dy)/25,(250-y-dy)/25);
      if(p<=0)continue;
      if(i%8===0)dot(x,y,1.15,c,p*1.4);
      dot(x,y+dy,.55+rand()*.9,c,p*rand()**5*2.1);
      if(rand()<.09)dot(x,y,12,c,p*.018);
      if(rand()<.0009)star(x,y+dy,c,rand()*p);
    }
  }
  await save('particle-stream','Blue and amber particle stream');
}
write(dir+'index.json',JSON.stringify(index,null,2)+'\n');
