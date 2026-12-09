// 第三道：像素级空白检测。把板渲染成图，统计"主内容区"里的空白占比。
import { chromium } from 'playwright';
const DIR='/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project';
const files=process.argv.slice(2);
const b=await chromium.launch();
const p=await b.newPage({viewport:{width:1440,height:900}});
const out=[];
for(const f of files){
  await p.goto('file://'+encodeURI(DIR+'/'+f)); await p.waitForTimeout(350);
  const r=await p.evaluate(()=>{
    // 把主内容区切成 40x40 的格子，看哪些格子里没有任何可见元素
    const main=document.querySelector('.workspace,.ov,.obj,.ws2,.logfull,.filews,.settings,.inst,.wiz,.assets,.ds,.logfull');
    if(!main) return {skip:true};
    const mr=main.getBoundingClientRect();
    const GRID=40;
    const cols=Math.floor(mr.width/GRID), rows=Math.floor(mr.height/GRID);
    const cells=new Array(cols*rows).fill(false);
    // 收集主区内所有可见叶子元素（有背景或被文字占位）
    const marks=[...main.querySelectorAll('*')].filter(el=>{
      const s=getComputedStyle(el);
      if(s.display==='none'||s.visibility==='hidden'||s.opacity==='0')return false;
      const b=el.getBoundingClientRect();
      if(b.width<2||b.height<2)return false;
      // 有背景色 / 有边框 / 有文字
      const hasBg = s.backgroundColor && !/rgba\(0, 0, 0, 0\)/.test(s.backgroundColor);
      const hasBorder = parseFloat(s.borderTopWidth)>0 && !/rgba\(0, 0, 0, 0\)/.test(s.borderTopColor);
      const hasText = (el.children.length===0) && (el.textContent||'').trim().length>0;
      const isCtrl = /^(BUTTON|INPUT|SELECT|TEXTAREA|TABLE|TD|TH)$/.test(el.tagName);
      return hasBg||hasBorder||hasText||isCtrl;
    }).map(el=>el.getBoundingClientRect());
    for(const b of marks){
      const c0=Math.max(0,Math.floor((b.left-mr.left)/GRID));
      const c1=Math.min(cols-1,Math.floor((b.right-mr.left)/GRID));
      const r0=Math.max(0,Math.floor((b.top-mr.top)/GRID));
      const r1=Math.min(rows-1,Math.floor((b.bottom-mr.top)/GRID));
      for(let y=r0;y<=r1;y++)for(let x=c0;x<=c1;x++) cells[y*cols+x]=true;
    }
    const empty=cells.filter(c=>!c).length;
    const pct=+(empty/cells.length*100).toFixed(1);
    // 找出最大连续空白矩形（按行统计）
    let maxRun=0, runAt=0, curRun=0, curStart=0;
    for(let y=0;y<rows;y++){
      const rowEmpty=cells.slice(y*cols,(y+1)*cols).every(c=>!c);
      if(rowEmpty){ if(curRun===0)curStart=y; curRun++; if(curRun>maxRun){maxRun=curRun;runAt=curStart;} }
      else curRun=0;
    }
    return {emptyPct:pct, blankRows:maxRun, blankFromRow:runAt,
            blankPx:maxRun*GRID, mainH:Math.round(mr.height)};
  });
  out.push({file:f, ...r});
}
await b.close();
console.log(JSON.stringify(out,null,1));
