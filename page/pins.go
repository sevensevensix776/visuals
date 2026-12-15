package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// A pin is one tile in the Dashboards strip at the top of the Docket home: a living page that updates,
// not a one-off report.
type pin struct {
	name, blurb, href string
	mt                time.Time
}

var (
	pinMetaRe   = regexp.MustCompile(`<meta name="docket-pin" content="dashboard">`)
	blurbMetaRe = regexp.MustCompile(`<meta name="docket-blurb" content="([^"]*)">`)
	unescapeRe  = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#34;", `"`, "&#39;", "'", "&#x27;", "'")
)

// knownPins are living pages whose generators do not write the front matter tag. A page that carries
// `pin: dashboard` pins itself and needs no row here. A row whose file is missing is skipped.
var knownPins = []pin{
	{name: "Today", blurb: "The day so far: ships, decisions, what ran.", href: "today.html"},
	{name: "Decisions", blurb: "Every ask and how it was answered.", href: "decisions.html"},
	{name: "Saves", blurb: "What the save flow caught and kept.", href: "saves.html"},
	{name: "Claude cache", blurb: "Prompt-cache hit rate and what misses cost.", href: "claude-cache.html"},
}

// latestPins are rolling pages: the newest file that matches the pattern.
var latestPins = []struct{ name, blurb, glob string }{
	{"Desk", "The desk: what needs you now.", "desk-20*.html"},
	{"Ships", "Everything shipped, with before and after.", "ships-20*.html"},
}

// pinnedDashboards returns the tiles, in order: self-pinned pages, then the known list, then the rolling pages.
func pinnedDashboards(served string, rows []*idxRow) []pin {
	var out []pin
	seen := map[string]bool{}
	add := func(p pin) {
		if !seen[p.href] {
			seen[p.href] = true
			out = append(out, p)
		}
	}
	var self []pin
	for _, r := range rows {
		if r.pin {
			mt := r.mt
			if fi, err := os.Stat(filepath.Join(served, r.href)); err == nil {
				mt = fi.ModTime() // a folder page: the time of its index.html, not of the folder
			}
			self = append(self, pin{name: r.title, blurb: r.blurb, href: r.href, mt: mt})
		}
	}
	sort.SliceStable(self, func(i, j int) bool { return self[i].name < self[j].name })
	for _, p := range self {
		add(p)
	}
	for _, p := range knownPins {
		if fi, err := os.Stat(filepath.Join(served, p.href)); err == nil {
			p.mt = fi.ModTime()
			add(p)
		}
	}
	for _, l := range latestPins {
		ms, _ := filepath.Glob(filepath.Join(served, l.glob))
		var best string
		var bestT time.Time
		for _, m := range ms {
			fi, err := os.Stat(m)
			if err == nil && !fi.IsDir() && !fi.ModTime().Before(bestT) {
				best, bestT = m, fi.ModTime()
			}
		}
		if best != "" {
			add(pin{name: l.name, blurb: l.blurb, href: filepath.Base(best), mt: bestT})
		}
	}
	return out
}

// pinStrip renders the tiles. "updated X ago" is redrawn from the file time when the page loads (data-t, in
// seconds); the text inside is the same value as of the build, for a reader without script.
func pinStrip(pins []pin, now time.Time) string {
	if len(pins) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="pins" aria-label="Dashboards"><h2>Dashboards</h2><div class="pin-grid">`)
	for _, p := range pins {
		fmt.Fprintf(&b, `<a class="pin" href="%s"><span class="pn">%s</span><span class="pb">%s</span><span class="pu" data-t="%d">updated %s</span></a>`,
			pyEscape(p.href), pyEscape(p.name), pyEscape(p.blurb), p.mt.Unix(), ago(now.Sub(p.mt)))
	}
	b.WriteString(`</div></section>` + pinScript + "\n")
	return b.String()
}

func ago(d time.Duration) string {
	switch {
	case d < 2*time.Minute:
		return "just now"
	case d < 90*time.Minute:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return fmt.Sprintf("%dd ago", int(d.Hours()/24))
}

const pinScript = `<script>(function(){function a(s){if(s<120)return"just now";var m=s/60;if(m<90)return Math.floor(m)+"m ago";var h=m/60;if(h<48)return Math.floor(h)+"h ago";return Math.floor(h/24)+"d ago"}
document.querySelectorAll(".pu[data-t]").forEach(function(e){e.textContent="updated "+a(Date.now()/1000-(+e.dataset.t))})})()</script>`

const pinCSS = `.pins{margin:18px 0 6px}.pins h2{margin:0 0 8px}
.pin-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(210px,1fr));gap:8px}
.pin{display:flex;flex-direction:column;gap:3px;padding:10px 12px;border:1px solid var(--line);border-radius:var(--r-card);background:var(--panel);color:var(--fg);text-decoration:none}
.pin:hover{border-color:var(--accent)}.pn{font-weight:600;font-size:.95rem}.pb{font-size:.8rem;color:var(--body);line-height:1.3}.pu{font-size:.72rem;color:var(--muted);margin-top:auto;padding-top:3px}
details.ships{margin:6px 0 4px}details.ships>summary{cursor:pointer;font-size:.85rem;color:var(--muted);padding:6px 0;list-style:none}
details.ships>summary::before{content:"\25B8  "}details.ships[open]>summary::before{content:"\25BE  "}
@media (max-width:480px){.pin-grid{grid-template-columns:1fr 1fr;gap:6px}.pin{padding:8px 10px}}`
