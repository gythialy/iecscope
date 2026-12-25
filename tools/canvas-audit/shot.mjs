import { chromium } from 'playwright';
const DIR='/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project';
const OUT='/tmp/app/shots';
import fs from 'node:fs'; fs.mkdirSync(OUT,{recursive:true});
const b=await chromium.launch(); const p=await b.newPage({viewport:{width:1440,height:900},deviceScaleFactor:1});
for(const f of process.argv.slice(2)){
  await p.goto('file://'+encodeURI(DIR+'/'+f)); await p.waitForTimeout(420);
  await p.screenshot({path:OUT+'/'+f.replace('.dc.html','.png'), fullPage:false});
  console.log('shot', f);
}
await b.close();
