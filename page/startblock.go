package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// The "Start here" block on the Read home.

type topicRule struct {
	topic string
	re    *regexp.Regexp
}

// Rules are checked in order; the first match wins. A word must start at a non-alphanumeric edge,
// so "tax" does not match "syntax" and "rex" does not match "regex".
var topicRules = []topicRule{
	{"Story", regexp.MustCompile(`(?:^|[^a-z0-9])(?:narratives|wrapped|story|week-)`)},
	{"Money", regexp.MustCompile(`(?:^|[^a-z0-9])(?:finance|abacus|receipt|tax|budget|money)`)},
	{"Family", regexp.MustCompile(`(?:^|[^a-z0-9])(?:family|school|kids|math|house)`)},
	{"Cortana", regexp.MustCompile(`(?:^|[^a-z0-9])(?:cortana|docket|dispatch|instinct|rex)`)},
}

var startTopics = []string{"Cerebro", "Cortana", "Money", "Family", "Story"}

// docTopic puts one doc under one topic. It is the one rule table behind the By topic groups.
func docTopic(name, title string) string {
	s := strings.ToLower(name + " " + title)
	for _, r := range topicRules {
		if r.re.MatchString(s) {
			return r.topic
		}
	}
	return "Cerebro"
}

type startDoc struct {
	T string `json:"t"`
	U string `json:"u"`
	B string `json:"b"`
	m time.Time
}

// startDocs lists the pages under served/docs, newest first.
func startDocs(served string) []startDoc {
	var out []startDoc
	for _, p := range folderPages(served, "docs") {
		t, err := time.Parse(time.RFC3339, p.D)
		if err != nil {
			continue
		}
		out = append(out, startDoc{T: p.T, U: p.U, m: t})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].m.After(out[j].m) })
	return out
}

// fillBlurb sets B from the page's docket-blurb meta; with none, B is the kind and the day.
func fillBlurb(served string, d *startDoc, loc *time.Location) {
	if raw, err := os.ReadFile(filepath.Join(served, filepath.FromSlash(d.U))); err == nil {
		s := strings.ToValidUTF8(string(raw), "")
		if r := []rune(s); len(r) > 4000 {
			s = string(r[:4000])
		}
		if m := blurbMetaRe.FindStringSubmatch(s); m != nil {
			d.B = strings.TrimSpace(unescapeRe.Replace(m[1]))
		}
	}
	if d.B == "" {
		d.B = "Doc · " + d.m.In(loc).Format("2006-01-02")
	}
}

// startHereHTML builds the block. "Not opened yet" is filled by startScript from the candidates in data-docs.
func startHereHTML(served string, loc *time.Location) string {
	docs := startDocs(served)
	groups := map[string][]*startDoc{}
	for i := range docs {
		d := &docs[i]
		tp := docTopic(strings.TrimSuffix(filepath.Base(d.U), ".html"), d.T)
		groups[tp] = append(groups[tp], d)
	}
	for _, t := range startTopics {
		for i, d := range groups[t] {
			if i < 8 {
				fillBlurb(served, d, loc)
			}
		}
	}
	for i := range docs[:min(40, len(docs))] {
		if docs[i].B == "" {
			fillBlurb(served, &docs[i], loc)
		}
	}
	js, _ := json.Marshal(docs[:min(40, len(docs))])
	var b strings.Builder
	b.WriteString(`<section class="nsec" id="nstart" aria-label="Start here"><h2>Start here</h2>`)
	b.WriteString(`<button type="button" class="nsfind" id="nsfind">Search docs</button><p class="nshint">⌘K searches every word</p>`)
	fmt.Fprintf(&b, `<div id="nsnew" data-docs="%s"><h3>Not opened yet</h3><div class="nsl"></div></div>`, html.EscapeString(string(js)))
	b.WriteString(`<div class="nstopics"><h3>By topic</h3>`)
	for _, t := range startTopics {
		g := groups[t]
		fmt.Fprintf(&b, `<details class="nstopic" data-topic="%s"><summary>%s <span class="nc">%d</span></summary>`, t, t, len(g))
		for i, d := range g {
			if i >= 8 {
				break
			}
			fmt.Fprintf(&b, `<a class="nsi" href="%s"><span class="nst">%s</span><span class="nsb">%s</span></a>`, pyEscape(d.U), pyEscape(d.T), pyEscape(d.B))
		}
		b.WriteString(`</details>`)
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

const startCSS = `
#nstart h3{font-size:.8rem;font-weight:600;color:var(--muted);margin:12px 0 4px}
#nstart .nshint{margin:4px 0 0;font-size:.8rem;color:var(--muted)}
#nstart .nsfind{display:block;width:100%;min-height:44px;background:none;border:1px solid var(--line);border-radius:var(--r-control);color:inherit;font:inherit;cursor:pointer;text-align:left;padding:0 12px}
#nstart .nsi{display:flex;flex-direction:column;justify-content:center;min-height:44px;padding:4px 2px;color:var(--fg);text-decoration:none;min-width:0}
#nstart .nsi:hover .nst{color:var(--accent)}
#nstart .nst{line-height:1.3;overflow-wrap:anywhere}
#nstart .nsb{font-size:.8rem;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
#nstart .nstopic>summary{cursor:pointer;min-height:44px;display:flex;align-items:center;gap:8px;border-top:1px solid var(--line)}
#nstart .nstopic .nc{color:var(--accent-ink)}
#nstart .nsnone{margin:4px 0;color:var(--muted);font-size:.9rem}
`

const startScript = `<script>(function(){var box=document.getElementById('nsnew'),f=document.getElementById('nsfind');
if(f)f.addEventListener('click',function(){var q=document.getElementById('nq');if(q){q.focus();q.scrollIntoView({block:'center'})}});
if(!box)return;var seen={},ok=true,docs=[];
try{seen=JSON.parse(localStorage.getItem('docket:seen')||'{}')||{}}catch(e){ok=false}
try{docs=JSON.parse(box.dataset.docs||'[]')}catch(e){}
var l=box.querySelector('.nsl'),n=0;
if(ok)docs.forEach(function(d){if(n>=5||seen[d.u])return;n++;var a=document.createElement('a');a.className='nsi';a.href=d.u;
 var t=document.createElement('span');t.className='nst';t.textContent=d.t;var b=document.createElement('span');b.className='nsb';b.textContent=d.b;a.appendChild(t);a.appendChild(b);l.appendChild(a)});
if(!n){var p=document.createElement('p');p.className='nsnone';p.textContent=ok?'You have opened every new doc':'Reading history is off in this browser';l.appendChild(p)}})()</script>`
