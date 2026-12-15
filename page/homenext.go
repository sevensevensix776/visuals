package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"visuals/page/doc"
)

// .home-next.html is the "Today" home preview (a dot name, so the installed page binary never lists it on the live home). It sits beside index.html, behind
// PAGE_NEXT=1, and never changes index.html.

var needsRe = regexp.MustCompile(`(?s)<h1[^>]*>\s*Needs you\s*·\s*(\d+)`)

// needsCount reads the "Needs you · N" count from served/inbox.html. ok is false when the page or the count is absent.
func needsCount(served string) (n int, ok bool) {
	raw, err := os.ReadFile(filepath.Join(served, "inbox.html"))
	if err != nil {
		return 0, false
	}
	if len(raw) > 2<<20 {
		raw = raw[:2<<20]
	}
	m := needsRe.FindSubmatch(raw)
	if m == nil {
		return 0, false
	}
	n, err = strconv.Atoi(string(m[1]))
	return n, err == nil
}

const nextCSS = `.nbanner{display:flex;align-items:center;justify-content:space-between;gap:12px;margin:18px 0 6px;padding:18px 20px;border-radius:var(--r-card);background:var(--accent-fill,var(--accent));color:#fff;text-decoration:none}
.nbanner b{font-size:2rem;line-height:1;font-weight:700;color:#fff}.nbanner span{font-size:1.05rem;font-weight:600}.nbanner i{font-style:normal;opacity:.85;font-size:.85rem;font-weight:400}
.nchips{display:flex;flex-wrap:wrap;gap:8px}.nchip{display:inline-flex;align-items:center;gap:8px;min-height:44px;padding:0 14px;border:1px solid var(--line);border-radius:var(--r-card);background:var(--panel);color:var(--fg);text-decoration:none;font-weight:600;font-size:.9rem}
.nchip:hover{border-color:var(--accent)}.nchip .pu{font-weight:400;font-size:.75rem;color:var(--muted);margin:0;padding:0}
.nsec{margin:20px 0 6px}.nsec>h2{margin:0 0 8px}
.ntools{display:flex;flex-wrap:wrap;gap:10px;align-items:center;margin:22px 0 4px}
.ntools input{flex:1 1 220px;min-height:44px;padding:0 14px;border:1px solid var(--line);border-radius:var(--r-card);background:var(--panel);color:var(--fg);font:inherit;min-width:0}
.ntools button{min-height:44px;padding:0 16px;border:1px solid var(--line);border-radius:var(--r-card);background:var(--panel);color:var(--fg);font:inherit;cursor:pointer}
.nlist{display:flex;flex-direction:column}
.nrow{display:flex;align-items:center;gap:10px;min-height:44px;padding:6px 2px;border-bottom:1px solid var(--line);color:var(--fg);text-decoration:none}
.nrow:hover .nt{color:var(--accent)}.nrow .nt{flex:1 1 auto;min-width:0;overflow-wrap:anywhere;line-height:1.3}
.ndot{flex:0 0 8px;width:8px;height:8px;border-radius:50%;background:transparent}.nrow.new .ndot{background:var(--accent)}
.npill{flex:0 0 auto;font-size:.72rem;font-weight:600;padding:2px 8px;border-radius:var(--r-card);background:var(--soft);color:var(--accent-ink);white-space:nowrap}
.ntime{flex:0 0 auto;font-size:.8rem;color:var(--muted);min-width:4.6em;text-align:right;white-space:nowrap}
body.grid .nlist.nmain{display:none}body:not(.grid) .nfeedgrid{display:none}
.nday{display:block;background:none;border:0;border-radius:0;overflow:visible}.nday[open]{border:0}.nday>summary h2{white-space:nowrap}.ndb{display:flex;flex-direction:column;gap:6px}.nday>summary{margin-bottom:6px}.nday>summary h2{margin-block:0}.nday>summary{list-style:none;cursor:default}.nday>summary::-webkit-details-marker{display:none}.dshort{display:none}
.nmore{display:none}
.nfold{flex-direction:column;align-items:stretch;gap:0;padding:0}.nfold>.nfa{display:flex;align-items:center;gap:10px;min-height:44px;padding:6px 2px;color:var(--fg);text-decoration:none}.nfold>.nfa:hover .nt{color:var(--accent)}.nfold>.nfa .nt{flex:1 1 auto;min-width:0;overflow-wrap:anywhere;line-height:1.3}.nfold.new>.nfa .ndot{background:var(--accent)}
.nkids{display:flex;flex-direction:column;padding:0 0 6px 18px}.nkids:empty{display:none}.nkids a{display:flex;align-items:center;min-height:44px;color:var(--fg);text-decoration:none;font-size:.9rem;line-height:1.3;overflow-wrap:anywhere}.nkids a:hover{color:var(--accent)}
.nstale{opacity:.6;font-weight:500}
#nlater .nrow{flex-wrap:nowrap;padding-block:0}#nlater .nrow .nt{flex:1 1 0;min-width:0;align-self:stretch;display:flex;align-items:center;color:var(--fg);text-decoration:none}.nrx{flex:0 0 44px;width:44px;height:44px;border:0;background:none;color:var(--muted);font:inherit;font-size:1.3rem;cursor:pointer}.nrx:hover{color:var(--accent)}
#nlater:not(.all) .nrow:nth-child(n+6){display:none}#nlater .nmore:not([hidden]){display:block;margin-top:8px;min-height:44px;width:100%;background:none;border:1px solid var(--line);border-radius:var(--r-control);color:inherit;font:inherit}
.nkids a.new::before{content:"";flex:0 0 6px;width:6px;height:6px;margin-right:8px;border-radius:50%;background:var(--accent)}
#nrecent .nrow{flex-wrap:nowrap;padding-block:0}#nrecent .nrow .nt{flex:1 1 0;min-width:0;align-self:stretch;display:flex;align-items:center;color:var(--fg);text-decoration:none}
#nrecent:not(.all) .nrow:nth-child(n+6){display:none}#nrecent .nmore:not([hidden]){display:block;margin-top:8px;min-height:44px;width:100%;background:none;border:1px solid var(--line);border-radius:var(--r-control);color:inherit;font:inherit}
@media (min-width:1100px){#nnew .nrow.ndup{display:none}#nnew.ndall{display:none}}
@media print{.wrap.gal{display:block!important}.nside{position:static!important;max-height:none!important;overflow:visible!important}.nfeed{display:block!important}.nmore{display:none!important}#nlater:not(.all) .nrow,#nrecent:not(.all) .nrow,#nnew:not(.all) .nrow{display:flex!important}#nnew .nrow.ndup{display:flex!important}}
@media (max-width:600px){#nnew:not(.all) .nrow:nth-child(n+3){display:none}.nmore:not([hidden]){display:block;margin-top:8px;min-height:44px;width:100%;background:none;border:1px solid var(--line);border-radius:var(--r-control);color:inherit;font:inherit}.nday>summary{cursor:pointer;min-height:44px;display:flex;align-items:center}.nday>summary h2{margin:0}.dlong{display:none}.dshort{display:inline}.nday:not([open])>summary::after{content:"+";margin-left:auto;color:var(--muted)}.nday[open]>summary::after{content:"\2212";margin-left:auto;color:var(--muted)}}
.nsel{outline:2px solid var(--accent);outline-offset:-2px;border-radius:var(--r-card);scroll-margin:72px 0 16px}.nrow:focus-visible,.nkids a:focus-visible{outline:2px solid var(--accent);outline-offset:-2px}
.nkeys{display:none}
@media (min-width:1100px){.nkeys{display:block;margin:14px 0 0;font-size:.8rem;color:var(--muted)}.nkeys summary{cursor:pointer}.nkeys p{margin:6px 0 0;line-height:1.5}.nkeys kbd{font:inherit;font-weight:600;color:var(--fg)}}
.nempty{color:var(--muted);padding:12px 0}[hidden]{display:none!important}
.nside,.nfeed{display:contents}
@media (min-width:1100px){.wrap.gal{display:grid;grid-template-columns:400px minmax(0,900px);column-gap:32px;row-gap:12px;align-items:start;justify-content:start}.wrap.gal>header{grid-column:1/-1}.nside{display:flex;flex-direction:column;gap:6px;grid-column:1;position:sticky;top:64px;max-height:calc(100vh - 80px);overflow-y:auto}.nfeed{display:flex;flex-direction:column;gap:12px;grid-column:2;min-width:0}.nside .nbanner{margin-top:0}.nside .nsec{margin:12px 0 0}.nside .nchips{flex-wrap:wrap;overflow:visible;margin-inline:0;padding:0}.nfeed .ntools{margin-top:0}}
@media (max-width:480px){.nfold>.nfa{flex-wrap:wrap;row-gap:2px}.nfold>.nfa .nt{flex:1 1 calc(100% - 30px)}.nfold>.nfa .npill{margin-left:18px}.nchips{flex-wrap:nowrap;overflow-x:auto;scrollbar-width:none;margin-inline:-16px;padding:0 16px 2px}.nchip{flex:0 0 auto;white-space:nowrap}.nbanner{padding:14px 16px}.nbanner b{font-size:1.6rem}.nrow{flex-wrap:wrap;row-gap:2px}.nrow .nt{flex:1 1 calc(100% - 30px)}.nrow .npill{margin-left:18px}.ntime{text-align:left;min-width:0}}`

// nextList draws the compact list: one h2 per day, one row per page, a day's ships folded under one summary.
// rows must be sorted newest first.
func nextList(rows []*idxRow, loc *time.Location, now time.Time) string {
	return nextListIn("", rows, loc, now)
}

// peekPage is one child page of a folder row; folderPeek is the data-folder JSON (n total pages, p the newest 5, t every page's mtime in unix seconds).
type peekPage struct {
	T string `json:"t"`
	U string `json:"u"`
	M int64  `json:"m"`
}
type folderPeek struct {
	N int        `json:"n"`
	P []peekPage `json:"p"`
	T []int64    `json:"t"`
	// A is every page's URL, parallel to T, so the script can skip pages already read.
	A []string `json:"a"`
	// Titles feeds the row's search text; it is not sent to the script.
	Titles []string `json:"-"`
}

// folderPeekOf lists a folder row's pages (newest 5 plus every mtime). ok is false for a row that is not a served folder with pages.
func folderPeekOf(served string, r *idxRow) (folderPeek, bool) {
	var fp folderPeek
	if served == "" || !strings.HasSuffix(r.href, "/") || r.name == "next" || !isDir(filepath.Join(served, r.name)) {
		return fp, false
	}
	pages := folderPages(served, r.name)
	var all []peekPage
	for _, pg := range pages {
		t, err := time.Parse(time.RFC3339, pg.D)
		if err != nil {
			continue
		}
		all = append(all, peekPage{T: pg.T, U: pg.U, M: t.Unix()})
	}
	if len(all) == 0 {
		return fp, false
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].M > all[j].M })
	fp.N = len(all)
	for _, p := range all {
		fp.T = append(fp.T, p.M)
		fp.A = append(fp.A, p.U)
		fp.Titles = append(fp.Titles, strings.ToLower(p.T))
	}
	fp.P = all[:min(5, len(all))]
	return fp, true
}

// nextListIn is nextList for a served root: folder rows (docs/, workflow-lab/) carry their newest pages.
func nextListIn(served string, rows []*idxRow, loc *time.Location, now time.Time) string {
	var out []string
	var dayRows []string
	dayHead, dayShort, dayCount := "", "", 0
	recent := map[string]bool{now.In(loc).Format("2006-01-02"): true, now.In(loc).AddDate(0, 0, -1).Format("2006-01-02"): true}
	row := func(r *idxRow) string {
		if fp, ok := folderPeekOf(served, r); ok {
			js, _ := json.Marshal(fp)
			// A folder is "new" by its child pages only: a directory mtime moves when a page is deleted and stays when one is rewritten in place.
			newest := time.Unix(fp.T[0], 0)
			return fmt.Sprintf(`<div class="nrow nfold" data-href="%s" data-mt="%d" data-q="%s" data-folder="%s"><a class="nfa" href="%s"><span class="ndot"></span><span class="nt">%s</span><span class="npill">Folder</span><span class="ntime">%s</span></a><div class="nkids"></div></div>`,
				pyEscape(r.href), newest.UnixMilli(), pyEscape(strings.ToLower(r.title+" folder ")+strings.Join(fp.Titles, " ")), pyEscape(string(js)), pyEscape(r.href), pyEscape(r.title), newest.In(loc).Format("3:04 PM"))
		}
		return fmt.Sprintf(`<a class="nrow" href="%s" data-mt="%d" data-q="%s"><span class="ndot"></span><span class="nt">%s</span><span class="npill">%s</span><span class="ntime">%s</span></a>`,
			pyEscape(r.href), r.mt.UnixMilli(), pyEscape(strings.ToLower(r.title+" "+r.kind)), pyEscape(r.title), pyEscape(r.kind), r.mt.In(loc).Format("3:04 PM"))
	}
	cur := ""
	var ships []string
	closeDay := func() {
		if cur == "" {
			return
		}
		if len(ships) > 0 {
			s := "s"
			if len(ships) == 1 {
				s = ""
			}
			dayRows = append(dayRows, fmt.Sprintf(`<details class="ships"><summary>%d ship%s</summary>%s</details>`, len(ships), s, strings.Join(ships, "\n")))
		}
		// Every day renders open; on a phone the script closes the days before yesterday (a count summary replaces the list).
		pg := "pages"
		if dayCount == 1 {
			pg = "page"
		}
		old := ""
		if !recent[cur] {
			old = " data-old"
		}
		out = append(out, fmt.Sprintf(`<details class="nday" open%s><summary><h2><span class="dlong">%s</span><span class="dshort">%s · %d %s</span></h2></summary>`, old, dayHead, dayShort, dayCount, pg))
		out = append(out, `<div class="ndb">`)
		out = append(out, dayRows...)
		out = append(out, "</div></details>")
		ships, dayRows, dayCount = nil, nil, 0
	}
	for _, r := range rows {
		if r.day != cur {
			closeDay()
			cur = r.day
			dayHead, dayShort = cur, cur
			if d, err := time.Parse("2006-01-02", cur); err == nil {
				dayHead, dayShort = d.Format("Monday Jan 2"), d.Format("Mon Jan 2")
			}
		}
		dayCount++
		if strings.HasPrefix(r.name, "ship-") {
			ships = append(ships, row(r))
		} else {
			dayRows = append(dayRows, row(r))
		}
	}
	closeDay()
	return strings.Join(out, "\n")
}

const nextScript = `<script>(function(){
var DAY=864e5,now=Date.now(),seen={},last=null,store=true;
try{seen=JSON.parse(localStorage.getItem('docket:seen')||'{}')||{}}catch(e){store=false}
try{var l=localStorage.getItem('docket:lastHome');last=l?+l:null}catch(e){store=false}
try{localStorage.setItem('docket:lastHome',String(now))}catch(e){}
// A reload in the same tab keeps the first visit's baseline, so "New since your last visit" does not empty.
try{var ss=sessionStorage.getItem('docket:since');if(ss)last=+ss;else sessionStorage.setItem('docket:since',String(last||now-DAY))}catch(e){}
var since=last||now-DAY;
var mq=window.matchMedia('(max-width:600px)');
// Older days fold on a phone. Turning the phone (or widening the window) past 600px opens them again, and narrowing folds them.
function fold(){document.querySelectorAll('.nday[data-old]').forEach(function(d){d.open=!mq.matches})}
fold();if(mq.addEventListener)mq.addEventListener('change',fold);
// Read later: pages starred in the Docket bar (docket:later). Opening one does not remove it; the x does.
(function(){var lb=document.getElementById('nlater');if(!lb)return;var ROOT=location.pathname.indexOf('/docket/')===0?'/docket/':'/',ll=lb.querySelector('.nl'),lm=lb.querySelector('.nmore');
 function get(){try{var v=JSON.parse(localStorage.getItem('docket:later')||'[]');return Array.isArray(v)?v:[]}catch(e){return[]}}
 ` + doc.OkUJS + `
 function ago(s){if(s<120)return'just now';var m=s/60;if(m<90)return Math.floor(m)+'m ago';var h=m/60;if(h<48)return Math.floor(h)+'h ago';return Math.floor(h/24)+'d ago'}
 function draw(){var a=get();ll.textContent='';if(!a.length){lb.hidden=true;return}
  a.forEach(function(x){if(!x||!okU(x.u))return;var r=document.createElement('div');r.className='nrow';
   var l=document.createElement('a');l.className='nt';l.href=ROOT+x.u;l.textContent=x.t||x.u;
   var t=document.createElement('span');t.className='ntime';var at=+x.at,age=(Date.now()-at)/1000;if(isFinite(at)&&at>0&&age>=0)t.textContent='saved '+ago(age);
   var b=document.createElement('button');b.type='button';b.className='nrx';b.textContent='×';b.setAttribute('aria-label','Remove from Read later');
   b.addEventListener('click',function(){var c=get();c=c.filter(function(y){return y&&y.u!==x.u});try{localStorage.setItem('docket:later',JSON.stringify(c))}catch(e){return}draw()});
   r.appendChild(l);r.appendChild(t);r.appendChild(b);ll.appendChild(r)});
  var n=ll.children.length;lb.querySelector('.nc').textContent='('+n+')';
  if(lm){lm.hidden=n<=5||lb.classList.contains('all');lm.textContent='Show all '+n}
  lb.hidden=!n}
 if(lm)lm.addEventListener('click',function(){lb.classList.add('all');lm.hidden=true});
 draw();addEventListener('storage',draw);addEventListener('pageshow',draw)})();
// Recently read: pages the Docket bar logged (docket:recent), newest first. A corrupt value or a bad entry is dropped and the clean list is written back.
(function(){var rb=document.getElementById('nrecent');if(!rb)return;var ROOT=location.pathname.indexOf('/docket/')===0?'/docket/':'/',rl=rb.querySelector('.nl'),rm=rb.querySelector('.nmore');
 ` + doc.OkUJS + `
 function ago(s){if(s<120)return'just now';var m=s/60;if(m<90)return Math.floor(m)+'m ago';var h=m/60;if(h<48)return Math.floor(h)+'h ago';return Math.floor(h/24)+'d ago'}
 function get(){var raw=null,v=[],bad=false;try{raw=localStorage.getItem('docket:recent')}catch(e){return[]}
  try{v=JSON.parse(raw||'[]')}catch(e){v=[];bad=true}if(!Array.isArray(v)){v=[];bad=true}
  var sd={},out=[];v.forEach(function(x){if(!x||typeof x!=='object'||!okU(x.u)||sd[x.u]){bad=true;return}sd[x.u]=1;out.push(x)});
  if(out.length>30){out=out.slice(0,30);bad=true}
  if(bad&&raw!==null){try{localStorage.setItem('docket:recent',JSON.stringify(out))}catch(e){}}return out}
 function draw(){var a=get();rl.textContent='';
  a.forEach(function(x){var r=document.createElement('div');r.className='nrow';var l=document.createElement('a');l.className='nt';l.href=ROOT+x.u;l.textContent=(typeof x.t==='string'&&x.t)||x.u;
   var t=document.createElement('span');t.className='ntime';var at=+x.at,age=(Date.now()-at)/1000;if(isFinite(at)&&at>0&&age>=0)t.textContent=ago(age);
   r.appendChild(l);r.appendChild(t);rl.appendChild(r)});
  var n=rl.children.length;rb.querySelector('.nc').textContent='('+n+')';
  if(rm){rm.hidden=n<=5||rb.classList.contains('all');rm.textContent='Show all '+n}
  rb.hidden=!n}
 if(rm)rm.addEventListener('click',function(){rb.classList.add('all');rm.hidden=true});
 draw();addEventListener('storage',draw);addEventListener('pageshow',draw)})();
var rows=[].slice.call(document.querySelectorAll('.nmain .nrow'));
function rhref(r){return r.getAttribute('href')||r.dataset.href||''}
// A folder row reads "docs · 6 new" (child pages newer than the visit baseline) or "362 pages", with its newest child titles as links.
function peek(r,onlyNew){var d;try{d=JSON.parse(r.dataset.folder)}catch(e){return}
 var s=since/1000,nn=0,A=d.a||[];(d.t||[]).forEach(function(t,i){if(t>s&&!seen[A[i]])nn++});r.dataset.nn=nn;
 var nt=r.querySelector('.nt');if(!r.dataset.title)r.dataset.title=nt.textContent;
 nt.textContent=r.dataset.title+' · '+(nn?nn+' new':d.n+(d.n===1?' page':' pages'));
 var k=r.querySelector('.nkids');k.textContent='';
 (d.p||[]).filter(function(p){return !onlyNew||(p.m>s&&!seen[p.u])}).slice(0,3).forEach(function(p){var a=document.createElement('a');a.href=p.u;a.textContent=p.t;if(p.m>s&&!seen[p.u])a.className='new';k.appendChild(a)})}
rows.forEach(function(r){if(r.dataset.folder)peek(r,false)});
var fresh=rows.filter(function(r){return r.dataset.folder?+r.dataset.nn>0:+r.dataset.mt>since&&!seen[rhref(r).replace(/^\//,'')]});
fresh.forEach(function(r){r.classList.add('new')});
var box=document.getElementById('nnew');
if(store&&box&&fresh.length){
 var list=box.querySelector('.nl');
 fresh.slice(0,12).forEach(function(r){var c=r.cloneNode(true);c.removeAttribute('data-q');if(c.dataset.folder)peek(c,true);list.appendChild(c)});
 box.querySelector('.nc').textContent=fresh.length>12?'(12 of '+fresh.length+')':'('+fresh.length+')';
 var mb=box.querySelector('.nmore');if(mb&&fresh.length>2){mb.hidden=false;mb.textContent='Show all '+Math.min(fresh.length,12);mb.addEventListener('click',function(){box.classList.add('all');mb.remove()})}
 box.hidden=false}
// Two columns (>=1100px): a page row in New that the feed already shows on its first screen gets .ndup (CSS hides it only at that width; a phone is unchanged).
function dedupe(){if(!box)return;var seenH={},vh=innerHeight,y=scrollY;
 rows.forEach(function(r){if(r.hidden||!r.getClientRects().length)return;if(r.getBoundingClientRect().top+y<vh)seenH[rhref(r)]=1});
 var vis=0;box.querySelectorAll('.nl>.nrow').forEach(function(c){var d=!!seenH[rhref(c)];c.classList.toggle('ndup',d);if(!d)vis++});
 box.classList.toggle('ndall',!vis)}
addEventListener('resize',dedupe);
function ago(s){if(s<120)return'just now';var m=s/60;if(m<90)return Math.floor(m)+'m ago';var h=m/60;if(h<48)return Math.floor(h)+'h ago';return Math.floor(h/24)+'d ago'}
document.querySelectorAll('.pu[data-t]').forEach(function(e){e.textContent='updated '+ago(Date.now()/1000-(+e.dataset.t))});
var q=document.getElementById('nq'),tg=document.getElementById('nview'),cards=[].slice.call(document.querySelectorAll('.nfeedgrid .gcard'));
cards.forEach(function(c){c.dataset.q=c.textContent.toLowerCase()});
function filter(){var s=q.value.trim().toLowerCase(),words=s?s.split(/\s+/):[],shown=0;
 function ok(t){return words.every(function(w){return t.indexOf(w)>=0})}
 rows.forEach(function(r){var v=ok(r.dataset.q);r.hidden=!v;if(v)shown++});
 cards.forEach(function(c){c.hidden=!ok(c.dataset.q)});
 document.querySelectorAll('.nday').forEach(function(d){var any=d.querySelector('.nrow:not([hidden])');d.hidden=!any;if(s&&any)d.open=true});
 document.querySelectorAll('.nmain details.ships').forEach(function(d){var any=d.querySelector('.nrow:not([hidden])');d.hidden=!any;if(s)d.open=!!any});
 document.querySelectorAll('.nfeedgrid details.ships').forEach(function(d){var any=d.querySelector('.gcard:not([hidden])');d.hidden=!any;if(s)d.open=!!any});
 document.querySelectorAll('.nfeedgrid h2').forEach(function(h){var n=h.nextElementSibling,vis=false;while(n&&n.tagName!=='H2'){if(n.matches('.gcard:not([hidden])')||(n.querySelector&&n.querySelector('.gcard:not([hidden])')))vis=true;n=n.nextElementSibling}h.hidden=!vis});
 document.getElementById('nnone').hidden=shown>0;dedupe()}
q.addEventListener('input',filter);
function view(v){document.body.classList.toggle('grid',v==='grid');tg.textContent=v==='grid'?'Grid':'List';tg.setAttribute('aria-pressed',String(v==='grid'))}
var v='list';try{v=localStorage.getItem('docket:view')==='grid'?'grid':'list'}catch(e){}
view(v);dedupe();
tg.addEventListener('click',function(){v=v==='grid'?'list':'grid';view(v);dedupe();try{localStorage.setItem('docket:view',v)}catch(e){}});
// Keyboard: j/k (and arrows) walk the visible rows in reading order; Enter/o open; s stars into Read later; x removes a Read later row; f filters.
(function(){var ROOT=location.pathname.indexOf('/docket/')===0?'/docket/':'/',cur=null,SEL='#nnew .nrow,#nnew .nkids a,#nlater .nrow,#nrecent .nrow,.nmain .nrow,.nmain .nkids a';
 function stops(){return [].slice.call(document.querySelectorAll(SEL)).filter(function(e){return e.getClientRects().length>0})}
 function link(e){return e.tagName==='A'?e:e.querySelector('a.nfa,a.nt')}
 function typing(t){return !!t&&(t.isContentEditable||/^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName))}
 ` + doc.OkUJS + `
 function toU(h){h=h||'';if(h.indexOf(ROOT)===0)h=h.slice(ROOT.length);return h.replace(/^\/+/,'')}
 function title(e){var l=link(e);if(e.dataset.title)return e.dataset.title;var t=l.querySelector('.nt');return(t||l).textContent.trim()}
 function pick(e){if(cur){cur.classList.remove('nsel');var o=link(cur);if(o)o.removeAttribute('aria-current')}
  cur=e;if(!e)return;e.classList.add('nsel');var l=link(e);if(l){l.setAttribute('aria-current','true');try{l.focus({preventScroll:true})}catch(x){}}
  e.scrollIntoView({block:'nearest'})}
 function live(){return !!cur&&cur.isConnected&&cur.getClientRects().length>0}
 function settle(i){if(live())return;var s=stops();pick(s[Math.min(i,s.length-1)]||null)}
 function toggleLater(e){var l=link(e),u=toU(l&&l.getAttribute('href'));if(!okU(u))return;var a;
  try{a=JSON.parse(localStorage.getItem('docket:later')||'[]');if(!Array.isArray(a))a=[]}catch(x){a=[]}
  var on=a.some(function(y){return y&&y.u===u});a=a.filter(function(y){return y&&okU(y.u)&&y.u!==u});if(!on)a.unshift({u:u,t:title(e)||u,at:Date.now()});
  try{localStorage.setItem('docket:later',JSON.stringify(a.slice(0,50)))}catch(x){return}
  dispatchEvent(new Event('storage'))}
 addEventListener('keydown',function(e){var t=e.target,k=e.key;if(e.defaultPrevented||typing(t)||document.querySelector('.dpal.open'))return;
  if((e.ctrlKey||e.metaKey||e.altKey)&&k!=='Enter')return;
  if(k==='j'||k==='k'||k==='ArrowDown'||k==='ArrowUp'){var s=stops();if(!s.length)return;var i=s.indexOf(cur),dn=k==='j'||k==='ArrowDown';
   pick(s[i<0?0:dn?Math.min(i+1,s.length-1):Math.max(i-1,0)]);e.preventDefault();return}
  if(k==='Enter'||k==='o'){if(!live())return;var l=link(cur);if(k==='Enter'&&(t.tagName==='BUTTON'||t.tagName==='SUMMARY'||(t.tagName==='A'&&t!==l)))return;
   e.preventDefault();if(e.shiftKey||e.metaKey||e.ctrlKey)window.open(l.href,'_blank','noopener');else location.href=l.href;return}
  if(k==='s'&&live()){var i2=stops().indexOf(cur);toggleLater(cur);settle(i2);e.preventDefault();return}
  if(k==='x'&&live()&&cur.closest('#nlater')){var i3=stops().indexOf(cur),b=cur.querySelector('.nrx');if(b){b.click();settle(i3)}e.preventDefault();return}
  if(k==='f'){q.focus();q.select();e.preventDefault();return}
  if(k==='?'){var h=document.querySelector('details.nkeys');if(h){h.open=!h.open;e.preventDefault()}}});
 q.addEventListener('keydown',function(e){if(e.key==='Escape')q.blur()})})();
})()</script>`

// nextHomeHTML draws home-next.html. rows must be sorted newest first (day, then time).
func nextHomeHTML(served string, rows []*idxRow, now time.Time) (string, error) {
	css, err := doc.CSSLinkedFonts()
	if err != nil {
		return "", err
	}
	mark, err := doc.Mark()
	if err != nil {
		return "", err
	}
	grid, err := feedHTML(rows)
	if err != nil {
		return "", err
	}
	loc := pacific()
	today := now.In(loc).Format("2006-01-02")
	newToday := 0
	for _, r := range rows {
		if r.mt.In(loc).Format("2006-01-02") == today {
			newToday++
		}
	}
	plural := func(n int, one, many string) string {
		if n == 1 {
			return one
		}
		return many
	}
	lede := fmt.Sprintf("%s · %d new %s today", now.In(loc).Format("Mon Jan 2"), newToday, plural(newToday, "page", "pages"))
	var banner string
	if n, ok := needsCount(served); ok {
		lede += fmt.Sprintf(" · %d %s you", n, plural(n, "needs", "need"))
		banner = fmt.Sprintf(`<a class="nbanner" href="inbox.html"><span>Needs you<br><i>Open the decision inbox</i></span><b>%d</b></a>`, n)
	}
	var chips strings.Builder
	if pins := pinnedDashboards(served, rows); len(pins) > 0 {
		chips.WriteString(`<section class="nsec" aria-label="Dashboards"><h2>Dashboards</h2><div class="nchips">`)
		// The Today pin is the day record (`page today`). When it is not from today, it goes last, muted, with its date,
		// so "Today, updated 8d ago" never sits first (2026-12-08: last rendered Nov 29).
		var stale []string
		for _, p := range pins {
			if p.href == "today.html" && p.mt.In(pacific()).Format("2006-01-02") != now.In(pacific()).Format("2006-01-02") {
				stale = append(stale, fmt.Sprintf(`<a class="nchip nstale" href="%s">Today<span class="pu">from %s</span></a>`, pyEscape(p.href), p.mt.In(pacific()).Format("Jan 2")))
				continue
			}
			fmt.Fprintf(&chips, `<a class="nchip" href="%s">%s<span class="pu" data-t="%d">updated %s</span></a>`, pyEscape(p.href), pyEscape(p.name), p.mt.Unix(), ago(now.Sub(p.mt)))
		}
		chips.WriteString(strings.Join(stale, ""))
		chips.WriteString(`</div></section>`)
	}
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="docket-home-next" content="1"><title>Docket, today</title>` + iconLinks() + `
` + doc.FontPreload() + `<style>` + css + nextCSS + startCSS + `</style></head><body>
<div class="wrap gal"><header style="display:flex;flex-direction:column;gap:14px"><div class="top"><div class="eyebrow">Docket</div>` + string(mark) + `</div>
<h1>Today<b>.</b></h1><p class="lede">` + pyEscape(lede) + `</p></header>
` + `<aside class="nside">` + banner + "\n" + startHereHTML(served, loc) + "\n" + chips.String() + `
<section class="nsec" id="nnew" hidden><h2>New since your last visit <span class="nc"></span></h2><div class="nlist nl"></div><button type="button" class="nmore" hidden>Show all</button></section>
<section class="nsec" id="nlater" hidden><h2>Read later <span class="nc"></span></h2><div class="nlist nl"></div><button type="button" class="nmore" hidden>Show all</button></section>
<section class="nsec" id="nrecent" hidden><h2>Recently read <span class="nc"></span></h2><div class="nlist nl"></div><button type="button" class="nmore" hidden>Show all</button></section>
<details class="nkeys"><summary>? keys</summary><p><kbd>j</kbd>/<kbd>k</kbd> move · <kbd>Enter</kbd> open · <kbd>s</kbd> save · <kbd>x</kbd> remove · <kbd>f</kbd> filter</p></details>
</aside><div class="nfeed"><div class="ntools"><input id="nq" type="search" placeholder="Search titles and kinds" aria-label="Search pages" autocomplete="off"><button id="nview" type="button" aria-label="Switch between list and grid">List</button></div>
<p class="nempty" id="nnone" hidden>No page matches.</p>
<div class="nlist nmain">` + nextListIn(served, rows, loc, now) + `</div>
<div class="nfeedgrid">` + grid + `</div>
</div></div>` + nextScript + startScript + doc.DocketBarTag() + `
</body></html>
`
	if !utf8.ValidString(page) {
		page = strings.ToValidUTF8(page, "")
	}
	return page, nil
}

// writeNext writes search.json always and home-next.html when PAGE_NEXT=1. Neither touches index.html.
func writeNext(served string, rows []*idxRow, now time.Time) (string, error) {
	n, err := writeSearchJSON(served, rows, now)
	if err != nil {
		return "", err
	}
	msg := fmt.Sprintf("search.json: %d pages", n)
	if doc.Next() {
		page, err := nextHomeHTML(served, rows, now)
		if err != nil {
			return msg, err
		}
		if err := writeAtomic(filepath.Join(served, ".home-next.html"), []byte(page)); err != nil {
			return msg, err
		}
		msg += "; .home-next.html written"
	}
	return msg, nil
}

// stableIndexHead builds the gallery head with PAGE_NEXT off, so the preview stylesheet that doc.CSS() adds
// under PAGE_NEXT=1 never reaches index.html (the gallery stays byte for byte the same until the user picks).
func stableIndexHead() (string, error) {
	v, had := os.LookupEnv("PAGE_NEXT")
	os.Setenv("PAGE_NEXT", "0")
	defer func() {
		if had {
			os.Setenv("PAGE_NEXT", v)
		} else {
			os.Unsetenv("PAGE_NEXT")
		}
	}()
	return indexHead()
}
