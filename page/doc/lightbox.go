package doc

import (
	"bytes"
)

// The photo and video lightbox: one small inline script and its CSS, on every page `page render` and `page md` write,
// and (through InjectLightbox) on every hand-built page in the Docket served dir. The script finds media at run time,
// so the markup of an image or video never changes. Plain CSS + vanilla JS; nothing loads from outside.
//
// Images: click or Enter opens the image full size. Videos with controls get an "Expand" button (it appears on hover,
// focus or tap, and sits right after the video in tab order) so native controls keep every click; a video without
// controls opens on click or Enter. The dialog plays the video with controls.
// Esc, a click outside the media or the close button shut it; arrows step between media; images zoom by wheel,
// pinch or double-click.
// Skipped: media whose longer side renders under 48px (icons), and media inside a link that goes to a page
// (a link to an image or video file opens in the lightbox instead).

// lightboxScriptTag is the whole <script> element the generator emits: the lightbox plus the page extras
// (copy buttons, expand-all). It carries a fixed id so a test can count it. The generator's own
// stylesheet already holds the lightbox CSS.
func lightboxScriptTag() string {
	tag := `<script id="lb-script">` + lightboxJS + "\n" + pageExtrasJS + `</script>`
	if Next() {
		tag += "<script>" + airJS + "</script>" + DocketBarTag()
	}
	return tag
}

// LightboxTag is a self-contained snippet (style and script, lightbox only) for pages the generator did not write.
func LightboxTag() string {
	return `<style id="lb-style">` + lightboxCSS + `</style><script id="lb-script">` + lightboxJS + `</script>`
}

// HasLightbox reports whether the page already carries the lightbox.
func HasLightbox(html []byte) bool { return bytes.Contains(html, []byte(`id="lb-script"`)) }

// InjectLightbox adds the lightbox to a hand-built HTML page, before its last </body> (or </html>, or at the end of a
// page that has a <body> but no close). It returns the page unchanged when it already has the lightbox, and when it
// is a fragment (no <body>, no <html>), which a browser would not treat as a page.
func InjectLightbox(html []byte) []byte {
	if HasLightbox(html) {
		return html
	}
	low := bytes.ToLower(html)
	at := bytes.LastIndex(low, []byte("</body>"))
	if at < 0 {
		at = bytes.LastIndex(low, []byte("</html>"))
	}
	if at < 0 {
		if !bytes.Contains(low, []byte("<body")) {
			return html
		}
		at = len(html)
	}
	tag := LightboxTag() + "\n"
	out := make([]byte, 0, len(html)+len(tag))
	out = append(out, html[:at]...)
	out = append(out, tag...)
	out = append(out, html[at:]...)
	return out
}

const xallCSS = `
.xall{position:sticky;top:12px;display:block;width:auto;max-width:max-content;margin-left:auto !important;justify-self:end;align-self:flex-end;z-index:5;font:500 13px/1 inherit;font-family:inherit;padding:8px 14px;border-radius:var(--r-card);border:1px solid var(--line);background:var(--panel);color:var(--fg);cursor:pointer;margin:0 0 12px}.xall:hover{border-color:var(--accent)}@media print{.xall{display:none}}
`

// lightboxCSS uses var(--x,fallback) so it also works on a hand-built page that defines none of the page tokens.
const lightboxCSS = `
img.lb-able,video.lb-able:not([controls]){cursor:zoom-in}
a:has(>img.lb-able),a:has(>video.lb-able){cursor:zoom-in}
#lb{position:fixed;inset:0;z-index:2147483000;display:flex;flex-direction:column;background:rgba(8,8,12,.88);color:var(--fg,#f2f2f5);overscroll-behavior:contain;font:16px/1.4 system-ui,-apple-system,sans-serif;text-align:left}
#lb[hidden],#lb [hidden]{display:none!important}
#lb .lb-stage{flex:1;min-height:0;position:relative;overflow:hidden;display:flex;align-items:center;justify-content:center;touch-action:none;padding:12px}
#lb.vid .lb-stage{touch-action:auto}
#lb .lb-img{max-width:100%;max-height:100%;width:auto;height:auto;display:block;transform-origin:center center;user-select:none;-webkit-user-drag:none;background:var(--panel,#1c1c24);border-radius:var(--r-card);cursor:grab;will-change:transform}
#lb .lb-vid{max-width:100%;max-height:100%;width:auto;height:auto;display:block;background:#000;border-radius:var(--r-card)}
#lb.zoomed .lb-img{cursor:move}
#lb .lb-bar{display:flex;align-items:center;flex-wrap:wrap;gap:8px 12px;padding:10px 14px calc(10px + env(safe-area-inset-bottom));background:var(--panel,#1c1c24);border-top:1px solid var(--line,#3a3a46);font-size:.9rem}
#lb .lb-cap{flex:1 1 220px;min-width:0;color:var(--fg,#f2f2f5);overflow-wrap:anywhere}
#lb .lb-count{color:var(--muted,#a0a0ad);font-variant-numeric:tabular-nums;white-space:nowrap}
#lb .lb-btn,#lb .lb-orig{min-width:44px;min-height:44px;display:inline-flex;align-items:center;justify-content:center;padding:0 12px;border:1px solid var(--line,#3a3a46);border-radius:var(--r-card);background:var(--bg,#101014);color:var(--fg,#f2f2f5);font:inherit;font-size:1rem;text-decoration:none;cursor:pointer}
#lb .lb-btn:hover,#lb .lb-orig:hover{border-color:var(--accent,#7aa2ff);color:var(--accent-ink,#a9c1ff)}
#lb .lb-btn:focus-visible,#lb .lb-orig:focus-visible{outline:2px solid var(--accent,#7aa2ff);outline-offset:2px}
#lb .lb-close{position:absolute;top:10px;right:10px;z-index:2;font-size:1.6rem;line-height:1;background:var(--panel,#1c1c24)}
#lb .lb-nav{position:absolute;top:50%;transform:translateY(-50%);z-index:2;background:var(--panel,#1c1c24);opacity:.92}
#lb .lb-prev{left:10px}#lb .lb-next{right:10px}
#lb.vid .lb-nav{top:44px;transform:none}
#lb.vid .lb-fit{display:none!important}
#lb.single .lb-nav,#lb.single .lb-count{display:none}
.lb-expand{position:fixed;z-index:2147482000;min-width:44px;min-height:44px;padding:0 12px;border:1px solid rgba(255,255,255,.35);border-radius:var(--r-card);background:rgba(8,8,12,.78);color:#fff;font:600 14px/1 system-ui,-apple-system,sans-serif;cursor:pointer}
.lb-expand:hover,.lb-expand:focus-visible{border-color:#fff;outline:2px solid #7aa2ff;outline-offset:2px}
.lb-expand[hidden]{display:none}
@media (prefers-reduced-motion:no-preference){#lb:not([hidden]){animation:lbfade .15s ease-out}@keyframes lbfade{from{opacity:0}to{opacity:1}}}
@media (max-width:600px){#lb .lb-stage{padding:6px}#lb .lb-bar{gap:6px 8px}#lb .lb-nav{top:auto;bottom:12px;transform:none}#lb.vid .lb-nav{top:auto;bottom:12px}}
@media print{#lb,.lb-expand{display:none!important}img.lb-able,a:has(>img.lb-able),a:has(>video.lb-able){cursor:auto}}
`

// lightboxStyle is what the generator's stylesheet carries (lightbox and expand-all button).
func lightboxStyle() string { return xallCSS + lightboxCSS }

const lightboxJS = `(function(){
if(window.__lbOn)return;window.__lbOn=1;
var MIN=48,lb=null,img,vid,cap,cnt,orig,stage,list=[],idx=0,opener=null,s=1,tx=0,ty=0,ptrs={},pd=0,ps=1,moved=false,drag=null,fitW=0,natW=0,xb=null,xv=null,xt=0;
function abs(u){var a=document.createElement('a');a.href=u;a.hash='';return a.href}
function inLb(el){return !!(lb&&lb.contains(el))}
function size(el){var r=el.getBoundingClientRect();return Math.max(r.width,r.height)}
function kindOf(u){
 if(/^data:image\//i.test(u))return'img';if(/^data:video\//i.test(u))return'video';
 var p=u.split('#')[0].split('?')[0].toLowerCase();
 if(/\.(png|jpe?g|gif|webp|avif|svg|bmp)$/.test(p))return'img';
 if(/\.(mp4|webm|mov|m4v|ogv)$/.test(p))return'video';
 return'';
}
function own(el){
 if(el.tagName==='VIDEO'){var so=el.querySelector('source[src]');return el.currentSrc||el.getAttribute('src')&&el.src||so&&so.src||''}
 return el.currentSrc||el.src;
}
function info(el){
 if(inLb(el))return null;
 var v=el.tagName==='VIDEO';
 if(!v&&!el.complete&&!el.naturalWidth)return null;
 if(size(el)<MIN)return null;
 var o=own(el),k=v?'video':'img',src=o,a=el.closest('a[href]');
 if(a){var h=abs(a.getAttribute('href'));if(!o||h!==abs(o)){var hk=kindOf(h);if(!hk)return null;src=h;k=hk}}
 if(!src)return null;
 return {el:el,src:src,kind:k,poster:v?(el.getAttribute('poster')||''):(k==='video'?(el.currentSrc||el.src):'')};
}
function mark(el){
 var v=el.tagName==='VIDEO',ctl=v&&el.hasAttribute('controls'),ok=!!info(el),linked=!!el.closest('a[href]');
 el.classList.toggle('lb-able',ok);
 if(ok&&!linked&&!ctl){
  if(!el.hasAttribute('tabindex')){
   el.tabIndex=0;el.setAttribute('role','button');el.setAttribute('data-lb-tab','1');
   if(v&&!el.hasAttribute('aria-label')){el.setAttribute('aria-label',(el.title||'Video')+', open large');el.setAttribute('data-lb-aria','1')}
  }
 }else if(el.getAttribute('data-lb-tab')){
  el.removeAttribute('tabindex');el.removeAttribute('role');el.removeAttribute('data-lb-tab');
  if(el.getAttribute('data-lb-aria')){el.removeAttribute('aria-label');el.removeAttribute('data-lb-aria')}
 }
}
function wire(el){
 if(el.__lbw)return;el.__lbw=1;
 if(el.tagName==='VIDEO'){
  el.addEventListener('loadedmetadata',function(){mark(el)});
  if(el.hasAttribute('controls')){
   ['pointerenter','focusin','play'].forEach(function(n){el.addEventListener(n,function(){showX(el)})});
   el.addEventListener('pointerleave',hideXSoon);
  }
 }else if(!el.complete)el.addEventListener('load',function(){mark(el)},{once:true});
}
function markAll(){[].forEach.call(document.querySelectorAll('img,video'),function(el){wire(el);mark(el)})}
function mkX(){
 xb=document.createElement('button');xb.type='button';xb.className='lb-expand';xb.hidden=true;xb.textContent='Expand';xb.setAttribute('aria-label','Expand video');
 xb.addEventListener('click',function(){if(xv)open(xv)});
 xb.addEventListener('pointerenter',function(){clearTimeout(xt)});
 xb.addEventListener('pointerleave',hideXSoon);
 xb.addEventListener('focus',function(){clearTimeout(xt)});
 xb.addEventListener('blur',hideXSoon);
}
function placeX(){
 if(!xb||xb.hidden||!xv)return;
 var r=xv.getBoundingClientRect();
 if(r.bottom<0||r.top>innerHeight){xb.hidden=true;return}
 xb.style.top=Math.max(r.top,0)+8+'px';
 xb.style.left=Math.max(0,Math.min(r.right,innerWidth)-xb.offsetWidth-8)+'px';
}
function showX(v){
 if(inLb(v)||!v.classList.contains('lb-able'))return;
 if(!xb)mkX();
 clearTimeout(xt);xv=v;
 if(xb.previousSibling!==v)v.insertAdjacentElement('afterend',xb);
 xb.hidden=false;placeX();
}
function hideXSoon(){clearTimeout(xt);xt=setTimeout(function(){if(xb&&!xb.contains(document.activeElement))xb.hidden=true},2500)}
function caption(el){
 var f=el.closest('figure'),fc=f&&f.querySelector('figcaption');
 var t=fc&&fc.textContent.trim();
 return t||el.getAttribute('alt')||el.getAttribute('aria-label')&&!el.getAttribute('data-lb-aria')&&el.getAttribute('aria-label')||el.title||'';
}
function build(){
 lb=document.createElement('div');lb.id='lb';lb.hidden=true;lb.setAttribute('role','dialog');lb.setAttribute('aria-modal','true');lb.setAttribute('aria-labelledby','lb-cap');
 lb.innerHTML='<div class="lb-stage"><button type="button" class="lb-btn lb-close" aria-label="Close">&times;</button><button type="button" class="lb-btn lb-nav lb-prev" aria-label="Previous">&#8592;</button><img class="lb-img" alt="" draggable="false"><video class="lb-vid" controls playsinline hidden></video><button type="button" class="lb-btn lb-nav lb-next" aria-label="Next">&#8594;</button></div><div class="lb-bar"><span class="lb-cap" id="lb-cap"></span><span class="lb-count" aria-live="polite"></span><button type="button" class="lb-btn lb-fit" aria-label="Toggle fit and 100 percent">1:1</button><a class="lb-orig" target="_blank" rel="noopener">Open original</a></div>';
 document.body.appendChild(lb);
 img=lb.querySelector('.lb-img');vid=lb.querySelector('.lb-vid');cap=lb.querySelector('.lb-cap');cnt=lb.querySelector('.lb-count');orig=lb.querySelector('.lb-orig');stage=lb.querySelector('.lb-stage');
 lb.querySelector('.lb-close').addEventListener('click',close);
 lb.querySelector('.lb-prev').addEventListener('click',function(){step(-1)});
 lb.querySelector('.lb-next').addEventListener('click',function(){step(1)});
 lb.querySelector('.lb-fit').addEventListener('click',toggle);
 stage.addEventListener('wheel',function(e){if(lb.classList.contains('vid'))return;e.preventDefault();zoomAt(e.clientX,e.clientY,s*Math.exp(-e.deltaY*(e.ctrlKey?0.01:0.0015)))},{passive:false});
 stage.addEventListener('pointerdown',pdown);
 stage.addEventListener('pointermove',pmove);
 stage.addEventListener('pointerup',pup);
 stage.addEventListener('pointercancel',pup);
 stage.addEventListener('dblclick',function(e){if(document.elementFromPoint(e.clientX,e.clientY)===img){e.preventDefault();toggle(e.clientX,e.clientY)}});
}
function apply(){
 var bw=img.offsetWidth*s,bh=img.offsetHeight*s,sw=stage.clientWidth,sh=stage.clientHeight;
 var mx=Math.max(0,(bw-sw)/2+40),my=Math.max(0,(bh-sh)/2+40);
 tx=Math.max(-mx,Math.min(mx,tx));ty=Math.max(-my,Math.min(my,ty));
 if(s<=1.001){tx=0;ty=0}
 img.style.transform='translate('+tx+'px,'+ty+'px) scale('+s+')';
 lb.classList.toggle('zoomed',s>1.001);
}
function zoomAt(cx,cy,ns){
 var max=Math.max(8,natW&&fitW?natW/fitW*4:8);
 ns=Math.max(1,Math.min(max,ns));
 var r=stage.getBoundingClientRect(),ox=cx-(r.left+r.width/2),oy=cy-(r.top+r.height/2);
 tx=ox-(ox-tx)*(ns/s);ty=oy-(oy-ty)*(ns/s);s=ns;apply();
}
function toggle(cx,cy){
 if(lb.classList.contains('vid'))return;
 if(typeof cx!=='number'){var r=stage.getBoundingClientRect();cx=r.left+r.width/2;cy=r.top+r.height/2}
 if(s>1.001){s=1;tx=0;ty=0;apply();return}
 fitW=img.offsetWidth;natW=img.naturalWidth;
 var target=natW&&fitW&&natW>fitW*1.05?natW/fitW:2;
 zoomAt(cx,cy,target);
}
function pdown(e){
 if(e.target.closest('.lb-btn')||e.target===vid)return;
 ptrs[e.pointerId]={x:e.clientX,y:e.clientY,onImg:e.target===img};moved=false;
 try{stage.setPointerCapture(e.pointerId)}catch(_){}
 var ids=Object.keys(ptrs);
 if(ids.length===2){var a=ptrs[ids[0]],b=ptrs[ids[1]];pd=Math.hypot(a.x-b.x,a.y-b.y);ps=s;drag=null}
 else drag={x:e.clientX,y:e.clientY,tx:tx,ty:ty};
}
function pmove(e){
 var p=ptrs[e.pointerId];if(!p)return;
 p.x=e.clientX;p.y=e.clientY;
 var ids=Object.keys(ptrs);
 if(ids.length===2&&pd){var a=ptrs[ids[0]],b=ptrs[ids[1]];moved=true;zoomAt((a.x+b.x)/2,(a.y+b.y)/2,ps*Math.hypot(a.x-b.x,a.y-b.y)/pd);return}
 if(drag&&s>1.001){var dx=e.clientX-drag.x,dy=e.clientY-drag.y;if(Math.abs(dx)+Math.abs(dy)>3)moved=true;tx=drag.tx+dx;ty=drag.ty+dy;apply()}
 else if(drag&&Math.abs(e.clientX-drag.x)+Math.abs(e.clientY-drag.y)>6)moved=true;
}
function pup(e){
 var wasOne=Object.keys(ptrs).length===1,onImg=ptrs[e.pointerId]&&ptrs[e.pointerId].onImg;
 delete ptrs[e.pointerId];pd=0;
 var left=Object.keys(ptrs);
 if(left.length===1){var q=ptrs[left[0]];drag={x:q.x,y:q.y,tx:tx,ty:ty}}else drag=null;
 if(e.type==='pointerup'&&wasOne&&!moved&&!e.target.closest('.lb-btn')&&!onImg)close();
}
function stopVid(){try{vid.pause()}catch(_){}vid.removeAttribute('src');vid.removeAttribute('poster');try{vid.load()}catch(_){}}
function show(){
 var d=list[idx],el=d.el,isV=d.kind==='video';
 s=1;tx=0;ty=0;img.style.transform='';lb.classList.remove('zoomed');
 lb.classList.toggle('vid',isV);
 var label=caption(el);
 if(isV){
  img.hidden=true;img.removeAttribute('src');
  vid.hidden=false;vid.poster=d.poster;
  var t0=el.tagName==='VIDEO'&&el.src===d.src||el.tagName==='VIDEO'&&el.currentSrc===d.src?el.currentTime:0;
  if(el.tagName==='VIDEO')try{el.pause()}catch(_){}
  vid.onloadedmetadata=function(){if(t0>0)try{vid.currentTime=t0}catch(_){}};
  vid.src=d.src;vid.setAttribute('aria-label',label||'Video');
  var p=vid.play();if(p&&p.catch)p.catch(function(){});
 }else{
  stopVid();vid.hidden=true;
  img.hidden=false;img.src=d.src;img.alt=el.getAttribute('alt')||'';
  fitW=0;natW=0;
  img.onload=function(){fitW=img.offsetWidth;natW=img.naturalWidth};
 }
 cap.textContent=label;
 cnt.textContent=(idx+1)+' / '+list.length;
 orig.href=d.src;
 lb.classList.toggle('single',list.length<2);
}
function step(d){if(list.length<2)return;idx=(idx+d+list.length)%list.length;show()}
function open(el){
 if(!lb)build();
 list=[];idx=-1;
 [].forEach.call(document.querySelectorAll('img,video'),function(x){var d=info(x);if(d){if(x===el)idx=list.length;list.push(d)}});
 if(idx<0){var d=info(el);if(!d)return;list.push(d);idx=list.length-1}
 opener=document.activeElement&&document.activeElement!==document.body?document.activeElement:el;
 if(xb)xb.hidden=true;
 lb.hidden=false;
 document.documentElement.style.overflow='hidden';
 show();
 lb.querySelector('.lb-close').focus();
}
function close(){
 if(!lb||lb.hidden)return;
 lb.hidden=true;img.removeAttribute('src');stopVid();ptrs={};drag=null;
 document.documentElement.style.overflow='';
 var o=opener;opener=null;
 var cur=list[idx]&&list[idx].el;
 if(o&&document.contains(o)&&o.focus){o.focus()}else if(cur&&cur.focus){cur.focus()}
}
function trap(e){
 var f=[].filter.call(lb.querySelectorAll('button,a[href],video[controls]'),function(el){return el.offsetParent!==null||el.getClientRects().length});
 if(!f.length)return;
 var first=f[0],last=f[f.length-1];
 if(!lb.contains(document.activeElement)){e.preventDefault();first.focus()}
 else if(e.shiftKey&&document.activeElement===first){e.preventDefault();last.focus()}
 else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first.focus()}
}
document.addEventListener('keydown',function(e){
 if(lb&&!lb.hidden){
  if(e.key==='Escape'){if(document.fullscreenElement||document.webkitFullscreenElement)return;e.preventDefault();e.stopPropagation();close();return}
  if((e.key==='ArrowLeft'||e.key==='ArrowRight')&&e.target!==vid){e.preventDefault();step(e.key==='ArrowLeft'?-1:1);return}
  if(e.key==='Tab'){trap(e);return}
  return;
 }
 var t=e.target;
 if((e.key==='Enter'||e.key===' ')&&t&&(t.tagName==='IMG'||t.tagName==='VIDEO')&&t.classList.contains('lb-able')&&!t.hasAttribute('controls')&&!t.closest('a[href]')){e.preventDefault();open(t)}
},true);
document.addEventListener('click',function(e){
 if(e.defaultPrevented||e.button||e.metaKey||e.ctrlKey||e.shiftKey||e.altKey)return;
 var t=e.target,el=t.tagName==='IMG'||t.tagName==='VIDEO'?t:null;
 if(!el){var a=t.closest&&t.closest('a[href]');el=a&&a.querySelector(':scope>img.lb-able,:scope>video.lb-able')}
 if(!el||!el.classList.contains('lb-able')||inLb(el))return;
 if(el.tagName==='VIDEO'&&el.hasAttribute('controls')&&!el.closest('a[href]'))return;
 e.preventDefault();open(el);
});
document.addEventListener('focusin',function(e){if(lb&&!lb.hidden&&!lb.contains(e.target)){var c=lb.querySelector('.lb-close');if(c)c.focus()}});
window.addEventListener('beforeprint',close);
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',markAll);else markAll();
window.addEventListener('load',markAll);
window.addEventListener('resize',function(){markAll();placeX()});
window.addEventListener('scroll',placeX,{passive:true,capture:true});
var mt=0;
function watch(){if(!window.MutationObserver||!document.body)return;new MutationObserver(function(ms){
 if(!ms.some(function(m){return [].some.call(m.addedNodes,function(n){return n.nodeType===1&&n!==xb&&n!==lb})}))return;
 clearTimeout(mt);mt=setTimeout(markAll,150)}).observe(document.body,{childList:true,subtree:true})}
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',watch);else watch();
})();`
