package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"visuals/page/doc"
)

// page preview NAME... makes a "next" copy of pages already on Docket, for review side by side with the live page
//. Each copy is the served page with the preview
// stylesheet and scripts (doc.NextPreviewTags) added, written to served/next-preview/<name with / as -->. Relative links and
// pictures get "../" so they still resolve. served/next-preview/index.html lists every copy: live and next, side by side at
// phone width, with links to open each full size. The live pages are only read.

var relURLRe = regexp.MustCompile(`(\s(?:src|href|poster)=")([^"]*)(")`)

// rebase points a relative URL one folder up; absolute, data, anchor and app links stay as they are.
func rebase(u string) string {
	if u == "" || strings.HasPrefix(u, "#") || strings.HasPrefix(u, "/") || strings.HasPrefix(u, "data:") || strings.Contains(u, ":") {
		return u
	}
	return "../" + u
}

// previewName is the copy's file name in served/next-preview; the home (index.html) becomes home.html, since next/index.html
// is the compare page.
func previewName(name string) string {
	if name == "index.html" {
		return "home.html"
	}
	return strings.ReplaceAll(name, "/", "--")
}

// previewPage returns the next copy of one served page.
func previewPage(page []byte, depth int) ([]byte, error) {
	s := string(page)
	hi := strings.LastIndex(s, "</head>")
	bi := strings.LastIndex(s, "</body>")
	if hi < 0 || bi < 0 || bi < hi {
		return nil, fmt.Errorf("no </head> and </body>")
	}
	// Only the body's links move; the head holds fonts and styles as data URIs.
	body := relURLRe.ReplaceAllStringFunc(s[hi:bi], func(m string) string {
		p := relURLRe.FindStringSubmatch(m)
		u := p[2]
		for i := 0; i < depth; i++ {
			u = rebase(u)
		}
		return p[1] + u + p[3]
	})
	tags := doc.NextPreviewTags()
	if strings.Contains(s, `id="dbar-script"`) {
		tags = "" // already built with PAGE_NEXT=1: a second copy would draw two bars
	}
	// Everything goes at the end of the body: the bar script needs document.body, and a style there still wins by order.
	return []byte(s[:hi] + body + tags + s[bi:]), nil
}

func cmdPreview(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: page preview NAME... (paths inside the served dir, e.g. inbox.html docs/x.html)")
	}
	served := servedDir()
	// Not a dot folder (Cortana refuses dot paths, so the phone could not open it): skipServedName keeps it off the
	// live home, search, today and the bar sweeps.
	out := filepath.Join(served, previewDirName)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	type row = previewRow
	var rows []row
	for _, name := range args {
		if strings.Contains(name, "..") || filepath.IsAbs(name) {
			return fmt.Errorf("%s: give a path inside the served dir", name)
		}
		raw, err := os.ReadFile(filepath.Join(served, name))
		if err != nil {
			return err
		}
		// A page in served/docs/x.html sits one folder deeper than served/next-preview/docs--x.html would make it: its
		// relative links resolve from docs/, so they need its own folder prefix, not a "../" per level.
		dir := filepath.Dir(name)
		page := raw
		if dir != "." {
			page = []byte(relURLRe.ReplaceAllStringFunc(string(raw), func(m string) string {
				p := relURLRe.FindStringSubmatch(m)
				if rebase(p[2]) == p[2] {
					return m
				}
				return p[1] + filepath.ToSlash(filepath.Join(dir, p[2])) + p[3]
			}))
		}
		next, err := previewPage(page, 1)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		// The copy names its live page, so the compare page never has to reverse "--" (docs/a--b.html is legal).
		if i := strings.LastIndex(string(next), "</head>"); i >= 0 {
			next = []byte(string(next[:i]) + previewOfMeta(name) + string(next[i:]))
		}
		pn := previewName(name)
		tmp := filepath.Join(out, "."+pn+".tmp")
		if err := os.WriteFile(tmp, next, 0o644); err != nil {
			return err
		}
		if err := os.Rename(tmp, filepath.Join(out, pn)); err != nil {
			return err
		}
		title := name
		if m := regexp.MustCompile(`<title>([^<]*)</title>`).FindSubmatch(raw); m != nil {
			title = html.UnescapeString(string(m[1]))
		}
		rows = append(rows, row{name, title, pn})
		fmt.Printf("next-preview/%s\n", pn)
	}
	// The compare page lists every copy in next-preview, not only this run's: a later run must not drop the earlier pages.
	rows = previewRows(served, out, rows)
	css, err := doc.CSS()
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Docket next</title><style>` + css + `
.cmp{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:16px}.cmp figure{margin:0}.cmp figcaption{font-size:.75rem;letter-spacing:.08em;text-transform:uppercase;color:var(--muted);font-weight:600;margin-bottom:6px}
.cmp iframe{width:390px;max-width:100%;height:760px;border:1px solid var(--line);border-radius:var(--r-card);background:var(--bg)}
.cmprow{display:flex;flex-direction:column;gap:10px;padding-bottom:28px;border-bottom:1px solid var(--line)}
.cmprow nav{display:flex;gap:16px;flex-wrap:wrap;font-size:.9rem}
@media (max-width:640px){.cmp{grid-template-columns:1fr}}
</style></head><body><div class="wrap"><header style="display:flex;flex-direction:column;gap:14px"><div class="top"><div class="eyebrow">Docket · preview build</div></div><h1>Live and next</h1><p class="lede">Each page twice at phone width: left as it is live today, right with the changes under review. Open either full size from the links. Nothing here changes a live page.</p></header>`)
	for _, r := range rows {
		live, next := "../"+r.name, r.next
		fmt.Fprintf(&b, `<section class="cmprow"><h2>%s</h2><nav><a href="%s">Live, full size</a><a href="%s">Next, full size</a></nav><div class="cmp"><figure><figcaption>Live</figcaption><iframe loading="lazy" src="%s" title="live %s"></iframe></figure><figure><figcaption>Next</figcaption><iframe loading="lazy" src="%s" title="next %s"></iframe></figure></div></section>`,
			html.EscapeString(r.title), html.EscapeString(live), html.EscapeString(next), html.EscapeString(live), html.EscapeString(r.title), html.EscapeString(next), html.EscapeString(r.title))
	}
	b.WriteString(`</div></body></html>`)
	if err := os.WriteFile(filepath.Join(out, "index.html"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("next-preview/index.html: %d page(s)\n", len(rows))
	removeOldPreviewDir(served)
	return nil
}

// previewRow is one page on the compare page: its served name, its title and its copy's name in next-preview.
type previewRow struct{ name, title, next string }

// previewRows returns this run's rows, then every older copy still in next-preview whose live page exists, sorted by name.
// Each copy names its live page in a docket-preview-of meta; a copy without one (a standalone prototype) or whose
// live page is gone is left off.
func previewRows(served, out string, fresh []previewRow) []previewRow {
	have := map[string]bool{}
	for _, r := range fresh {
		have[r.next] = true
	}
	ents, _ := os.ReadDir(out)
	var old []previewRow
	for _, e := range ents {
		pn := e.Name()
		if e.IsDir() || pn == "index.html" || strings.HasPrefix(pn, ".") || !strings.HasSuffix(pn, ".html") || have[pn] {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(out, pn))
		if err != nil {
			continue
		}
		m := previewOfRe.FindSubmatch(raw)
		if m == nil {
			continue // not a page preview copy (a standalone prototype such as decide-deck.html)
		}
		name := html.UnescapeString(string(m[1]))
		if _, err := os.Stat(filepath.Join(served, name)); err != nil {
			continue
		}
		title := name
		if m := regexp.MustCompile(`<title>([^<]*)</title>`).FindSubmatch(raw); m != nil {
			title = html.UnescapeString(string(m[1]))
		}
		old = append(old, previewRow{name, title, pn})
	}
	sort.Slice(old, func(i, j int) bool { return old[i].name < old[j].name })
	return append(fresh, old...)
}

var previewOfRe = regexp.MustCompile(`<meta name="docket-preview-of" content="([^"]*)">`)

// previewOfMeta marks a preview copy with the served path of its live page.
func previewOfMeta(name string) string {
	return `<meta name="docket-preview-of" content="` + html.EscapeString(name) + `">`
}

// removeOldPreviewDir deletes the old served/.next folder (previews moved to next-preview/, which Cortana can serve).
// It runs after the new folder is written, so a failed run never leaves the reader with no preview at all.
func removeOldPreviewDir(served string) {
	old := filepath.Join(served, oldPreviewDirName)
	if _, err := os.Stat(old); err != nil {
		return
	}
	if err := os.RemoveAll(old); err != nil {
		fmt.Fprintf(os.Stderr, "page: could not remove old %s: %v\n", old, err)
		return
	}
	fmt.Printf("removed old %s (previews now live in %s/)\n", oldPreviewDirName, previewDirName)
}
