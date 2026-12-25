import { chromium } from 'playwright';
const D='/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project/';
const b=await chromium.launch(); const p=await b.newPage({viewport:{width:1440,height:900}});
for(const f of ['Workspace-A','Objects-A','Telegrams-A','Files-A','InstanceSettings-A']){
  await p.goto('file://'+D+f+'.dc.html'); await p.waitForTimeout(220);
  const r=await p.evaluate(()=>{
    const t=document.querySelector('table'); if(!t) return null;
    const td=t.querySelector('tbody td'); const cs=getComputedStyle(td);
    return {pad:cs.padding,fs:cs.fontSize,lh:cs.lineHeight,h:Math.round(td.getBoundingClientRect().height),
            cls:td.className};
  });
  console.log(f, JSON.stringify(r));
}
await b.close();
