package main

// `page today` and `page index`: ports of the catch-up skill's today.py and index_pages.py
//.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"visuals/page/doc"
)

// servedDir is where Docket serves from. PAGE_SERVED overrides it (tests).
func servedDir() string {
	if v := os.Getenv("PAGE_SERVED"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library/Application Support/page/served")
}

// recordSection returns the "- " lines of the first "## <name>..." section, as the Python regex did.
func recordSection(text, name string) []string {
	lines := strings.Split(text, "\n")
	var out []string
	in := false
	for i, l := range lines {
		if !in {
			// the header line must end with a newline, as in `[^\n]*\n`
			if strings.HasPrefix(l, "## "+name) && i < len(lines)-1 {
				in = true
			}
			continue
		}
		if strings.HasPrefix(l, "## ") {
			break
		}
		if strings.HasPrefix(l, "- ") {
			out = append(out, strings.TrimSpace(l[2:]))
		}
	}
	return out
}

func mdSafe(s string) string {
	return strings.NewReplacer("[[", "[ [", "]]", "] ]").Replace(s)
}

// firstSentence cuts at the first whitespace that follows . : or ; (Python: re.split(r"(?<=[.:;])\s", s, 1)[0]).
func firstSentence(s string) string {
	r := []rune(s)
	for i := 1; i < len(r); i++ {
		if unicode.IsSpace(r[i]) && strings.ContainsRune(".:;", r[i-1]) {
			return string(r[:i])
		}
	}
	return s
}

var (
	pickMark = regexp.MustCompile(`(?i)\(?\bpick:`)
	// what `page check` rejects in a heading: a code span or bare token holding a path, and a "(proof: ...)" tail
	headingNoise = regexp.MustCompile("(?i)`[^`]*/[^`]*`|(?:~|/(?:Users|private|tmp|var|opt|etc|home|Library|Volumes))/[^\\s)]+|\\((?:proof|verify|evidence)\\s*:[^)]*\\)")
)

// splitPick splits a Needs line into the ask and my pick: "Ask. Pick: yes" or "Ask (pick: yes, today)."
func splitPick(n string) (q, pick string) {
	at := pickMark.FindStringIndex(n)
	if at == nil {
		return strings.TrimSpace(n), ""
	}
	pick = strings.TrimSpace(n[at[1]:])
	if n[at[0]] == '(' {
		pick = strings.TrimSuffix(strings.TrimRight(pick, "."), ")")
	}
	return strings.TrimSpace(n[:at[0]]), pick
}

// headingText is the ask as a decision heading. The full line, commands and paths included, stays under it.
func headingText(q string) string {
	h := strings.Join(strings.Fields(headingNoise.ReplaceAllString(q, "")), " ")
	if h = strings.TrimRight(h, " .:;,"); h == "" {
		return "An open ask, written out below"
	}
	return h
}

type shotFile struct {
	mt  time.Time
	rel string
}

var timeLead = regexp.MustCompile(`^(\d{1,2}:\d{2})\s+(.*)`)
var namedShot = regexp.MustCompile(`[\w.-]+\.(?:png|jpg|mp4)`)

func sortShots(s []shotFile) {
	sort.Slice(s, func(i, j int) bool {
		if !s[i].mt.Equal(s[j].mt) {
			return s[i].mt.After(s[j].mt)
		}
		return s[i].rel > s[j].rel
	})
}

// buildToday returns the day page spec JSON. now and served are parameters so tests can fix them.
func buildToday(text, served string, now time.Time) ([]byte, error) {
	today := now.Format("2006-01-02")
	done := recordSection(text, "Done")
	nxt := recordSection(text, "Next")
	var needs []string
	for _, n := range recordSection(text, "Needs") {
		if !strings.HasPrefix(n, "(done") {
			needs = append(needs, n)
		}
	}
	threads := recordSection(text, "Threads")

	var rows [][]string
	var details [][]string
	for i := len(done) - 1; i >= 0; i-- { // newest first
		d := done[i]
		t, body := "", d
		if m := timeLead.FindStringSubmatch(d); m != nil {
			t, body = m[1], m[2]
		}
		head := []rune(firstSentence(body))
		cut := string(head)
		if len(head) > 150 {
			cut = string(head[:150]) + "…"
		}
		rows = append(rows, []string{t, mdSafe(cut)})
		details = append(details, []string{mdSafe(body)})
	}

	var decisions []map[string]any
	for _, n := range needs {
		q, pick := splitPick(n)
		if pick == "" {
			pick = "your call"
		}
		decisions = append(decisions, map[string]any{
			"title": mdSafe(headingText(q)), "pick": mdSafe(pick), "state": "open", "why": []string{mdSafe(q)},
			// The page mirrors the record's line as written; naming the record file gives the evidence rule its real item.
			"example": []string{"From `personal-ai/" + now.Format("2006-01-02") + ".md`, Needs section."},
		})
	}

	ents, err := os.ReadDir(served)
	if err != nil {
		return nil, err
	}
	type pg struct {
		name string
		mt   time.Time
		dir  bool
	}
	var pgs []pg
	for _, e := range ents {
		f := e.Name()
		if skipServedName(f) || f == "today.html" {
			continue
		}
		fi, err := os.Stat(filepath.Join(served, f))
		if err != nil || fi.ModTime().Format("2006-01-02") != today {
			continue
		}
		pgs = append(pgs, pg{f, fi.ModTime(), fi.IsDir()})
	}
	sort.SliceStable(pgs, func(i, j int) bool { return pgs[i].mt.After(pgs[j].mt) })
	var pages []string
	for _, p := range pgs {
		url := docketHost() + p.name
		if p.dir {
			url += "/"
		}
		pages = append(pages, fmt.Sprintf("`%s` [%s](%s)", p.mt.Format("15:04"), p.name, url))
	}

	// Screenshots and clips from today, inline. Mirrors the Python walk exactly: hidden dirs are walked and
	// only a file NAME containing "thumb" is skipped.
	var shots []shotFile
	filepath.WalkDir(served, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".thumbs" || (d.Name() == previewDirName && filepath.Dir(p) == served) { // the gallery's page thumbnails are not shots of the day
				return filepath.SkipDir
			}
			return nil
		}
		fn := d.Name()
		l := strings.ToLower(fn)
		if !(strings.HasSuffix(l, ".png") || strings.HasSuffix(l, ".jpg") || strings.HasSuffix(l, ".mp4")) || strings.Contains(fn, "thumb") {
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.ModTime().Format("2006-01-02") != today {
			return nil
		}
		rel, _ := filepath.Rel(served, p)
		shots = append(shots, shotFile{fi.ModTime(), rel})
		return nil
	})
	sortShots(shots)
	named := map[string]bool{}
	for _, m := range namedShot.FindAllString(text, -1) {
		named[m] = true
	}
	var pick []shotFile
	have := map[string]bool{}
	for _, s := range shots {
		b := filepath.Base(s.rel)
		if named[b] && !have[b] {
			pick = append(pick, s)
			have[b] = true
		}
	}
	for _, s := range shots {
		lim := 16
		if len(have) > lim {
			lim = len(have)
		}
		if len(pick) >= lim {
			break
		}
		if b := filepath.Base(s.rel); !have[b] {
			pick = append(pick, s)
			have[b] = true
		}
	}
	sortShots(pick)
	var shotItems []map[string]any
	for _, s := range pick {
		base := filepath.Base(s.rel)
		it := map[string]any{"title": strings.TrimSuffix(base, filepath.Ext(base)), "when": s.mt.Format("15:04"), "sub": filepath.Dir(s.rel)}
		if it["sub"] == "." {
			it["sub"] = ""
		}
		if strings.HasSuffix(s.rel, ".mp4") {
			it["clip"] = s.rel
		} else {
			it["after"] = s.rel
		}
		shotItems = append(shotItems, it)
	}

	openThreads := 0
	for _, t := range threads {
		if strings.HasSuffix(t, "open") {
			openThreads++
		}
	}
	mdAll := func(in []string) []string {
		o := make([]string, len(in))
		for i, s := range in {
			o[i] = mdSafe(s)
		}
		return o
	}
	var sections []map[string]any
	if len(decisions) > 0 {
		decisions[0]["open"] = true
		sections = append(sections, map[string]any{"heading": "Needs you", "note": "my pick is first", "kind": "decisions", "items": decisions})
	}
	if len(nxt) > 0 {
		sections = append(sections, map[string]any{"heading": "In flight", "kind": "list", "items": mdAll(nxt)})
	}
	if len(shotItems) > 0 {
		sections = append(sections, map[string]any{"heading": "Shots today", "note": fmt.Sprintf("%d of %d: every one the record names, then the newest", len(shotItems), len(shots)),
			"kind": "shots", "items": shotItems})
	}
	if len(rows) > 0 {
		sections = append(sections, map[string]any{"heading": "Done today", "note": "newest first; open a row for the full line",
			"kind": "table", "columns": []string{"Time", "What"}, "rows": rows, "row_details": details})
	}
	if len(threads) > 0 {
		sections = append(sections, map[string]any{"heading": "Threads", "kind": "list", "items": mdAll(threads)})
	}
	if len(pages) > 0 {
		sections = append(sections, map[string]any{"heading": "Pages made today", "kind": "list", "items": pages})
	}
	spec := map[string]any{
		"v":       1,
		"title":   "Today",
		"eyebrow": fmt.Sprintf("%s · updated %s", now.Format("Mon Jan 2"), now.Format("15:04")),
		"heading": fmt.Sprintf("%d for you. %d in flight. %d done.", len(decisions), len(nxt), len(done)),
		"lede":    "One page for the day. It is rebuilt every time the record changes; reload to see the latest.",
		"tiles": []map[string]any{
			{"value": fmt.Sprint(len(decisions)), "label": "need you", "hot": len(decisions) > 0},
			{"value": fmt.Sprint(len(nxt)), "label": "in flight"},
			{"value": fmt.Sprint(len(done)), "label": "done today"},
			{"value": fmt.Sprint(openThreads), "label": "open threads"},
		},
		"sections": sections,
	}
	return json.MarshalIndent(spec, "", " ")
}

// cmdToday renders the day record into served/today.html, then rebuilds the gallery.
func cmdToday(args []string) error {
	served := servedDir()
	// The record is a day file with Done / Next / Needs... / Threads sections. Pass it, or set $PAGE_TODAY_RECORD.
	rec := os.Getenv("PAGE_TODAY_RECORD")
	if len(args) > 1 {
		return fmt.Errorf("usage: page today [record.md]")
	}
	if len(args) == 1 {
		rec = args[0]
	}
	if rec == "" { // else the folder named in ~/.config/page/today-dir holds one <YYYY-MM-DD>.md per day
		home, _ := os.UserHomeDir()
		if b, err := os.ReadFile(filepath.Join(home, ".config", "page", "today-dir")); err == nil {
			rec = filepath.Join(strings.TrimSpace(string(b)), time.Now().Format("2006-01-02")+".md")
		}
	}
	if rec == "" {
		return fmt.Errorf("usage: page today <record.md> (or set PAGE_TODAY_RECORD)")
	}
	b, err := os.ReadFile(rec)
	if err != nil {
		return err
	}
	js, err := buildToday(string(b), served, time.Now())
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(served, ".today.json"), js, 0o644); err != nil {
		return err
	}
	s, err := doc.ParseSpec(js)
	if err != nil {
		return err
	}
	if errs := s.Check(); len(errs) > 0 {
		return fmt.Errorf("page check failed:\n  %s", strings.Join(errs, "\n  "))
	}
	html, err := doc.RenderSpec(s)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(served, "today.html"), html, 0o644); err != nil {
		return err
	}
	if _, err := buildIndex(served, os.Getenv("PAGE_NO_THUMBS") == ""); err != nil {
		fmt.Fprintln(os.Stderr, "page: index:", err)
	}
	fmt.Println(docketHost() + "today.html")
	return nil
}
