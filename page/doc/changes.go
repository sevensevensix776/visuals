package doc

import (
	"crypto/sha256"
	"encoding/hex"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// "Changed since you read" (preview, PAGE_NEXT=1; docket-upgrade round 3). readers re-read review docs after agents
// update them and cannot tell what moved. Each h2 gets a stable id and a short hash of its section text; a small
// script compares the hashes with the ones saved at his last visit (localStorage) and marks sections that differ.

var (
	secH2Re  = regexp.MustCompile(`<h2([^>]*)>`)
	secTagRe = regexp.MustCompile(`(?s)<(script|style)\b.*?</(script|style)>|<[^>]*>`)
	secWsRe  = regexp.MustCompile(`\s+`)
	secSlug  = regexp.MustCompile(`[^a-z0-9]+`)
)

// SectionHash is the first 8 hex digits of the sha256 of a section's text (tags dropped, white space folded).
// Attributes never count, so a per-render token in a button cannot make a section look changed.
func SectionHash(sectionHTML string) string {
	t := secTagRe.ReplaceAllString(sectionHTML, " ")
	t = secWsRe.ReplaceAllString(strings.TrimSpace(html.UnescapeString(t)), " ")
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])[:8]
}

// MarkSections adds data-sid and data-sh to every <h2> of a doc body (a section runs to the next h2) and appends
// the style and script that mark changed sections. Callers use it only when Next() is true.
func MarkSections(body string) string {
	locs := secH2Re.FindAllStringSubmatchIndex(body, -1)
	if len(locs) == 0 {
		return body
	}
	var b strings.Builder
	b.WriteString(body[:locs[0][0]])
	used := map[string]bool{}
	for i, l := range locs {
		end := len(body)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		sec := body[l[1]:end]
		id := strings.Trim(secSlug.ReplaceAllString(strings.ToLower(secTagRe.ReplaceAllString(firstLine(sec), "")), "-"), "-")
		if id == "" {
			id = "s"
		}
		// A plain counter keeps ids unique past ten duplicates; they serve anchors only (changes compare by hash).
		base := id
		for n := 2; used[id]; n++ {
			id = base + "-" + strconv.Itoa(n)
		}
		used[id] = true
		b.WriteString(`<h2` + body[l[2]:l[3]] + ` data-sid="` + id + `" data-sh="` + SectionHash(sec) + `">`)
		b.WriteString(sec)
	}
	return b.String() + `<style id="dchg-style">` + changesCSS + `</style><script id="dchg-script">` + changesJS + `</script>`
}

// firstLine is the heading text: everything up to the first </h2>.
func firstLine(s string) string {
	if i := strings.Index(s, "</h2>"); i >= 0 {
		return s[:i]
	}
	return s
}

const changesCSS = `
.dchg,.dchgb{box-shadow:inset 3px 0 0 var(--accent,#6b4eff)}
.dchgchip{font:600 11px/1 var(--font,system-ui,sans-serif);letter-spacing:.04em;text-transform:uppercase;color:var(--accent-ink,var(--accent,#6b4eff));border:1px solid var(--accent,#6b4eff);border-radius:var(--r-card);padding:3px 8px;align-self:center}
.dchgnote{display:flex;flex-wrap:wrap;gap:6px 12px;align-items:center;margin:0 0 14px;padding:8px 12px;border:1px solid var(--accent,#6b4eff);border-left-width:3px;border-radius:var(--r-card);background:var(--soft,transparent);color:var(--fg,inherit);font:14px/1.4 var(--font,system-ui,sans-serif)}
.dchgnote a{color:var(--accent-ink,var(--accent,#6b4eff));font-weight:600}
@media print{.dchgnote,.dchgchip{display:none}.dchg,.dchgb{box-shadow:none}}
`

const changesJS = `(function(){
function ls(f){try{return f()}catch(_){return null}}
var hs=[].slice.call(document.querySelectorAll('h2[data-sh]'));if(!hs.length)return;
var key='docket:secs:'+location.pathname,cur={},curv=[];
hs.forEach(function(h){var v=h.getAttribute('data-sh');cur[h.getAttribute('data-sid')]=v;curv.push(v)});
// The intro is everything in .md before the first h2, minus the title, the front-matter block and our own notice.
var md=document.querySelector('.md')||document.body,it='';
for(var e=md.firstElementChild;e&&e!==hs[0];e=e.nextElementSibling){if(e.tagName==='H1'||e.tagName==='SCRIPT'||e.tagName==='STYLE'||e.id==='dchg-note'||e.classList.contains('md-fm'))continue;it+=' '+e.textContent}
it=it.replace(/\s+/g,' ').trim();var ih=0x811c9dc5;for(var k=0;k<it.length;k++){ih=Math.imul(ih^it.charCodeAt(k),16777619)>>>0}ih='i'+ih.toString(16);
// A reload in the same tab keeps the first visit's baseline, so the marks do not vanish on reload.
var sk='docket:secs0:'+location.pathname,base=ls(function(){return sessionStorage.getItem(sk)});
if(base===null){base=ls(function(){return localStorage.getItem(key)})||JSON.stringify({t:Date.now(),s:cur});ls(function(){sessionStorage.setItem(sk,base)})}
var prev=ls(function(){var o=JSON.parse(base||'null');return o&&typeof o==='object'&&o.s&&typeof o.s==='object'?o:null});
if(prev){var n=0,first=null,ref=hs[0].getBoundingClientRect().left,bar=function(e,c){var cs=getComputedStyle(e),d=ref-13-e.getBoundingClientRect().left;/* bar at one x for every block; content stays put */e.style.marginLeft=((parseFloat(cs.marginLeft)||0)+d)+'px';e.style.paddingLeft=((parseFloat(cs.paddingLeft)||0)-d)+'px';e.classList.add(c)},pv=Object.keys(prev.s).map(function(k){return prev.s[k]}),ps={},cs={};
 pv.forEach(function(v){ps[v]=1});curv.forEach(function(v){cs[v]=1});
 // Changed = this section's text is not among the texts saved last visit, wherever it sat (no position, no id).
 hs.forEach(function(h){if(ps[h.getAttribute('data-sh')])return;n++;if(!first)first=h;
  bar(h,'dchg');var c=document.createElement('span');c.className='dchgchip';c.textContent='changed';h.appendChild(c);
  for(var e=h.nextElementSibling;e&&e.tagName!=='H2';e=e.nextElementSibling){if(e.tagName==='SCRIPT'||e.tagName==='STYLE')continue;bar(e,'dchgb')}});
 var gone=Math.max(0,pv.filter(function(v){return !cs[v]}).length-curv.filter(function(v){return !ps[v]}).length);
 var intro=typeof prev.i==='string'&&prev.i!==ih;
 if(n||gone||intro){var d=new Date(prev.t),m=['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'][d.getMonth()],mm=d.getMinutes();
  var when=m+' '+d.getDate()+', '+d.getHours()+':'+(mm<10?'0':'')+mm,parts=[];
  if(intro)parts.push('The intro changed');
  if(n)parts.push(n+' section'+(n>1?'s':'')+' changed');
  if(gone)parts.push(n?gone+' removed':gone+' section'+(gone>1?'s':'')+' removed');
  var note=document.createElement('div');note.className='dchgnote';note.id='dchg-note';
  var t=document.createElement('span');t.textContent=parts.join(' · ')+' since you read this on '+when+(first?' · ':'');
  note.appendChild(t);
  if(first){var a=document.createElement('a');a.href='#';a.textContent='Jump to first';a.addEventListener('click',function(ev){ev.preventDefault();first.scrollIntoView({block:'start',behavior:'smooth'})});note.appendChild(a)}
  md.insertBefore(note,md.firstChild)}
}
ls(function(){localStorage.setItem(key,JSON.stringify({t:Date.now(),s:cur,i:ih}))});
})();`
