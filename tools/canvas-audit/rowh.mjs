import { chromium } from 'playwright';
const D='/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project/';
const b=await chromium.launch(); const p=await b.newPage({viewport:{width:1440,height:900}});
for(const f of ['Objects-A','Telegrams-A','Files-A','DatasetEditor-A','Assets-A']){
  await p.goto('file://'+D+f+'.dc.html'); await p.waitForTimeout(180);
  const r=await p.evaluate(()=>{
    const hs=[...document.querySelectorAll('tbody tr')].map(x=>Math.round(x.getBoundingClientRect().height));
    return {uniq:[...new Set(hs)], n:hs.length};
  });
  console.log(f.padEnd(20), '行高:', r.uniq.join('/'), `(${r.n} 行)`);
}
await b.close();
