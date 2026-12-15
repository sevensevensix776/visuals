package doc

// airCSS is the "Air" spacing pass under review.
// One 4px scale (--sp1..--sp8); every gap picks from it. It is appended after the house stylesheet only when Next() is
// true, so it overrides by order and the default output does not change. Audit and before/after: the docket-upgrade review page.
const airCSS = `
:root{--sp1:4px;--sp2:8px;--sp3:12px;--sp4:16px;--sp5:24px;--sp6:32px;--sp7:48px;--sp8:64px}
body{padding:var(--sp6) var(--sp5) var(--sp8);line-height:1.55}
.wrap{gap:var(--sp6)}
header{gap:var(--sp4)!important}
.top{flex-wrap:nowrap}.top .eyebrow{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.mark{flex-shrink:0}
.lede{max-width:68ch;line-height:1.55}
h2{font-size:1.5rem;line-height:1.2}
h2 small{font-size:.85rem;line-height:1.4}
section{gap:10px}
.tiles{gap:var(--sp3)}
.tile{padding:var(--sp4) var(--sp4) var(--sp3);border-radius:var(--r-card)}
.tile b{font-size:1.9rem;margin-bottom:var(--sp1)}
.tile span{font-size:.85rem;line-height:1.35;display:block}

details{border-radius:var(--r-card)}
summary:has(>.t){padding:var(--sp3) var(--sp4);gap:var(--sp3);min-height:56px}
summary:has(>.t) .t{line-height:1.35}
summary .t em{display:block;margin-top:2px;font-size:.88rem}
summary .n{font-variant-numeric:tabular-nums}
.body{padding:var(--sp1) var(--sp4) var(--sp5) calc(2.2rem + 28px);gap:var(--sp4) var(--sp6)}
.body h4{margin-bottom:var(--sp2)}
.body li,.card li{margin-bottom:var(--sp2)}
.reply{gap:var(--sp3)}
.grid2{gap:var(--sp4)}.card{padding:var(--sp4) var(--sp5)}.card h3{margin-bottom:var(--sp2)}
.shot{padding:var(--sp4) var(--sp5)}.ba{grid-template-columns:repeat(auto-fit,minmax(min(420px,100%),1fr));gap:var(--sp4)}
.shot img{max-width:100%;height:auto}
table{font-size:.94rem;font-variant-numeric:tabular-nums}
td,th{padding:var(--sp2) var(--sp3)}
th{padding-top:var(--sp2);padding-bottom:var(--sp2);border-bottom-color:var(--muted)}
tbody tr:hover>td{background:var(--soft)}
td.num,th.num{text-align:right;white-space:nowrap}
thead:not(:has(th:not(:empty))){display:none}
.md{gap:var(--sp4);line-height:1.6}
.md>p,.md>ul,.md>ol,.md>blockquote{max-width:72ch}
.md h1{margin-bottom:var(--sp1)}
.md h2{margin-top:var(--sp6);margin-bottom:0}
.md h3{margin-top:var(--sp4)}
.md li{margin-bottom:var(--sp2)}.md li>ul{margin-top:var(--sp2)}
.md-fm{gap:var(--sp1) var(--sp5)}
.md pre{padding:var(--sp4)}
.xall{margin:-12px 0 0 auto !important;padding:6px 12px}
@media (min-width:1100px){.xall{margin-top:-62px !important}}
.chips{gap:var(--sp2)}.chip{padding:6px 14px}
.facets .grp{margin-bottom:var(--sp1)}
@media (max-width:640px){
 body{padding:var(--sp5) var(--sp4) var(--sp7)}
 .wrap{gap:var(--sp5)}
 h1{font-size:2rem}
 .lede{font-size:1.02rem}
 .xall{margin:-12px 0 0 auto !important}
 .ffold>summary{display:flex;justify-content:space-between;padding:10px 14px;border:1px solid var(--line);border-radius:var(--r-card);font-weight:600;color:var(--fg);min-height:0}
 .ffold[open]>summary{margin-bottom:12px}
 .ffold{background:none;border:0}
 .tiles{grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--sp2)}
 .tile{padding:var(--sp3) var(--sp3) var(--sp2)}.tile b{font-size:1.45rem}
 summary:has(>.t){grid-template-columns:1.4rem minmax(0,1fr) 1rem;padding:var(--sp3);gap:var(--sp2)}
 summary>span:empty{display:none}
 .body{padding:0 var(--sp3) var(--sp4) var(--sp3)}
 /* filter groups: one swipeable line each instead of wrapping into two screens */
 .facets .grp{display:grid;grid-template-columns:4.2rem minmax(0,1fr);align-items:center}
 .facets .chips{flex-wrap:nowrap;overflow-x:auto;scrollbar-width:none;margin:0;padding-bottom:2px}
 .facets .chip{white-space:nowrap;padding:5px 12px}
 td,th{padding:var(--sp2)}
}
.kcur{outline:2px solid var(--accent);outline-offset:2px}
.dbar{margin:calc(-1 * var(--sp6)) calc(-1 * var(--sp5)) var(--sp4)}
@media (max-width:640px){.dbar{margin:calc(-1 * var(--sp5)) calc(-1 * var(--sp4)) var(--sp3)}}
@media print{body{padding:0}.wrap{gap:12px}summary{min-height:0}summary .t em{display:inline}}
`

// airJS goes with airCSS: it marks numeric table columns (td.num, right-aligned) and, on a phone, folds the inbox
// filter block (#facets) behind one "Filters" line. Prototype only; a shipped version does both at build time.
const airJS = `if(!window.__air){window.__air=1;
/* Air: mark numeric table columns so they right-align (the renderer will do this at build time when shipped). */
(function(){document.querySelectorAll('table').forEach(function(t){var rows=[].slice.call(t.tBodies[0]?t.tBodies[0].rows:[]);if(!rows.length)return;var n=rows[0].cells.length;for(var c=0;c<n;c++){var vals=rows.map(function(r){return r.cells[c]?r.cells[c].textContent.trim():''}).filter(Boolean);if(vals.length&&vals.every(function(v){return /^[-+$€£]?[\d,.]+\s?(%|[kKMB]|h|ms|s|GB|MB|W)?$/.test(v)})){rows.forEach(function(r){r.cells[c]&&r.cells[c].classList.add('num')});var th=t.tHead&&t.tHead.rows[0]&&t.tHead.rows[0].cells[c];th&&th.classList.add('num')}}})})();
/* Air: on a phone, the inbox filter block folds behind one "Filters" line. */
(function(){var f=document.getElementById('facets');if(!f||innerWidth>640)return;var d=document.createElement('details');d.className='ffold';var s=document.createElement('summary');var shown=f.querySelector('.shown');function lbl(){var on=f.querySelectorAll('.chip[aria-pressed="true"]:not([data-tag="all"])').length;s.textContent='';var a=document.createElement('span');a.textContent='Filters'+(on?' · '+on+' on':'');var c=document.createElement('span');c.style.cssText='font-weight:400;color:var(--muted)';c.textContent=shown?shown.textContent:'';s.appendChild(a);s.appendChild(c)}f.parentNode.insertBefore(d,f);d.appendChild(s);d.appendChild(f);lbl();f.addEventListener('click',function(){setTimeout(lbl,0)})})();
/* Air: keyboard triage over the rows of a page. j/k move, Enter or o opens and closes, Escape leaves. Skips when typing. */
(function(){var cur=-1;function rows(){return [].slice.call(document.querySelectorAll('details')).filter(function(d){return d.querySelector(':scope>summary>.t')&&d.offsetParent!==null})}
function go(i){var r=rows();if(!r.length)return;cur=Math.max(0,Math.min(r.length-1,i));r.forEach(function(d){d.classList.remove('kcur')});var d=r[cur];d.classList.add('kcur');d.scrollIntoView({block:'nearest'});d.querySelector('summary').focus({preventScroll:true})}
document.addEventListener('keydown',function(e){var t=e.target;if(e.metaKey||e.ctrlKey||e.altKey||(t&&(t.isContentEditable||/^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName))))return;var r=rows();if(!r.length)return;
if(e.key==='j'){e.preventDefault();go(cur+1)}else if(e.key==='k'){e.preventDefault();go(cur-1)}else if((e.key==='o')&&cur>=0){e.preventDefault();r[cur].open=!r[cur].open}else if(e.key==='Escape'&&cur>=0){r[cur].classList.remove('kcur');cur=-1}})})();
}`

// NextPreviewTags is everything a preview copy of an already-built page needs (page preview): the Air stylesheet,
// its script and the Docket bar. Pages rendered with PAGE_NEXT=1 get the same pieces from the renderer.
func NextPreviewTags() string {
	return "<style>" + airCSS + "</style>\n<script>" + airJS + "</script>\n" + DocketBarTag()
}
