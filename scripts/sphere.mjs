// Encode the supplied, text-free artwork at its original dimensions.
import sharp from 'sharp';
import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';

const dir='components/src/visuals/';
const hash=bytes=>createHash('sha256').update(bytes).digest('hex');
const provenance=JSON.parse(readFileSync('icons/homepage-assets.json'));
const index=JSON.parse(readFileSync(dir+'index.json'));
const input=readFileSync(process.argv[2]);
assert.equal(hash(input),provenance.sphere_source_sha256);
const {data,info}=await sharp(input).webp({quality:94,effort:6,smartSubsample:true}).toBuffer({resolveWithObject:true});
const asset=index.assets.find(entry=>entry.id==='sphere');
Object.assign(asset,{width:info.width,height:info.height,sha256:hash(data),label:'Engineering sphere and particle waves'});
writeFileSync(dir+asset.file,data);
writeFileSync(dir+'index.json',JSON.stringify(index,null,2)+'\n');
