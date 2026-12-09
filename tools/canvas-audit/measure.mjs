import { chromium } from 'playwright';
const D='/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project/';
const BOARDS=['Overview-A','OverviewEdit-A','Workspace-A','Objects-A','Telegrams-A','Files-A',
              'InstanceSettings-A','SidebarMenus-A','Instances-A','Wizard1-A','Wizard2-A',
              'Wizard3-A','Assets-A','DatasetEditor-A','Detail-A',
              'Settings-A','SettingsAppearance-A','SettingsData-A','SettingsRecords-A','SettingsAgent-A'];
const b=await chromium.launch(); const p=await b.newPage({viewport:{width:1440,height:900}});
for(const f of BOARDS){
  await p.goto('file://'+D+f+'.dc.html'); await p.waitForTimeout(180);
  const r=await p.evaluate(()=>{
    const q=s=>document.querySelector(s);
    const box=e=>e?{w:Math.round(e.getBoundingClientRect().width),h:Math.round(e.getBoundingClientRect().height)}:null;
    return {
      sidebar: box(q('.sidebar')), toolbar: box(q('.toolbar')), head: box(q('.headrow')),
      status: box(q('.status')), win: box(q('.win')), winbar: box(q('.winbar')),
      main: box(q('.workspace,.ov,.obj,.ws2,.logfull,.filews,.settings,.inst,.wiz,.assets,.ds,.det')),
      tables: document.querySelectorAll('table').length,
      rows: document.querySelectorAll('tbody tr').length,
    };
  });
  console.log(JSON.stringify({f, ...r}));
}
await b.close();
