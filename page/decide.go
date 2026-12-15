package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"visuals/page/tokens"
)

// page preview-decide FEED.json writes served/next-preview/decide-deck.html: a phone-first "decision deck" over the Cortana
// /inbox feed. One decision per screen. PREVIEW ONLY: the page has no network code at all; a tap saves
// {id, n, label, at} to localStorage and moves on (a test pins this). the reader reviews it on a phone, then picks
// whether Cortana's Decide tab should work this way.

type deckOption struct {
	N           int    `json:"n"`
	Label       string `json:"label"`
	Recommended bool   `json:"recommended"`
}

type deckItem struct {
	ID       string       `json:"id"`
	Title    string       `json:"title"`
	Question string       `json:"question"`
	Detail   string       `json:"detail"`
	Options  []deckOption `json:"options"`
	Age      string       `json:"age"`
	Effort   string       `json:"effort"`
	Session  string       `json:"session"`
	Pill     string       `json:"pill"`
	Tone     string       `json:"tone"`
	At       string       `json:"at"`
}

type deckFeed struct {
	Decisions []struct {
		deckItem
		Ask *struct {
			Question string       `json:"question"`
			Detail   string       `json:"detail"`
			Options  []deckOption `json:"options"`
		} `json:"ask"`
	} `json:"decisions"`
}

// parseDeck reads the feed and returns the decisions in deck order: warn / DECIDE NOW first, then one_tap, then
// newest. A missing or empty ask falls back to the title, with no options (the page then offers only Skip).
func parseDeck(feed []byte) ([]deckItem, error) {
	var f deckFeed
	if err := json.Unmarshal(feed, &f); err != nil {
		return nil, fmt.Errorf("feed: %w", err)
	}
	items := make([]deckItem, 0, len(f.Decisions))
	for _, d := range f.Decisions {
		it := d.deckItem
		it.Question = it.Title
		it.Detail = d.Detail
		it.Options = []deckOption{}
		if d.Ask != nil {
			if strings.TrimSpace(d.Ask.Question) != "" {
				it.Question = d.Ask.Question
			}
			if strings.TrimSpace(d.Ask.Detail) != "" {
				it.Detail = d.Ask.Detail
			}
			if len(d.Ask.Options) > 0 {
				it.Options = d.Ask.Options
			}
		}
		items = append(items, it)
	}
	rank := func(it deckItem) (int, int) {
		a, b := 1, 1
		if it.Tone == "warn" || it.Pill == "DECIDE NOW" {
			a = 0
		}
		if it.Effort == "one_tap" {
			b = 0
		}
		return a, b
	}
	sort.SliceStable(items, func(i, j int) bool {
		ai, bi := rank(items[i])
		aj, bj := rank(items[j])
		if ai != aj {
			return ai < aj
		}
		if bi != bj {
			return bi < bj
		}
		return items[i].At > items[j].At // RFC3339 UTC strings sort by time
	})
	return items, nil
}

// deckHTML builds the self-contained page. json.Marshal escapes <, > and & as < etc., so a title holding
// "</script>" cannot end the data block.
func deckHTML(items []deckItem) (string, error) {
	data, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	h, err := tokens.LoadHouse()
	if err != nil {
		return "", err
	}
	r := strings.NewReplacer("__LIGHT__", h.Light.CSS(), "__DARK__", h.Dark.CSS(), "__DATA__", string(data))
	return r.Replace(deckPage), nil
}

func cmdPreviewDecide(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: page preview-decide FEED.json (the Cortana /inbox feed)")
	}
	feed, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	items, err := parseDeck(feed)
	if err != nil {
		return err
	}
	out, err := deckHTML(items)
	if err != nil {
		return err
	}
	dir := filepath.Join(servedDir(), previewDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "decide-deck.html")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(out), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	fmt.Printf("%s (%d decisions)\n", path, len(items))
	return nil
}

const deckPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>Decide deck (preview)</title>
<style>
:root{__LIGHT__;--font:"Helvetica Neue",Helvetica,Arial,sans-serif;--r-card:0;--r-control:0}
@media (prefers-color-scheme: dark){:root:not([data-theme="light"]){__DARK__}}
:root[data-theme="dark"]{__DARK__}
*{box-sizing:border-box}
html,body{margin:0;height:100%}
body{background:var(--bg);color:var(--body);font:16px/1.5 var(--font);overflow-x:hidden;-webkit-text-size-adjust:100%}
#app{height:100vh;height:100dvh;display:flex;flex-direction:column;padding:0 16px;max-width:640px;margin:0 auto}
.top{position:sticky;top:0;background:var(--bg);padding:10px 0 8px;border-bottom:1px solid var(--line);z-index:2}
.row{display:flex;align-items:center;justify-content:space-between;gap:8px}
.top a{color:var(--accent-ink);font-weight:500;text-decoration:none;min-height:32px;display:inline-flex;align-items:center}
.prog{font-size:.875rem;color:var(--muted);font-variant-numeric:tabular-nums}
.chips{display:flex;gap:6px;margin-top:6px;overflow-x:auto;scrollbar-width:none}
.chips::-webkit-scrollbar{display:none}
.chip{flex:none;font:500 .8125rem/1 var(--font);padding:8px 12px;border-radius:var(--r-card);border:1px solid var(--line);background:transparent;color:var(--body);cursor:pointer}
.chip[aria-pressed="true"]{background:var(--accent-fill,var(--accent));border-color:var(--accent-fill,var(--accent));color:#fff}
.bar{height:3px;background:var(--line);margin-top:8px;border-radius:var(--r-control);overflow:hidden}
.bar i{display:block;height:100%;background:var(--accent);width:0}
main{flex:1;min-height:0;display:flex;flex-direction:column;padding:14px 0 6px;overflow-y:auto;overscroll-behavior:contain}
.meta{flex:none;font-size:.8125rem;color:var(--muted);margin:0 0 10px;display:flex;gap:8px;flex-wrap:wrap}
.tag{background:var(--soft);color:var(--accent-ink);border-radius:var(--r-card);padding:1px 8px;font-weight:500}
h1{flex:none;font-size:1.375rem;line-height:1.25;font-weight:600;color:var(--fg);margin:0 0 14px;letter-spacing:-.01em;overflow-wrap:anywhere}
.why{flex:0 1 auto;min-height:5em;overflow-y:auto;overscroll-behavior:contain;margin:0 0 14px;color:var(--body);white-space:pre-line;overflow-wrap:anywhere;font-size:.9375rem}
.opts{flex:none;margin-top:auto;display:flex;flex-direction:column;gap:10px}
.btn{font:500 1rem/1.25 var(--font);min-height:48px;padding:12px 16px;border-radius:var(--r-card);border:1px solid var(--line);background:var(--panel);color:var(--fg);cursor:pointer;text-align:left;display:flex;gap:10px;align-items:center;width:100%}
.btn kbd{font:500 .75rem var(--font);color:var(--muted);border:1px solid var(--line);border-radius:var(--r-control);padding:1px 6px}
.btn.rec{min-height:60px;background:var(--accent-fill,var(--accent));border-color:var(--accent-fill,var(--accent));color:#fff;font-size:1.125rem;font-weight:600}
.btn.rec kbd{color:#fff;border-color:rgba(255,255,255,.5)}
.nav{display:flex;gap:10px;margin-top:6px}
.nav .btn{justify-content:center;text-align:center;color:var(--muted)}
.nav .btn:disabled{opacity:.4;cursor:default}
.none{color:var(--muted);margin:0 0 10px}
.toast{position:fixed;left:16px;right:16px;top:calc(8px + env(safe-area-inset-top));max-width:608px;margin:0 auto;background:var(--fg);color:var(--bg);padding:12px 16px;border-radius:var(--r-card);font-weight:500;text-align:center;opacity:0;transform:translateY(8px);transition:opacity .15s,transform .15s;pointer-events:none;z-index:5}
.toast.on{opacity:1;transform:none}
.done{overflow-y:auto;min-height:0}
.done h1{margin-top:12px}
.picks{list-style:none;margin:0 0 16px;padding:0}
.picks li{padding:10px 0;border-bottom:1px solid var(--line);overflow-wrap:anywhere;font-size:.9375rem}
.picks b{color:var(--accent-ink);font-weight:600}
.foot{flex:none;font-size:.75rem;color:var(--muted);padding:2px 0 calc(8px + env(safe-area-inset-bottom))}
@media (max-height:720px){main{padding-top:8px}.meta{margin-bottom:6px}h1{font-size:1.2rem;margin-bottom:8px}.why{min-height:3.2em;margin-bottom:8px}.opts{gap:6px}.btn{padding:8px 14px}.btn.rec{min-height:52px}.nav{margin-top:2px}}
</style></head><body>
<div id="app">
<div class="top">
<div class="row"><a href="../index.html">&larr; Docket</a><span class="prog" id="prog"></span></div>
<div class="chips" id="chips" role="group" aria-label="Filter"></div>
<div class="bar"><i id="barfill"></i></div>
</div>
<main id="card"></main>
<div class="foot">Preview only. Nothing here is sent anywhere.</div>
</div>
<div class="toast" id="toast" role="status"></div>
<script type="application/json" id="deck-data">__DATA__</script>
<script>
(function(){
var ALL=JSON.parse(document.getElementById('deck-data').textContent);
ALL.forEach(function(d,i){if(!d.id)d.id='noid-'+i});
var FILTERS=[
 {k:'all',t:'All',f:function(){return true}},
 {k:'one',t:'One tap',f:function(d){return d.effort==='one_tap'}},
 {k:'today',t:'Today',f:function(d){return d.age==='today'}},
 {k:'stale',t:'Stale',f:function(d){return d.age==='older'}}
];
var KEY='docket:deckPicks';
var filter='all',pos=0,picks=Object.create(null),skipped=Object.create(null),ended=false;
// Review 2-3: a pick or skip locks input for 400 ms, so a double tap or a held key cannot answer the next card unseen.
var lockUntil=0;function locked(){var t=Date.now();if(t<lockUntil)return true;lockUntil=t+400;return false}
var $=function(id){return document.getElementById(id)};
function load(){try{var a=JSON.parse(localStorage.getItem(KEY)||'[]');a.forEach(function(p){picks[p.id]=p})}catch(e){}}
function save(){try{localStorage.setItem(KEY,JSON.stringify(Object.keys(picks).map(function(k){return picks[k]})))}catch(e){}}
function list(){var f=FILTERS.filter(function(x){return x.k===filter})[0].f;return ALL.filter(f)}
function el(tag,cls,text){var e=document.createElement(tag);if(cls)e.className=cls;if(text!=null)e.textContent=text;return e}
var toastT;
function toast(msg){var t=$('toast');t.textContent=msg;t.classList.add('on');clearTimeout(toastT);toastT=setTimeout(function(){t.classList.remove('on')},1800)}
function chips(){
 var c=$('chips');c.textContent='';
 FILTERS.forEach(function(x){
  var n=ALL.filter(x.f).length;
  var b=el('button','chip',x.t+' '+n);b.type='button';b.setAttribute('aria-pressed',x.k===filter?'true':'false');
  b.onclick=function(){filter=x.k;pos=0;ended=false;render()};
  c.appendChild(b);
 });
}
function pick(d,o){if(locked())return;
 picks[d.id]={id:d.id,n:o.n,label:o.label,at:new Date().toISOString()};delete skipped[d.id];save();
 toast('Saved here only (preview, not sent)');advance();
}
function skip(d){if(locked())return;if(!picks[d.id])skipped[d.id]=1;advance()}
function advance(){pos++;render()}
function back(){if(ended){ended=false;pos=Math.max(0,list().length-1)}else if(pos>0)pos--;render()}
function render(){
 chips();
 var L=list(),card=$('card');card.textContent='';
 if(pos>=L.length)ended=true;
 $('prog').textContent=ended?L.length+' of '+L.length:(L.length?(pos+1)+' of '+L.length:'0 of 0');
 $('barfill').style.width=(L.length?Math.min(100,(ended?L.length:pos)/L.length*100):0)+'%';
 if(ended||!L.length){return done(L,card)}
 var d=L[pos];
 var m=el('p','meta');
 if(d.pill)m.appendChild(el('span','tag',d.pill));
 if(d.session)m.appendChild(el('span','',d.session));
 if(d.age)m.appendChild(el('span','',d.age.replace('_',' ')));
 card.appendChild(m);
 card.appendChild(el('h1','',d.question||d.title));
 if(d.detail)card.appendChild(el('p','why',d.detail));
 var box=el('div','opts');
 if(!d.options.length)box.appendChild(el('p','none','No options on this one. Skip it.'));
 var rec=d.options.filter(function(o){return o.recommended})[0];
 var ordered=d.options.slice();
 if(rec){ordered.splice(ordered.indexOf(rec),1);ordered.unshift(rec)}
 ordered.forEach(function(o){
  var b=el('button','btn'+(o===rec?' rec':''));b.type='button';
  b.appendChild(el('kbd','',String(d.options.indexOf(o)+1)));
  b.appendChild(el('span','',o.label+(o===rec?' (recommended)':'')));
  b.onclick=function(){pick(d,o)};
  box.appendChild(b);
 });
 var nav=el('div','nav');
 var bb=el('button','btn','Back');bb.type='button';bb.disabled=pos===0;bb.onclick=back;
 var sb=el('button','btn','Skip');sb.type='button';sb.onclick=function(){skip(d)};
 nav.appendChild(bb);nav.appendChild(sb);box.appendChild(nav);
 card.appendChild(box);
 window.scrollTo(0,0);
}
function done(L,card){
 var np=0,ns=0;L.forEach(function(d){if(picks[d.id])np++;else if(skipped[d.id])ns++});
 var w=el('div','done');
 w.appendChild(el('h1','','Done: '+np+' picked, '+ns+' skipped'));
 var ul=el('ul','picks');
 L.forEach(function(d){var p=picks[d.id];if(!p)return;var li=el('li');li.appendChild(el('b','',p.label));li.appendChild(document.createTextNode(' on '+(d.question||d.title)));ul.appendChild(li)});
 w.appendChild(ul);
 var bb=el('button','btn','Back');bb.type='button';bb.onclick=back;bb.disabled=!L.length;
 w.appendChild(bb);
 card.appendChild(w);
}
document.addEventListener('keydown',function(e){
 if(e.metaKey||e.ctrlKey||e.altKey||e.repeat)return;
 var tg=e.target;if(tg&&tg.closest&&tg.closest('.chips,input,textarea,select'))return;
 var L=list();
 if(e.key==='k'||e.key==='ArrowLeft'){back();return}
 if(ended||pos>=L.length)return;
 var d=L[pos];
 if(e.key==='j'||e.key==='ArrowRight'){skip(d);return}
 if(/^[1-9]$/.test(e.key)){var o=d.options[+e.key-1];if(o)pick(d,o)}
});
load();
if(/[?&]end=1\b/.test(location.search)){var n=list().length;ended=true;pos=n}
render();
})();
</script>
</body></html>
`
