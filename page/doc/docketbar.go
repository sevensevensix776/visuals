package doc

// The Docket bar (preview, PAGE_NEXT=1): a slim top bar with a home link and a search button, a Cmd-K palette over
// /search.json, a read/unread record in localStorage, and copy buttons on code. One <style> and one <script>, inline.

// DocketBarTag returns the bar's style and script. Callers add it only when Next() is true.
func DocketBarTag() string {
	return `<style id="dbar-style">` + docketBarCSS + `</style><script id="dbar-script">` + docketBarJS + `</script>`
}

const docketBarCSS = `
.dbar{position:sticky;top:0;z-index:9990;display:flex;align-items:center;justify-content:space-between;gap:12px;height:32px;margin:-22px -16px 14px;padding:0 16px;font:13px/1 var(--font,system-ui,sans-serif);color:var(--muted,#777);border-bottom:1px solid var(--line,#ddd);background:var(--panel,var(--bg,#fff))}
.md h2{scroll-margin-top:calc(40px + var(--dtabs,0px))}
.dbar a{color:var(--muted,#777);text-decoration:none}.dbar .dsync{color:#b45309;font-size:12px;margin-left:8px}.top .eyebrow{min-width:0;overflow-wrap:anywhere}.cxl span{white-space:normal;overflow-wrap:normal}.cxl{overflow-x:hidden;overflow-x:clip}.cxl span:last-child{display:flex;justify-content:flex-end}.ask .v{min-width:0;overflow-wrap:anywhere}.xall{top:calc(var(--dtabs,0px) + 40px)}.dbar a:hover{color:var(--accent,#6b4eff)}
.dbar button{font:inherit;color:var(--muted,#777);background:var(--soft,transparent);border:1px solid var(--line,#ddd);border-radius:var(--r-card);padding:4px 10px;cursor:pointer}
.dbar button:hover{color:var(--fg,#111);border-color:var(--accent,#6b4eff)}
.dbar .dsm{display:none}
/* phone: a 44px tall hit area for the link and the buttons, drawn by an invisible ::after inside a 44px bar (an ::after reaching below the bar stole taps from the first line under it); Expand all does not float on phones: sticky, it covered a line of body text at every scroll position (2026-12-09) */
@media(max-width:640px),(pointer:coarse){.dbar{height:45px}.md h2{scroll-margin-top:calc(53px + var(--dtabs,0px))}.dbar a,.dbar button{position:relative}.dbar a::after,.dbar button::after{content:"";position:absolute;left:-3px;right:-3px;top:-11px;bottom:-11px}.dbar a::after{top:-16px;bottom:-16px}}
/* grids whose column minimum is wider than a phone (.ba 420, .grid2 380): one column instead of 61 px of sideways scroll; baked into pages rendered before 2026-12-09, so the refreshed bar carries the fix */
@media(max-width:640px){.ba,.grid2{grid-template-columns:minmax(0,1fr) !important}}
@media(max-width:640px){.xall{position:static}body>.xall{margin:2px 0 8px auto !important}}
@media(max-width:640px){.dbar .dlg{display:none}.dbar .dsm{display:inline}}
.dpal{position:fixed;inset:0;z-index:10000;display:none;align-items:flex-start;justify-content:center;background:rgba(0,0,0,.45);padding:12vh 8px 0;font-family:var(--font,system-ui,sans-serif)}
.dpal.open{display:flex}
.dpal .dbox{width:100%;max-width:640px;max-height:76vh;overflow:auto;background:var(--panel,#fff);color:var(--fg,#111);border:1px solid var(--line,#ddd);border-radius:var(--r-card);box-shadow:0 12px 40px rgba(0,0,0,.35)}
.dpal input{box-sizing:border-box;width:100%;border:0;border-bottom:1px solid var(--line,#ddd);background:transparent;color:var(--fg,#111);font:16px var(--font,system-ui,sans-serif);padding:14px 16px;outline:0}
.dpal ul{list-style:none;margin:0;padding:6px}
.dpal li{display:flex;align-items:baseline;gap:10px;padding:8px 10px;border-radius:var(--r-card);cursor:pointer}
.dpal li.sel{background:var(--soft,#eee)}
.dpal .dpt{flex:1;min-width:0;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.dpal li.dpft{flex-wrap:wrap;row-gap:2px}.dpal .dps{flex-basis:100%;padding-left:18px;font-size:12px;color:var(--muted,#777);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.dpal .dps mark{background:transparent;color:var(--fg,#111);font-weight:700}
.dpal .dpm{color:var(--muted,#777);font-size:12px;white-space:nowrap}@media (max-width:600px){.dpal li{flex-wrap:wrap;row-gap:2px}.dpt{flex:1 1 calc(100% - 24px);white-space:normal;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}.dpm{flex-basis:100%;padding-left:18px}}
.dpal .dpdot{width:7px;height:7px;border-radius:50%;background:var(--accent,#6b4eff);flex:none;align-self:center}
.dpal .dpdot.off{background:transparent}
.dpal .dstamp{padding:8px 16px 10px;font-size:12px;color:var(--muted,#777);border-top:1px solid var(--line,#ddd)}
.dpal .dhead{font-size:12px;letter-spacing:.04em;text-transform:uppercase;padding:8px 10px 2px}
.dpal li.dlater{position:relative;padding-right:46px}.dpal .dpx{position:absolute;right:6px;top:50%;transform:translateY(-50%);min-width:32px;min-height:32px;border:0;border-radius:var(--r-card);background:transparent;color:var(--muted,#777);font:18px/1 var(--font,system-ui,sans-serif);cursor:pointer}
.dpal .dpx:hover{color:var(--fg,#111);background:var(--soft,#eee)}
.dpal .dnone{padding:14px 16px;color:var(--muted,#777);cursor:default}
.dbar .dgrp{display:flex;gap:6px;align-items:center}
.dbar .dmin{font-variant-numeric:tabular-nums}
.dbar button[aria-pressed="true"]{color:var(--accent-ink,#4b32c8);border-color:var(--accent,#6b4eff)}
.dbar button.dstar{font-size:15px;line-height:1;min-width:34px}
.dbar button.dstar[aria-pressed="true"]{color:var(--accent,#6b4eff)}
.dprog{position:fixed;top:0;left:0;height:3px;width:0;background:var(--accent,#6b4eff);z-index:9999;display:none}
html.dread .dprog{display:block}
html.dread .wrap{max-width:70ch}
html.dread .wrap>.top,html.dread .md{max-width:70ch}
html.dread .md p,html.dread .md li,html.dread .lede{font-size:1.14rem;line-height:1.75}
html.dread .md h2{margin-top:1.4em}
html.dread .md img{max-height:none}
html.dread .md pre{max-width:100%;overflow-x:auto}
@media(max-width:640px){html.dread .md p,html.dread .md li{font-size:1.08rem}}
@media print{html.dread .wrap,html.dread .wrap>.top,html.dread .md{max-width:none}html.dread .md p,html.dread .md li,html.dread .lede{font-size:inherit;line-height:inherit}}
.dsec{position:fixed;inset:0;z-index:10000;display:none;background:rgba(0,0,0,.45);font-family:var(--font,system-ui,sans-serif)}
.dsec.open{display:block}
.dsec .dsbox{position:absolute;left:0;right:0;bottom:0;box-sizing:border-box;max-height:70vh;overflow:auto;background:var(--panel,#fff);color:var(--fg,#111);border:1px solid var(--line,#ddd);border-radius:var(--r-card) var(--r-card) 0 0;padding:6px 8px calc(8px + env(safe-area-inset-bottom,0px));box-shadow:0 -8px 30px rgba(0,0,0,.35)}
.dsec .dshd{padding:10px 10px 4px;font-size:12px;letter-spacing:.04em;text-transform:uppercase;color:var(--muted,#777)}
.dsec button.dsrow{display:flex;align-items:center;gap:10px;box-sizing:border-box;width:100%;min-height:44px;padding:8px 10px;border:0;border-radius:var(--r-card);background:transparent;color:var(--fg,#111);font:15px/1.3 var(--font,system-ui,sans-serif);text-align:left;cursor:pointer}
.dsec button.dsrow:hover,.dsec button.dsrow:focus-visible{background:var(--soft,#eee);outline:0}
.dsec button.dsrow.cur{font-weight:600;color:var(--accent-ink,var(--accent,#6b4eff));box-shadow:inset 3px 0 0 var(--accent,#6b4eff)}
.dsec .dst{flex:1;min-width:0;overflow-wrap:anywhere}
.dsec .dschg{width:8px;height:8px;border-radius:50%;background:var(--accent,#6b4eff);flex:none}
@media(min-width:641px){.dsec{background:transparent}.dsec .dsbox{left:auto;right:16px;bottom:auto;top:44px;width:340px;max-height:70vh;border-radius:var(--r-card);padding-bottom:8px;box-shadow:0 12px 40px rgba(0,0,0,.35)}}
@media print{.dsec{display:none !important}}
.dcopy{position:absolute;top:6px;right:6px;font:12px var(--font,system-ui,sans-serif);padding:3px 8px;border-radius:var(--r-card);border:1px solid var(--line,#ddd);background:var(--panel,#fff);color:var(--muted,#777);cursor:pointer;opacity:0;transition:opacity .12s}
pre:hover>.dcopy,pre:focus-within>.dcopy,.dcopy:focus{opacity:1}
@media(hover:none){.dcopy{opacity:1}}
code.dcc{cursor:copy}
.dtoast{position:fixed;left:50%;bottom:28px;transform:translateX(-50%);background:var(--fg,#111);color:var(--bg,#fff);font:13px var(--font,system-ui,sans-serif);padding:7px 14px;border-radius:var(--r-card);z-index:10001;opacity:0;pointer-events:none;transition:opacity .15s}
.dtoast.on{opacity:1}
@media(prefers-reduced-motion:reduce){.dtoast{transition:none;animation:none}}
@media print{.dbar,.dpal,.dcopy,.dtoast,.dprog{display:none !important}}
`

// OkUJS is the one rule for a Docket link read from storage or the sync server; the bar and the Today home both
// use it: relative, no scheme (':'), no '//', no '..', no '%' (so no encoded escape such as %2e%2e), no backslash.
const OkUJS = `function okU(u){return typeof u==='string'&&u&&u.charAt(0)!=='/'&&u.indexOf('//')<0&&u.indexOf(':')<0&&u.indexOf('..')<0&&u.indexOf('%')<0&&u.indexOf('\\')<0}`

const docketBarJS = `(function(){
var D=document,B=D.body;if(!B||window.__dbar)return;window.__dbar=1;
function ls(f){try{return f()}catch(_){return null}}
// ROOT: where Docket's root lives for this page ('/' on its own host, '/docket/' behind a proxy). search.json, the home link and result links hang off it; seen keys drop it.
var PATH=location.pathname,rm=/^(.*?\/)docs\//.exec(PATH),ROOT=rm?rm[1]:(PATH.indexOf('/docket/')===0?'/docket/':'/');
var key=(PATH.indexOf(ROOT)===0?PATH.slice(ROOT.length):PATH.replace(/^\/+/,''))||'index.html';
var seen=ls(function(){var o=JSON.parse(localStorage.getItem('docket:seen')||'{}');return o&&typeof o==='object'&&!Array.isArray(o)?o:{}})||{};
var prev=seen;
(function(){var o={};for(var k in seen)o[k]=seen[k];o[key]=Date.now();var ks=Object.keys(o);
 if(ks.length>3000){ks.sort(function(a,b){return o[a]-o[b]});ks.slice(0,ks.length-3000).forEach(function(k){delete o[k]})}
 ls(function(){localStorage.setItem('docket:seen',JSON.stringify(o))})})();
var bar=D.createElement('div');bar.className='dbar';
// On Cortana's phone route (/docket/…) its own sticky tab bar sits at the top; the Docket bar sticks just below it.
var ctabs=D.querySelector('nav.docket-tabs');function ctH(){return ctabs&&getComputedStyle(ctabs).position!=='fixed'?ctabs.offsetHeight:0}function ctop(){var h=ctH();if(ctabs){bar.style.top=h+'px';H.style.setProperty('--dtabs',h+'px')}if(h){bar.style.marginTop='0';return}{var cs=getComputedStyle(B);bar.style.marginTop=-(parseFloat(cs.paddingTop)||0)+'px';bar.style.marginLeft=-(parseFloat(cs.paddingLeft)||0)+'px';bar.style.marginRight=-(parseFloat(cs.paddingRight)||0)+'px'}}
var home=D.createElement('a');home.href=ROOT==='/'?'/':ROOT==='/docket/'?'/docket/read':ROOT+'index.html';home.innerHTML='<span class="dlg">← Docket</span><span class="dsm">Docket</span>';
var sb=D.createElement('button');sb.type='button';sb.innerHTML='<span class="dlg">Search &nbsp;⌘K</span><span class="dsm">Search</span>';
var H=D.documentElement,grp=D.createElement('span');grp.className='dgrp';ctop();addEventListener('resize',ctop);
// Reading mode is for docs (served/docs/, or its next-preview/docs-- copy), never a dashboard that happens to use .md.
var md=/(^|\/)docs(\/|--)/.test(location.pathname)?D.querySelector('.md'):null,words=md?(md.textContent||'').split(/\s+/).filter(Boolean).length:0,mins=Math.max(1,Math.round(words/230));
var mn=D.createElement('span');mn.className='dmin dlg';mn.textContent=mins+' min read';
var rb=D.createElement('button');rb.type='button';rb.textContent='Aa';rb.title='Reading mode';rb.setAttribute('aria-label','Reading mode');
var prog=D.createElement('div');prog.className='dprog';B.appendChild(prog);
function setRead(on,save){if(!md)return;H.classList.toggle('dread',on);rb.setAttribute('aria-pressed',on?'true':'false');if(save)ls(function(){localStorage.setItem('docket:read',on?'1':'0')});tick()}
function tick(){if(!H.classList.contains('dread'))return;var m=H.scrollHeight-innerHeight;prog.style.width=(m>0?Math.min(100,100*scrollY/m):100)+'%'}
addEventListener('scroll',tick,{passive:true});
rb.addEventListener('click',function(){setRead(!H.classList.contains('dread'),true)});
if(md){grp.appendChild(mn);grp.appendChild(rb)}
// Read later: a star saves this page to docket:later ([{u,t,at}], newest first, max 50). u is the seen key (path without ROOT). No storage: no button.
// laterGet: null = no storage (no star); a corrupt value or a non-array reads as [] and the next save overwrites it. Each item needs a relative-path u; a bad at becomes now.
` + OkUJS + `
function laterGet(){var raw=ls(function(){return localStorage.getItem('docket:later')||''});if(raw===null)return null;var v=[];try{v=JSON.parse(raw||'[]')}catch(_){v=[]}
 if(!Array.isArray(v))return [];var now=Date.now(),seenU={},out=[];
 v.forEach(function(x){if(!x||typeof x!=='object'||!okU(x.u)||seenU[x.u])return;seenU[x.u]=1;out.push({u:x.u,t:typeof x.t==='string'&&x.t?x.t:x.u,at:typeof x.at==='number'&&isFinite(x.at)&&x.at<=now?x.at:now})});return out}
function laterPut(a){return ls(function(){localStorage.setItem('docket:later',JSON.stringify(a.slice(0,50)));return 1})!==null}
var star=D.createElement('button');star.type='button';star.className='dstar';star.setAttribute('aria-label','Read later');
function starSet(){var a=laterGet()||[],on=a.some(function(x){return x&&x.u===key});star.setAttribute('aria-pressed',on?'true':'false');star.textContent=on?'★':'☆';star.title=on?'Saved to Read later':'Read later'}
star.addEventListener('click',function(){var a=laterGet();if(!a)return;var on=a.some(function(x){return x&&x.u===key});
 a=a.filter(function(x){return x&&x.u!==key});if(!on)a.unshift({u:key,t:D.title,at:Date.now()});
 if(!laterPut(a)){say('Could not save: browser storage is full');return}starSet()});
// The Today home saves itself as "Docket, today": no star there.
var isHome=!!D.querySelector('meta[name="docket-home-next"]')||key==='index.html'||key==='.home-next.html';
// Recently read: a view of a doc (md set: under docs/ with a .md body) lands in docket:recent ([{u,t,at}], newest first, deduped by u, max 30). The inbox, morning pages and dashboards are not recorded. The Today home reads it and never records itself.
function recentClean(raw){var v=[];try{v=JSON.parse(raw||'[]')}catch(_){v=[]}if(!Array.isArray(v))return [];var n=Date.now(),sd={},out=[];
 v.forEach(function(x){if(!x||typeof x!=='object'||!okU(x.u)||sd[x.u])return;sd[x.u]=1;out.push({u:x.u,t:typeof x.t==='string'&&x.t?x.t:x.u,at:typeof x.at==='number'&&isFinite(x.at)&&x.at<=n?x.at:n})});return out}
// Only docs are recorded: a page under docs/ with a .md body. The inbox, morning pages and dashboards are not reading.
if(!isHome&&okU(key)&&md){ls(function(){var a=recentClean(localStorage.getItem('docket:recent')||'').filter(function(x){return x.u!==key});a.unshift({u:key,t:D.title||key,at:Date.now()});localStorage.setItem('docket:recent',JSON.stringify(a.slice(0,30)))})}
if(!isHome&&laterGet()!==null){starSet();grp.appendChild(star);addEventListener('storage',starSet)}
grp.appendChild(sb);
// Sections sheet: docs with 3+ h2 get a button that lists them; tap jumps there (opens a closed <details> first).
var h2s=md?[].slice.call(md.querySelectorAll('h2')):[];
if(h2s.length>=3){
 var sbn=D.createElement('button');sbn.type='button';sbn.textContent='Sections';sbn.setAttribute('aria-haspopup','dialog');sbn.setAttribute('aria-expanded','false');
 var sec=D.createElement('div');sec.className='dsec';sec.setAttribute('role','dialog');sec.setAttribute('aria-modal','true');sec.setAttribute('aria-label','Sections');
 var sbx=D.createElement('div');sbx.className='dsbox';sec.appendChild(sbx);B.appendChild(sec);
 function secId(h,i){if(!h.id)h.id='sec-'+(i+1);return h.id}
 h2s.forEach(function(h,i){secId(h,i)});
 addEventListener('popstate',function(e){var y=e.state&&typeof e.state.dy==='number'?e.state.dy:null;
  if(y===null){var t=location.hash&&D.getElementById(decodeURIComponent(location.hash.slice(1)));y=t?Math.max(0,t.getBoundingClientRect().top+scrollY-bar.offsetHeight-8-ctH()):0}
  scrollTo({top:y,behavior:'auto'})});
 // Back must land where the page was LEFT, not at the jump target: record the scroll position on the current entry when scrolling stops.
 var sst;function saveDy(){try{history.replaceState(Object.assign({},history.state,{dy:scrollY}),'')}catch(_){}}
 addEventListener('scroll',function(){clearTimeout(sst);sst=setTimeout(saveDy,150)},{passive:true});
 // A tap on a link within 150 ms of the last scroll would lose the position: save it at once, in the capture phase, before the page unloads.
 addEventListener('click',function(){clearTimeout(sst);saveDy()},true);
 try{history.scrollRestoration='manual'}catch(_){}
 function h2text(h){var c=h.cloneNode(true);[].forEach.call(c.querySelectorAll('.dchgchip,.dcopy'),function(x){x.remove()});return (c.textContent||'').replace(/\s+/g,' ').trim()}
 function curIdx(){var c=0,lim=bar.getBoundingClientRect().bottom+16;h2s.forEach(function(h,i){if(h.getBoundingClientRect().top<=lim)c=i});return c}
 var lockPrev=null;function lock(on){if(on&&lockPrev===null){lockPrev=H.style.overflow;H.style.overflow='hidden'}else if(!on&&lockPrev!==null){H.style.overflow=lockPrev;lockPrev=null}}
 function secOpen(){sbx.textContent='';sbx.style.top=matchMedia('(min-width:641px)').matches?Math.max(44,bar.getBoundingClientRect().bottom+4)+'px':'';var hd=D.createElement('div');hd.className='dshd';hd.textContent='Sections';sbx.appendChild(hd);var cur=curIdx(),focus=null;
  h2s.forEach(function(h,i){var b=D.createElement('button');b.type='button';b.className='dsrow'+(i===cur?' cur':'');if(i===cur)b.setAttribute('aria-current','true');
   var t=D.createElement('span');t.className='dst';t.textContent=h2text(h);b.appendChild(t);
   if(h.classList.contains('dchg')){var d=D.createElement('span');d.className='dschg';d.title='changed';d.setAttribute('aria-label','changed');b.appendChild(d)}
   b.addEventListener('click',function(){secClose(false);var p=h.parentElement;while(p){if(p.tagName==='DETAILS')p.open=true;p=p.parentElement}
    var y0=scrollY;
    requestAnimationFrame(function(){var y1=Math.max(0,h.getBoundingClientRect().top+scrollY-bar.offsetHeight-8-ctH());scrollTo({top:y1,behavior:'auto'});h.setAttribute('tabindex','-1');h.focus({preventScroll:true});
     // A history entry per jump: the phone back gesture returns to where you were, not out of the doc.
     try{history.scrollRestoration='manual';history.replaceState({dy:y0},'');history.pushState({dy:y1},'','#'+secId(h,i))}catch(_){}})});
   if(i===cur)focus=b;sbx.appendChild(b)});
  sec.classList.add('open');lock(true);sbn.setAttribute('aria-expanded','true');if(focus){focus.focus();if(focus.scrollIntoView)focus.scrollIntoView({block:'nearest'})}}
 function secClose(back){sec.classList.remove('open');lock(false);sbn.setAttribute('aria-expanded','false');if(back!==false)sbn.focus()}
 sbn.addEventListener('click',function(){if(sec.classList.contains('open'))secClose();else secOpen()});
 sec.addEventListener('mousedown',function(e){if(e.target===sec)secClose()});
 D.addEventListener('keydown',function(e){if(pal.classList.contains('open'))return;
  if(e.key==='Escape'&&sec.classList.contains('open')){e.preventDefault();secClose();return}
  if(e.key==='Tab'&&sec.classList.contains('open')){var f=[].slice.call(sbx.querySelectorAll('button'));if(!f.length)return;var a=D.activeElement,i=f.indexOf(a);
   if(i<0){e.preventDefault();f[e.shiftKey?f.length-1:0].focus()}
   else if(e.shiftKey&&i===0){e.preventDefault();f[f.length-1].focus()}
   else if(!e.shiftKey&&i===f.length-1){e.preventDefault();f[0].focus()}}},true);
 grp.insertBefore(sbn,rb);
}
bar.appendChild(home);bar.appendChild(grp);if(ctabs&&ctabs.parentNode)ctabs.after(bar);else B.insertBefore(bar,B.firstChild);
// Restore after the bar is in the page: restoring first let scroll anchoring add the bar height, +37 px per reload (Fable r13).
var s0=history.state;if(s0&&typeof s0.dy==='number')scrollTo(0,s0.dy)
setRead(ls(function(){return localStorage.getItem('docket:read')})==='1',false);
var toast=D.createElement('div');toast.className='dtoast';toast.setAttribute('role','status');B.appendChild(toast);var tt;
function say(m){toast.textContent=m;toast.classList.add('on');clearTimeout(tt);tt=setTimeout(function(){toast.classList.remove('on')},1200)}
function fb(v){var a=D.createElement('textarea');a.value=v;a.style.position='fixed';a.style.opacity='0';B.appendChild(a);a.select();try{D.execCommand('copy')}catch(_){}a.remove()}
function copy(v){function ok(){say('Copied')}
 if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(v).then(ok,function(){fb(v);ok()})}else{fb(v);ok()}}
[].slice.call(D.querySelectorAll('pre')).forEach(function(p){
 if(p.closest('.lb'))return;
 if(getComputedStyle(p).position==='static')p.style.position='relative';
 var txt=(p.querySelector('code')||p).textContent;var b=D.createElement('button');b.type='button';b.className='dcopy';b.textContent='Copy';
 b.addEventListener('click',function(e){e.stopPropagation();var c=p.querySelector('code');copy(txt)});
 p.appendChild(b)});
[].slice.call(D.querySelectorAll('code')).forEach(function(c){
 if(c.closest('pre,a'))return;c.classList.add('dcc');c.title='Click to copy';
 c.addEventListener('click',function(){copy(c.textContent)})});
var pal=D.createElement('div');pal.className='dpal';pal.setAttribute('role','dialog');pal.setAttribute('aria-modal','true');pal.setAttribute('aria-label','Search Docket');
var box=D.createElement('div');box.className='dbox';
var inp=D.createElement('input');inp.type='search';inp.placeholder='Search Docket pages';inp.setAttribute('aria-label','Search');
var list=D.createElement('ul');list.id='dpl';list.setAttribute('role','listbox');list.setAttribute('aria-label','Results');inp.setAttribute('aria-controls','dpl');var stamp=D.createElement('div');stamp.className='dstamp';stamp.hidden=true;box.appendChild(inp);box.appendChild(list);box.appendChild(stamp);pal.appendChild(box);B.appendChild(pal);
var built=null,data=null,failed=false,loading=false,res=[],sel=0,ftTok='',ftCache={},ftRes=[],ftQ='',ftTimer=0;
function load(){if(data||loading)return;loading=true;
 fetch(ROOT+'search.json').then(function(r){if(!r.ok)throw 0;return r.json()}).then(function(j){data=(j&&j.pages)||[];built=j&&j.built;ftTok=(j&&j.ft)||'';loading=false;render();if(inp.value.trim()){clearTimeout(ftTimer);ftRun()}}).catch(function(){failed=true;loading=false;render()})}
function fmt(d){var t=new Date(d);if(isNaN(t))return '';var m=['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'][t.getMonth()],h=t.getHours(),ap=h>=12?'PM':'AM';h=h%12||12;
 return m+' '+t.getDate()+', '+h+':'+('0'+t.getMinutes()).slice(-2)+' '+ap}
function ts(p){var n=Date.parse(p.d);return isNaN(n)?0:n}
function toks(s){return String(s||'').toLowerCase().match(/[\p{L}\p{N}]+/gu)||[]}
function isNum(w){return /^[0-9]+$/.test(w)}
function ed1(a,b){var la=a.length,lb=b.length,i=0;if(a===b)return true;if(Math.abs(la-lb)>1)return false;
 while(i<la&&i<lb&&a[i]===b[i])i++;
 if(la===lb)return a.slice(i+1)===b.slice(i+1)||(a[i]===b[i+1]&&a[i+1]===b[i]&&a.slice(i+2)===b.slice(i+2));
 return la>lb?a.slice(i+1)===b.slice(i):b.slice(i+1)===a.slice(i)}
// search scoring: every word must match; title word-start 3 (+1 whole word) > title substring 1 > excerpt word-start 0.5; +2 title starts with word 1, +2 all words in title; one-typo fallback only under 3 hits; newest breaks ties
function search(q){var ws=toks(q),out=[],i,w;if(!ws.length)return [];
 function run(fuzzy){out=[];data.forEach(function(p){
  if(!p._j){var tw=toks(p.t);p._tw=tw;p._j=' '+tw.join(' ')+' ';p._x=' '+toks(p.x).join(' ')+' ';p._l=String(p.t||'').toLowerCase()}
  var s=0,ok=true,th=true;
  for(i=0;i<ws.length;i++){w=ws[i];
   var nm=isNum(w);
   if(p._j.indexOf(' '+w+' ')>=0)s+=4;else if(!nm&&p._j.indexOf(' '+w)>=0)s+=3;else if(!nm&&p._l.indexOf(w)>=0)s+=1;
   else{th=false;if(nm?p._x.indexOf(' '+w+' ')>=0:p._x.indexOf(' '+w)>=0)s+=0.5;
    else if(fuzzy&&!nm&&w.length>=5&&p._tw.some(function(t){return t.length>=4&&ed1(w,t)}))s+=2;
    else{ok=false;break}}}
  if(!ok)return;if(th)s+=2;if(p._j.indexOf(' '+ws[0])===0)s+=2;
  out.push({p:p,s:s})});
  out.sort(function(a,b){return b.s-a.s||ts(b.p)-ts(a.p)})}
 run(false);if(out.length<3)run(true);
 return out.map(function(o){return o.p}).slice(0,12)}
function note(m){var n=D.createElement('li');n.className='dnone';n.setAttribute('role','presentation');n.textContent=m;list.appendChild(n)}
// Full text (preview): .ft/<key>.json shards hold {b:token,w:{word:[page ids]}}; ids are positions in search.json's pages. A token mismatch or a failed fetch skips it silently.
// The stop list is ftStop in fulltext.go: those words are never indexed, so a query word from it is dropped, not required.
var FTSTOP={};'the and for with from that this your into about what when are was not but has have how its our out all new per via you they them their there then than these those which who whom whose will would could should can may might must been being were had does did done get got any some each every both more most much many such only own same other another also just very too one two over under after before again once here where why while during because between through against above below off out his her him she its itself ours yours theirs let lets use used using like want need see make made say said says now still even yet nor'.split(' ').forEach(function(w){FTSTOP[w]=1});
function ftKey(w){var o='';Array.from(w).slice(0,2).forEach(function(c){o+=/[a-z0-9]/.test(c)?c:'_'+c.codePointAt(0).toString(16)+'_'});return o}
function ftShard(k){if(!ftCache[k])ftCache[k]=fetch(ROOT+'.ft/'+k+'.json').then(function(r){if(!r.ok)throw 0;return r.json()}).then(function(s){if(!s||s.b!==ftTok||!s.w)throw 0;return s.w}).catch(function(){return null});return ftCache[k]}
function ftRun(){var q=inp.value.trim();if(!data||!ftTok||!q)return;var all=toks(q),ws=all.filter(function(w){return Array.from(w).length>=3&&!FTSTOP[w]});if(!ws.length)return;
 var rest=search(q);if(rest.length>=12)return;
 var last=all[all.length-1],keys={};ws.forEach(function(w){keys[ftKey(w)]=1});
 Promise.all(Object.keys(keys).map(function(k){return ftShard(k).then(function(w){return [k,w]})})).then(function(a){
  if(inp.value.trim()!==q)return;var sh={};a.forEach(function(x){sh[x[0]]=x[1]});if(a.some(function(x){return !x[1]}))return;
  var sets=ws.map(function(w){var m=sh[ftKey(w)],ids={},pre=w===last,n=0;for(var k in m){if(k===w||(pre&&k.indexOf(w)===0)){m[k].forEach(function(id){ids[id]=1;n++})}}return {w:w,ids:ids,n:n}});
  var live=sets.filter(function(s){return s.n||Array.from(s.w).length>4});if(!live.length)return;
  var hit=null;live.forEach(function(s){if(hit===null){hit=Object.keys(s.ids)}else{hit=hit.filter(function(id){return s.ids[id]})}});
  var seenP={};rest.forEach(function(p){seenP[p.u]=1});
  var mw=live.map(function(s){return s.w});var out=hit.map(function(id){var p=data[id];if(!p)return null;var c={};for(var k in p)c[k]=p[k];c.m=mw;return c}).filter(function(p){return p&&!seenP[p.u]});
  out.sort(function(a,b){return ts(b)-ts(a)});ftRes=out.slice(0,12);ftQ=q;render()})}
function stampText(){var t=new Date(built);if(!built||isNaN(t))return '';var age=Date.now()-t.getTime(),h=t.getHours(),m=('0'+t.getMinutes()).slice(-2),
  day=age>43200000?['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'][t.getMonth()]+' '+t.getDate()+', ':'',s='index built '+day+h+':'+m;
 return age>7200000?s+', may miss newer pages':s}
function ago(at){var m=Math.max(0,Math.round((Date.now()-at)/60000));if(m<1)return 'just now';if(m<60)return m+'m ago';var h=Math.round(m/60);if(h<24)return h+'h ago';return Math.round(h/24)+'d ago'}
function head(m){var h=D.createElement('li');h.className='dnone dhead';h.setAttribute('role','presentation');h.textContent=m;list.appendChild(h)}
function act(){var o=list.querySelector('li[data-i].sel');if(o)inp.setAttribute('aria-activedescendant',o.id);else inp.removeAttribute('aria-activedescendant')}
function render(){list.textContent='';inp.removeAttribute('aria-activedescendant');stamp.textContent=stampText();stamp.hidden=!stamp.textContent;
 var q=inp.value.trim(),later=q?[]:(laterGet()||[]).slice(0,8).map(function(x){return {later:1,u:x.u,t:x.t,at:x.at}});
 if(failed&&!later.length){note('Search index not built yet (run page index)');res=[];return}
 if(!data&&!later.length){note('Loading...');res=[];return}
 var rest=failed||!data?[]:(q?search(inp.value):data.slice().sort(function(a,b){return ts(b)-ts(a)}).slice(0,12));
 var ft=(q&&ftQ===q&&data)?ftRes:[],ftAt=later.length+rest.length;
 res=later.concat(rest,ft);
 if(sel>=res.length)sel=0;
 if(q&&!rest.length&&!toks(q).length){note('Type a word');return}
 if(!res.length){note('No pages match');return}
 if(later.length)head('Read later');
 res.forEach(function(p,i){if(later.length&&i===later.length)head(failed?'Search index not built yet (run page index)':!data?'Loading...':'Recent');
  if(ft.length&&i===ftAt)head('In the text');
  var li=D.createElement('li');li.setAttribute('data-i',i);li.id='dpo'+i;li.setAttribute('role','option');li.setAttribute('aria-selected',i===sel?'true':'false');li.className=(i===sel?'sel':'')+(p.later?' dlater':'');
  if(p.later){var d0=D.createElement('span');d0.className='dpdot off';var t0=D.createElement('span');t0.className='dpt';t0.textContent=p.t;
   var m0=D.createElement('span');m0.className='dpm';m0.textContent='saved '+ago(p.at);
   var x=D.createElement('button');x.type='button';x.className='dpx';x.textContent='×';x.setAttribute('aria-label','Remove from Read later');
   x.addEventListener('click',function(e){e.stopPropagation();var a=(laterGet()||[]).filter(function(y){return y.u!==p.u});laterPut(a);starSet();render();inp.focus()});
   li.appendChild(d0);li.appendChild(t0);li.appendChild(m0);li.appendChild(x);
   li.addEventListener('mousemove',function(){if(sel!==i){sel=i;mark()}});li.addEventListener('click',function(e){go(i,e.metaKey||e.ctrlKey)});list.appendChild(li);return}
  var isSeen=prev[String(p.u||'').replace(/^\/+/,'')];
  var dot=D.createElement('span');dot.className='dpdot'+(isSeen?' off':'');if(!isSeen)dot.title='unread';
  var t=D.createElement('span');t.className='dpt';t.textContent=p.t||p.u;
  var m=D.createElement('span');m.className='dpm';m.textContent=[p.k,fmt(p.d)].filter(Boolean).join(' · ');
  li.appendChild(dot);li.appendChild(t);li.appendChild(m);
  if(p.m&&p.m.length){li.classList.add('dpft');var sn=D.createElement('span');sn.className='dps';sn.appendChild(D.createTextNode('matches: '));p.m.forEach(function(w,j){if(j)sn.appendChild(D.createTextNode(', '));var mk=D.createElement('mark');mk.textContent=w;sn.appendChild(mk)});li.appendChild(sn)}
  li.addEventListener('mousemove',function(){if(sel!==i){sel=i;mark()}});
  li.addEventListener('click',function(e){go(i,e.metaKey||e.ctrlKey)});list.appendChild(li)});act()}
function mark(){[].forEach.call(list.querySelectorAll('li[data-i]'),function(li,i){li.classList.toggle('sel',i===sel);li.setAttribute('aria-selected',i===sel?'true':'false')});act()}
function go(i,nw){var p=res[i];if(!p)return;var u=ROOT+String(p.u).replace(/^\/+/,'');if(nw){window.open(u,'_blank')}else{location.href=u}}
function open(){pal.classList.add('open');sel=0;load();render();inp.focus();inp.select()}
function close(){pal.classList.remove('open');var cr=sec&&sec.classList.contains('open')?sbx.querySelector('.cur')||sbx.querySelector('button'):null;(cr||sb).focus()}
sb.addEventListener('click',open);
pal.addEventListener('mousedown',function(e){if(e.target===pal)close()});
inp.addEventListener('input',function(){sel=0;if(data)render();clearTimeout(ftTimer);ftTimer=setTimeout(ftRun,120)});
inp.addEventListener('keydown',function(e){
 if(e.key==='Tab'){e.preventDefault();close();return}
 if(e.key==='ArrowDown'){e.preventDefault();if(res.length){sel=(sel+1)%res.length;mark()}}
 else if(e.key==='ArrowUp'){e.preventDefault();if(res.length){sel=(sel+res.length-1)%res.length;mark()}}
 else if(e.key==='Enter'){e.preventDefault();go(sel,e.metaKey||e.ctrlKey)}});
D.addEventListener('keydown',function(e){
 var lb=D.getElementById('lb');if(lb&&!lb.hidden&&!pal.classList.contains('open'))return;var isOpen=pal.classList.contains('open');
 if(e.key==='Escape'&&isOpen){e.preventDefault();close();return}
 if((e.metaKey||e.ctrlKey)&&!e.altKey&&e.key.toLowerCase()==='k'){e.preventDefault();if(isOpen)close();else open();return}
 if(e.key==='/'&&!isOpen&&!e.metaKey&&!e.ctrlKey&&!e.altKey){var t=e.target,tn=t&&t.tagName;
  if(tn==='INPUT'||tn==='TEXTAREA'||tn==='SELECT'||(t&&t.isContentEditable))return;e.preventDefault();open()}});
// Shared lists: Read later and Recently read are kept once on the Mac (under /docket/.sync/lists.json) and merged into every device's localStorage.
// Merge: union by u, newest stamp wins (at, or del for a deletion), a tie goes to the deletion. A deletion is found by diffing docket:later against docket:syncbase (the list as of the last sync), so every writer (the star, the Today x) stays untouched; it lives 30 days in docket:synctomb. Any failure is silent and the local lists keep working; a 404 (no endpoint on this host) pauses the try for an hour, which is also the off switch.
var SYNC=ROOT==='/docket/'?'/docket/.sync/lists.json':'/.docket-sync/lists.json',TTL=30*864e5,applying=0,flying=0,again=0,qt=0,lastPull=0,lastBody='';
function sj(k){return ls(function(){var v=JSON.parse(localStorage.getItem(k)||'null');return v&&typeof v==='object'&&!Array.isArray(v)?v:{}})||{}}
function sw(k,v){ls(function(){applying=1;try{localStorage.setItem(k,JSON.stringify(v))}finally{applying=0}})}
function lst(k){var raw=ls(function(){return localStorage.getItem(k)||''});if(raw===null)return null;var v=[];try{v=JSON.parse(raw||'[]')}catch(_){v=[]}return Array.isArray(v)?v:[]}
function cl(v){var n=Date.now(),s={},o=[];v.forEach(function(x){if(!x||typeof x!=='object'||typeof x.u!=='string'||!okU(x.u)||s[x.u]||x.del)return;s[x.u]=1;o.push({u:x.u,t:(typeof x.t==='string'&&x.t?x.t:x.u).slice(0,200),at:typeof x.at==='number'&&isFinite(x.at)&&x.at>0&&x.at<=n+864e5?Math.floor(x.at):n})});return o}
function tombs(v){var o={};(Array.isArray(v)?v:[]).forEach(function(x){if(x&&typeof x==='object'&&typeof x.u==='string'&&okU(x.u)&&typeof x.del==='number'&&isFinite(x.del)&&x.del>0)o[x.u]=Math.max(o[x.u]||0,x.del)});return o}
// mrg(live a, tomb map a, live b, tomb map b, max) -> {live,tomb}
function mrg(la,ta,lb,tb,max){var best={},now=Date.now(),tm={},k;
 la.concat(lb).forEach(function(e){var c=best[e.u];if(!c||e.at>c.at)best[e.u]=e});
 [ta,tb].forEach(function(t){for(k in t)tm[k]=Math.max(tm[k]||0,t[k])});
 var live=[],tomb={};for(k in tm){if(tm[k]<now-TTL)delete tm[k]}
 for(k in best){if(tm[k]&&tm[k]>=best[k].at){tomb[k]=tm[k]}else{live.push(best[k])}}
 for(k in tm){if(!best[k])tomb[k]=tm[k]}
 live.sort(function(a,b){return b.at-a.at});return {live:live.slice(0,max),tomb:tomb}}
// A browser driven by test automation (navigator.webdriver) never syncs, so e2e runs cannot write into the user's shared lists (2026-12-08: x1..x7 test pages landed in his Recently read); the sync test opts in with localStorage docket:synctest=1.
function off(){if(navigator.webdriver&&ls(function(){return localStorage.getItem('docket:synctest')})!=='1')return true;var t=ls(function(){return +localStorage.getItem('docket:syncoff')||0});return t===null||(Date.now()-t<36e5)}
function offSet(){ls(function(){localStorage.setItem('docket:syncoff',String(Date.now()))})}
// lstv(k): {ok,v}. ok=0 when the key is absent, empty, corrupt or not an array (v is then []); null = no storage.
function lstv(k){var raw=ls(function(){return localStorage.getItem(k)||''});if(raw===null)return null;if(!raw)return {ok:0,v:[]};var v;try{v=JSON.parse(raw)}catch(_){return {ok:0,v:[]}}return Array.isArray(v)?{ok:1,v:v}:{ok:0,v:[]}}
// state(): the local lists plus the deletions found since the last sync, or null with no storage. A list that is absent or corrupt (lok/rok 0) yields no deletions and is not pushed: a damaged key must never read as "the user removed everything".
// A deletion is stamped max(now, the entry's synced at + 1) and a star after a deletion max(now, del + 1), so a device whose clock runs behind still wins against what it saw.
function state(){var L=lstv('docket:later'),R=lstv('docket:recent');if(!L||!R)return null;var later=cl(L.v),recent=cl(R.v),bl=sj('docket:syncbase').later,st=sj('docket:synctomb'),tm={},have={},u,n=Date.now();
 bl=bl&&typeof bl==='object'?bl:{};for(u in st){if(okU(u)&&typeof st[u]==='number'&&st[u]>0)tm[u]=st[u]}
 if(L.ok){later.forEach(function(x){have[x.u]=1});for(u in bl){if(!have[u]&&okU(u)&&!tm[u])tm[u]=Math.max(n,(+bl[u]||0)+1)}}
 later.forEach(function(x){var d=tm[x.u];if(!d)return;if(d<x.at)delete tm[x.u];else if(!bl[x.u]){x.at=d+1;delete tm[x.u]}});
 return {later:later,recent:recent,tomb:tm,lok:L.ok,rok:R.ok}}
// apply(remote): merge into this device, write back, and redraw the star and the Today lists.
// drop (a pull): an entry this device holds unchanged since the last sync (at equals its synced at), which the shared copy no longer lists or marks deleted, was deleted elsewhere and its deletion has expired (a device away over 30 days); it is dropped here, not pushed back.
function apply(r,st,drop){if(!r||!Array.isArray(r.later)||!Array.isArray(r.recent))return;st=st||state();if(!st)return;
 var sl=st.later,rl=cl(r.later),rt=tombs(r.later);
 if(drop&&st.lok){var b0=sj('docket:syncbase').later||{},inR={};rl.forEach(function(x){inR[x.u]=1});sl=sl.filter(function(x){return !(b0[x.u]===x.at&&!inR[x.u]&&!rt[x.u])})}
 var m=mrg(sl,st.tomb,rl,rt,50),rc=mrg(st.recent,{},cl(r.recent),tombs(r.recent),30),before=JSON.stringify([lst('docket:later'),lst('docket:recent')]),bl={};
 m.live.forEach(function(x){bl[x.u]=x.at});
 sw('docket:later',m.live);sw('docket:recent',rc.live);sw('docket:syncbase',{later:bl});sw('docket:synctomb',m.tomb);
 if(JSON.stringify([m.live,rc.live])!==before){starSet();dispatchEvent(new Event('storage'))}}
function body(st){var o={},l,u;if(st.lok){l=st.later.slice();for(u in st.tomb)l.push({u:u,del:st.tomb[u]});o.later=l}if(st.rok)o.recent=st.recent;return JSON.stringify(o)}
// sig: one line per entry; recent deletions are left out (this device keeps none, so they could never match); only the lists present in o are compared.
function sig(o,keys){var a=[];(keys||['later','recent']).forEach(function(k){(o[k]||[]).forEach(function(x){if(k==='recent'&&x.del)return;a.push(k+'|'+x.u+'|'+(x.del||x.at))})});return a.sort().join('\n')}
// differs(st, r): this device holds something the shared copy r lacks (or lists something else).
function differs(st,r){var b=JSON.parse(body(st));return sig(b,Object.keys(b))!==sig(r,Object.keys(b))}
function call(method,b,keep){return fetch(SYNC,{method:method,credentials:'same-origin',cache:'no-store',headers:b?{'Content-Type':'application/json'}:{},body:b||undefined,keepalive:!!keep&&!!b&&b.length<60000})
 .then(function(r){if(r.status===404||r.status===405){offSet();throw 0}if(!r.ok)throw 0;return r.json()})}
function push(keep){if(off())return;if(flying){again=1;return}var st=state();if(!st)return;var b=body(st);if(b===lastBody)return;flying=1;
 call('PUT',b,keep).then(function(r){lastBody=b;apply(r,state());var s2=state();if(s2&&differs(s2,r))again=1}).then(function(){syncMark(1)},function(e){syncMark(0,e)}).then(function(){flying=0;if(again){again=0;queue()}})}
// A failed sync is shown, never silent (auditor 2026-12-08): after 5 min without a good sync the bar says "Lists not synced since HH:MM". A host with no endpoint (404, sync paused) shows nothing.
function syncMark(ok,e){var now=Date.now();if(ok){ls(function(){localStorage.setItem('docket:syncok',String(now))});var d=bar.querySelector('.dsync');if(d)d.remove();return}if(off())return;var t=ls(function(){return +localStorage.getItem('docket:syncok')||0})||0;if(!t||now-t<3e5)return;var s=bar.querySelector('.dsync');if(!s){s=D.createElement('span');s.className='dsync';s.setAttribute('role','status');bar.appendChild(s)}var h=new Date(t);s.textContent='Lists not synced since '+('0'+h.getHours()).slice(-2)+':'+('0'+h.getMinutes()).slice(-2)}
function queue(){clearTimeout(qt);qt=setTimeout(function(){qt=0;push(false)},2000)}
// pull: read the shared lists, merge them in; if this device holds something the shared copy lacks, push it.
function pull(){if(off()||flying)return;lastPull=Date.now();call('GET').then(function(r){var st=state();if(!st)return;apply(r,st,1);var s2=state();if(s2&&differs(s2,r))queue()}).then(function(){syncMark(1)},function(e){syncMark(0,e)})}
// Any writer of the two lists (the star, the Today x, a recorded visit) schedules a push, 2 s after the last change.
ls(function(){var o=Storage.prototype.setItem;Storage.prototype.setItem=function(k){var r=o.apply(this,arguments);if(!applying&&(k==='docket:later'||k==='docket:recent'))queue();return r}});
addEventListener('pagehide',function(){if(qt){clearTimeout(qt);qt=0;push(true)}});
D.addEventListener('visibilitychange',function(){if(!D.hidden&&Date.now()-lastPull>3e4)pull()});
pull();
})();`
