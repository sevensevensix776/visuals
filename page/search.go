package main

import (
	"encoding/json"
	"html"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"visuals/page/doc"
)

// search.json is the Docket search index: one entry per row the gallery lists.
// Contract (the search palette in the Docket bar reads it): {"v":1,"built":RFC3339,"pages":[{t,u,k,d,x}]}, newest first.

const (
	excerptMax   = 300
	excerptRead  = 256 << 10 // bytes read after the head's last </style>
	headScanMax  = 8 << 20   // how far to look for </style> (pages embed base64 fonts in the head)
	searchSchema = 1
)

type searchPage struct {
	T string `json:"t"`
	U string `json:"u"`
	K string `json:"k"`
	D string `json:"d"`
	X string `json:"x"`
}

type searchIndex struct {
	V     int          `json:"v"`
	Built string       `json:"built"`
	FT    string       `json:"ft,omitempty"` // token shared with every .ft shard; set only when full text was built
	Pages []searchPage `json:"pages"`
}

var skipTags = map[string]bool{"style": true, "script": true, "svg": true, "template": true, "head": true, "title": true}

var (
	tagNameRe = regexp.MustCompile(`^</?([a-zA-Z][a-zA-Z0-9-]*)`)
	hiddenRe  = regexp.MustCompile(`(?i)\shidden(\s|=|/|>|$)`)
	spaceRe   = regexp.MustCompile(`\s+`)
)

// plainText strips markup: it drops style, script, svg, template, head and any element with the hidden attribute
// (the popover bodies), unescapes entities and collapses whitespace.
func plainText(s string) string {
	var out strings.Builder
	skip := "" // tag name being skipped
	depth := 0 // nesting of that same tag name
	for i := 0; i < len(s); {
		lt := strings.IndexByte(s[i:], '<')
		if lt < 0 {
			if skip == "" {
				out.WriteString(s[i:])
			}
			break
		}
		if skip == "" {
			out.WriteString(s[i : i+lt])
		}
		i += lt
		var end int
		if strings.HasPrefix(s[i:], "<!--") {
			e := strings.Index(s[i:], "-->")
			if e < 0 {
				break
			}
			i += e + 3
			continue
		}
		end = strings.IndexByte(s[i:], '>')
		if end < 0 {
			break
		}
		tag := s[i : i+end+1]
		i += end + 1
		m := tagNameRe.FindStringSubmatch(tag)
		if m == nil {
			continue
		}
		name := strings.ToLower(m[1])
		closing := strings.HasPrefix(tag, "</")
		selfClose := strings.HasSuffix(tag, "/>")
		if skip != "" {
			if name == skip {
				if closing {
					depth--
					if depth == 0 {
						skip = ""
					}
				} else if !selfClose {
					depth++
				}
			}
			continue
		}
		if closing || selfClose {
			out.WriteByte(' ')
			continue
		}
		if skipTags[name] || hiddenRe.MatchString(tag) {
			if !isVoid(name) {
				skip, depth = name, 1
			}
			continue
		}
		out.WriteByte(' ')
	}
	return strings.TrimSpace(spaceRe.ReplaceAllString(html.UnescapeString(out.String()), " "))
}

func isVoid(n string) bool {
	switch n {
	case "br", "hr", "img", "input", "meta", "link", "area", "base", "col", "embed", "source", "track", "wbr":
		return true
	}
	return false
}

// cutWords cuts s to at most n runes, on a word boundary when one exists in the last third.
func cutWords(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	r = r[:n]
	for k := len(r) - 1; k > n*2/3; k-- {
		if unicode.IsSpace(r[k]) {
			r = r[:k]
			break
		}
	}
	return strings.TrimSpace(string(r))
}

// excerptOf reads path and returns the plain-text excerpt, without the title text. "" for anything unreadable.
func excerptOf(path, title string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	head, _ := io.ReadAll(io.LimitReader(f, headScanMax))
	raw := string(head)
	if i := strings.Index(raw, "</style>"); i >= 0 {
		raw = raw[i+len("</style>"):]
	}
	if len(raw) > excerptRead {
		raw = raw[:excerptRead]
	}
	txt := plainText(strings.ToValidUTF8(raw, ""))
	if t := strings.TrimSpace(title); t != "" {
		if i := strings.Index(txt, t); i >= 0 {
			txt = strings.TrimSpace(txt[:i] + " " + txt[i+len(t):])
		}
	}
	// a stray '<' left by a cut tag at the 256 KB edge
	return cutWords(spaceRe.ReplaceAllString(txt, " "), excerptMax)
}

// buildSearchIndex lists the rows newest first. Folder rows carry their title only.
func buildSearchIndex(served string, rows []*idxRow, now time.Time) searchIndex {
	sorted := append([]*idxRow(nil), rows...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].mt.After(sorted[j].mt) })
	idx := searchIndex{V: searchSchema, Built: now.In(pacific()).Format(time.RFC3339), Pages: []searchPage{}}
	for _, r := range sorted {
		x := ""
		if strings.HasSuffix(r.href, ".html") && !strings.HasSuffix(r.name, ".png") && !isDir(filepath.Join(served, r.name)) {
			x = excerptOf(filepath.Join(served, r.href), r.title)
		}
		idx.Pages = append(idx.Pages, searchPage{T: r.title, U: r.href, K: r.kind, D: r.mt.Format(time.RFC3339), X: x})
		// A folder row (docs/, morning/) stands for many pages the gallery never lists one by one: 360 docs sat
		// behind the single "docs/" row and search could not find them. List each page inside, two levels deep.
		if strings.HasSuffix(r.href, "/") && r.name != "next" && isDir(filepath.Join(served, r.name)) {
			idx.Pages = append(idx.Pages, folderPages(served, r.name)...)
		}
	}
	sort.SliceStable(idx.Pages, func(i, j int) bool { return idx.Pages[i].D > idx.Pages[j].D })
	return idx
}

var htmlTitleRe = regexp.MustCompile(`(?s)<title>(.*?)</title>`)

// folderPages lists the .html pages under served/name (at most two levels below it), newest first is left to the caller.
func folderPages(served, name string) []searchPage {
	var out []searchPage
	root := filepath.Join(served, name)
	kind := "Doc"
	if name != "docs" {
		kind = strings.ToUpper(name[:1]) + name[1:]
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(served, p)
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || strings.Count(rel, string(filepath.Separator)) > 2 {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".html") || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		out = append(out, filePage(p, filepath.ToSlash(rel), kind, fi.ModTime()))
		return nil
	})
	return out
}

func isDir(p string) bool { fi, err := os.Stat(p); return err == nil && fi.IsDir() }

func pacific() *time.Location {
	if loc, err := time.LoadLocation("America/Los_Angeles"); err == nil {
		return loc
	}
	return time.Local
}

// writeAtomic writes data to a temp file in the same dir, then renames it over path.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-"+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// writeSearchJSON writes served/search.json.
func writeSearchJSON(served string, rows []*idxRow, now time.Time) (int, error) {
	unlock, err := lockSearch(served)
	if err != nil {
		return 0, err
	}
	defer unlock()
	return writeSearchJSONLocked(served, rows, now)
}

// writeSearchJSONLocked is writeSearchJSON for a caller that already holds lockSearch.
func writeSearchJSONLocked(served string, rows []*idxRow, now time.Time) (int, error) {
	idx := buildSearchIndex(served, rows, now)
	if doc.Next() {
		idx.FT = now.In(pacific()).Format(ftTokenFmt)
		if _, _, err := writeFullText(served, &idx); err != nil {
			idx.FT = "" // no usable shards: the bar skips full text
		}
	}
	data, err := json.Marshal(idx)
	if err != nil {
		return 0, err
	}
	return len(idx.Pages), writeAtomic(filepath.Join(served, "search.json"), data)
}

// refreshSearch rewrites search.json from the served dir without touching index.html or thumbnails.
// `page md` calls it after a publish, so a new doc is searchable at once (2026-12-08: a doc published at 10:44
// stayed out of search until a later index rebuild).
func refreshSearch(served string) (int, error) {
	unlock, err := lockSearch(served)
	if err != nil {
		return 0, err
	}
	defer unlock()
	return refreshSearchLocked(served)
}

// refreshSearchLocked is refreshSearch for a caller that already holds lockSearch (the scan is under the lock too,
// so a doc published during the scan is not dropped by the write).
func refreshSearchLocked(served string) (int, error) {
	ents, err := os.ReadDir(served)
	if err != nil {
		return 0, err
	}
	var rows []*idxRow
	for _, e := range ents {
		if r := indexEntry(served, e.Name()); r != nil {
			rows = append(rows, r)
		}
	}
	return writeSearchJSONLocked(served, rows, time.Now())
}

// filePage is one served .html file as a search entry: its <title> (or file name), kind, mtime and excerpt.
func filePage(p, rel, kind string, mt time.Time) searchPage {
	title := strings.TrimSuffix(filepath.Base(p), ".html")
	if f, err := os.Open(p); err == nil {
		head, _ := io.ReadAll(io.LimitReader(f, 64<<10))
		f.Close()
		if m := htmlTitleRe.FindSubmatch(head); m != nil && strings.TrimSpace(string(m[1])) != "" {
			title = html.UnescapeString(strings.TrimSpace(string(m[1])))
		}
	}
	return searchPage{T: title, U: rel, K: kind, D: mt.Format(time.RFC3339), X: excerptOf(p, title)}
}

// addToSearch puts one published doc (rel, e.g. "docs/x.html") into search.json, replacing an older entry
// for the same page. It reads and rewrites the one file (milliseconds), where refreshSearch rescans the
// served dir (about 3 s). With no search.json yet it falls back to the full rescan.
func addToSearch(served, rel string) error {
	unlock, err := lockSearch(served)
	if err != nil {
		return err
	}
	defer unlock()
	raw, err := os.ReadFile(filepath.Join(served, "search.json"))
	if err != nil {
		_, err = refreshSearchLocked(served)
		return err
	}
	var idx searchIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		_, err = refreshSearchLocked(served)
		return err
	}
	p := filepath.Join(served, filepath.FromSlash(rel))
	fi, err := os.Stat(p)
	if err != nil {
		return err
	}
	kind := "Doc"
	if top := strings.SplitN(rel, "/", 2)[0]; top != "docs" && top != rel {
		kind = strings.ToUpper(top[:1]) + top[1:]
	}
	page := filePage(p, rel, kind, fi.ModTime())
	if idx.FT != "" && isDir(filepath.Join(served, ftDir)) {
		// Full text is built: ids are positions, so a page keeps its slot (or goes last) and nothing shifts.
		id := -1
		for i, sp := range idx.Pages {
			if sp.U == rel {
				id = i
				idx.Pages[i] = page
			}
		}
		if id < 0 {
			idx.Pages = append(idx.Pages, page)
			id = len(idx.Pages) - 1
		}
		if err := updateFullText(served, idx.FT, rel, id, page.T); err != nil {
			idx.FT = ""
		}
	} else {
		out := []searchPage{page}
		for _, sp := range idx.Pages {
			if sp.U != rel {
				out = append(out, sp)
			}
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].D > out[j].D })
		idx.Pages = out
		idx.FT = "" // positions moved: old shards no longer match
	}
	data, err := json.Marshal(idx)
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(served, "search.json"), data)
}
