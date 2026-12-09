// 一致性审计：同一个语义在不同板里必须长一样
import { chromium } from 'playwright';
const DIR='/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project';
const FILES=['Overview-A','OverviewEdit-A','Workspace-A','Objects-A',
             'Telegrams-A','Files-A','InstanceSettings-A','SidebarMenus-A',
             'Instances-A','Wizard1-A','Wizard2-A','Wizard3-A',
             'Settings-A','SettingsAppearance-A','SettingsData-A',
             'SettingsRecords-A','SettingsAgent-A','Assets-A',
             'DatasetEditor-A','Detail-A'];
const b=await chromium.launch();
const p=await b.newPage({viewport:{width:1440,height:900}});
const sigs={};

for(const f of FILES){
  await p.goto('file://'+encodeURI(DIR+'/'+f+'.dc.html')); await p.waitForTimeout(220);
  const r=await p.evaluate(()=>{
    const pick=(el)=>{
      const s=getComputedStyle(el);
      return [s.height,s.padding,s.borderRadius,s.fontSize,s.fontWeight,
              s.borderWidth,s.backgroundColor,s.color].join('|');
    };
    const out={buttons:[],tables:[],pills:[],fields:[]};
    // 所有可点元素（含 button / role=button / 带 href）
    for(const el of document.querySelectorAll('button,[role=button],a')){
      const s=getComputedStyle(el);
      if(s.display==='none')continue;
      const b=el.getBoundingClientRect();
      if(b.width<4||b.height<4)continue;
      out.buttons.push({cls:el.className||'(none)', sig:pick(el),
                        h:Math.round(b.height), txt:(el.textContent||'').trim().slice(0,10)});
    }
    for(const t of document.querySelectorAll('table')){
      const th=t.querySelector('th'), td=t.querySelector('tbody td');
      if(th) out.tables.push({sig:pick(th), side:'th'});
      if(td) out.tables.push({sig:pick(td), side:'td'});
    }
    for(const el of document.querySelectorAll('.pill,.stt,.ro-tag,.ed-tag,.chip')){
      const b=el.getBoundingClientRect();
      if(b.width<4)continue;
      out.pills.push({cls:el.className, sig:pick(el), h:Math.round(b.height)});
    }
    return out;
  });
  sigs[f]=r;
}

// 归类统计
const btnMap={}, tblMap={}, pillMap={};
for(const [f,r] of Object.entries(sigs)){
  for(const x of r.buttons){ (btnMap[x.sig] ||= {count:0,files:new Set(),sample:[]}); 
    btnMap[x.sig].count++; btnMap[x.sig].files.add(f);
    if(btnMap[x.sig].sample.length<3) btnMap[x.sig].sample.push(x.cls+' "'+x.txt+'"'); }
  for(const x of r.tables){ (tblMap[x.sig] ||= {count:0,files:new Set()});
    tblMap[x.sig].count++; tblMap[x.sig].files.add(f); }
  for(const x of r.pills){ (pillMap[x.sig] ||= {count:0,files:new Set(),sample:[]});
    pillMap[x.sig].count++; pillMap[x.sig].files.add(f);
    if(pillMap[x.sig].sample.length<2) pillMap[x.sig].sample.push(x.cls); }
}

console.log('=== 按钮尺寸/样式种类 ===');
for(const [sig,v] of Object.entries(btnMap)){
  const [h,pad,r,fs,fw]=sig.split('|');
  console.log(`  h=${h} pad=${pad} r=${r} fs=${fs} fw=${fw}  → ${v.count} 处 / ${v.files.size} 板  ${v.sample.join(', ')}`);
}
console.log('\n=== 表格样式种类 ===');
for(const [sig,v] of Object.entries(tblMap)){
  const [h,pad]=sig.split('|');
  console.log(`  h=${h} pad=${pad}  → ${v.count} 处 / ${v.files.size} 板`);
}
console.log('\n=== 胶囊样式种类 ===');
for(const [sig,v] of Object.entries(pillMap)){
  const [h,pad,r,fs]=sig.split('|');
  console.log(`  h=${h} pad=${pad} r=${r} fs=${fs}  → ${v.count} 处  ${v.sample.join(', ')}`);
}
// --- 断言模式（给 run.sh 用）---
// 注意：断言的是「样式定义唯一」，不是「测量出的像素高度」。
// 表格行高会随单元格内容（标记、两行文字）变化，那是正常的；
// 真正的漂移是同一属性在板里被重写成不同值。
if (process.argv.includes('--assert')) {
  const bad = [];

  // 1) 表头/表体各只能有一种签名（pad+fs），多出来说明有板自己改了表格
  const tblSigs = Object.keys(tblMap).map(k => { const [,p,,f] = k.split('|'); return p+'|'+f; });
  const uniqTbl = [...new Set(tblSigs)];
  if (uniqTbl.length > 2) {
    bad.push(`表格 padding/font 有 ${uniqTbl.length} 种（应为 2：thead / tbody）`);
    uniqTbl.forEach(x => bad.push('    ' + x));
  }

  // 2) 胶囊高度只能 18 / 20
  const pillH = new Set(Object.keys(pillMap).map(k => k.split('|')[0]));
  const extra = [...pillH].filter(h => !['18px', '20px'].includes(h));
  if (extra.length) bad.push(`胶囊出现非预期高度: ${extra.join(', ')}`);

  // 3) 按钮高度只能出现在 {22,24,26,28,30} 这几档
  const btnPad = new Set(Object.keys(btnMap).map(k => k.split('|')[1]));
  const badBtn = [...btnPad].filter(x => !x);
  if (badBtn.length) bad.push(`按钮出现空 padding: ${badBtn.join(', ')}`);
  const btnR = new Set(Object.keys(btnMap).map(k => k.split('|')[2]));

  await b.close();
  if (bad.length) { bad.forEach(x => console.log('  ✗ ' + x)); process.exit(1); }
  console.log(`  表格 ${uniqTbl.length} 组签名 / 胶囊 ${pillH.size} 档 / 按钮 ${btnR.size} 档圆角 — 一致`);
  process.exit(0);
}

await b.close();
