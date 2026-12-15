package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Full-text search preview (PAGE_NEXT=1): an inverted index in served/.ft/, split into shards by the first
// ftKeyLen characters of a word. The folder starts with a dot on purpose: the installed old page binary lists
// every non-dot folder on the live home. Each shard is {"b":TOKEN,"w":{word:[ids]}}; an id is the position of the
// page in search.json's pages array, and search.json carries the same TOKEN as "ft". The bar skips full text when
// the two tokens differ. The bar's key code (docketbar.go, ftKey) must match ftKey here.

const (
	ftDir      = ".ft"
	ftKeyLen   = 2
	ftMinWord  = 3
	ftMaxWord  = 30
	ftTextCap  = 200 << 10 // bytes of visible text kept per page
	ftReadCap  = 16 << 20  // bytes read from one page file
	ftTokenFmt = "20060102T150405"
)

var ftStop = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`the and for with from that this your into about what when are was not but has have how its our out all new per via
	you they them their there then than these those which who whom whose will would could should can may might must been being were had does did
	done get got any some each every both more most much many such only own same other another also just very too one two over under after before
	again once here where why while during because between through against above below off out his her him she its itself ours yours theirs
	let lets use used using like want need see make made say said says now still even yet nor`) {
		m[w] = true
	}
	return m
}()

// ftWords returns the distinct index words of text, sorted: lowercased runs of letters and digits, 3 to 30 characters, no stop words.
func ftWords(text string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(b []rune) {
		n := len(b)
		if n < ftMinWord || n > ftMaxWord {
			return
		}
		w := strings.ToLower(string(b))
		if ftStop[w] || seen[w] {
			return
		}
		seen[w] = true
		out = append(out, w)
	}
	var cur []rune
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			cur = append(cur, r)
			continue
		}
		add(cur)
		cur = cur[:0]
	}
	add(cur)
	sort.Strings(out)
	return out
}

// ftKey is the shard name of a word: its first ftKeyLen characters; anything but a-z and 0-9 becomes _hex_.
func ftKey(w string) string {
	var b strings.Builder
	n := 0
	for _, r := range w {
		if n == ftKeyLen {
			break
		}
		n++
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			fmt.Fprintf(&b, "_%x_", r)
		}
	}
	return b.String()
}

// ftPageText returns the visible text of one served page, capped. "" when the file is not a readable .html.
func ftPageText(served, rel string) string {
	if !strings.HasSuffix(rel, ".html") {
		return ""
	}
	f, err := os.Open(filepath.Join(served, filepath.FromSlash(rel)))
	if err != nil {
		return ""
	}
	defer f.Close()
	raw, _ := io.ReadAll(io.LimitReader(f, ftReadCap))
	txt := plainText(strings.ToValidUTF8(string(raw), ""))
	if len(txt) > ftTextCap {
		txt = txt[:ftTextCap]
		for len(txt) > 0 && !utf8.ValidString(txt) {
			txt = txt[:len(txt)-1]
		}
	}
	return txt
}

type ftShard struct {
	B string             `json:"b"`
	W map[string][]int32 `json:"w"`
}

// writeFullText rebuilds served/.ft/ for the pages of idx (ids are positions in idx.Pages). It returns the file count and total bytes.
func writeFullText(served string, idx *searchIndex) (files int, bytes int64, err error) {
	shards := map[string]map[string][]int32{}
	pages := ftPages{}
	cache := loadFtTextCache(served)
	seen := map[string]bool{}
	for id, p := range idx.Pages {
		seen[p.U] = true
		// the title counts too: a title word the excerpt cut is still a hit
		for _, w := range mergeWords(p.T, cache.words(served, p.U)) {
			k := ftKey(w)
			if shards[k] == nil {
				shards[k] = map[string][]int32{}
			}
			shards[k][w] = append(shards[k][w], int32(id))
			if n := len(pages[fmt.Sprint(id)]); n == 0 || pages[fmt.Sprint(id)][n-1] != k {
				pages[fmt.Sprint(id)] = append(pages[fmt.Sprint(id)], k)
			}
		}
	}
	dir := filepath.Join(served, ftDir)
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	// Same words as the last build: keep its token and its shards, write nothing (speed hunt 2026-12-15).
	sum := ftContentSum(shards, pages)
	if cache.reuse(sum, dir) {
		idx.FT = cache.Token
		cache.save(seen)
		return 0, 0, nil
	}
	cache.Sum, cache.Token = sum, idx.FT
	cache.dirty = true
	keep := map[string]bool{}
	for k, w := range shards {
		data, merr := json.Marshal(ftShard{B: idx.FT, W: w})
		if merr != nil {
			return files, bytes, merr
		}
		if err = writeIfChanged(filepath.Join(dir, k+".json"), data); err != nil {
			return
		}
		keep[k+".json"] = true
		files++
		bytes += int64(len(data))
	}
	if err = writeFtPages(dir, pages); err != nil {
		return
	}
	cache.save(seen)
	keep[ftPagesFile] = true
	if ents, rerr := os.ReadDir(dir); rerr == nil {
		for _, e := range ents {
			if !keep[e.Name()] {
				os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
	return
}

const ftPagesFile = "_pages.json"

// ftPages is served/.ft/_pages.json: page id -> the shard keys the page has words in. A republish reads it to
// find the shards that may still hold the page's old words. The bar never fetches it.
type ftPages map[string][]string

func readFtPages(dir string) ftPages {
	m := ftPages{}
	if raw, err := os.ReadFile(filepath.Join(dir, ftPagesFile)); err == nil {
		if json.Unmarshal(raw, &m) != nil || m == nil {
			m = ftPages{}
		}
	}
	return m
}

func writeFtPages(dir string, m ftPages) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return writeIfChanged(filepath.Join(dir, ftPagesFile), data)
}

// updateFullText puts one page (its id in search.json) into the shards and takes the id out of every shard
// where the page no longer has the word. It does nothing when .ft does not exist (the index was never built
// with PAGE_NEXT=1). The id never moves, because addToSearch keeps a page's slot when .ft is in use.
// The shards to clean come from _pages.json; when it has no entry for the id (an index built before the file
// existed) every shard is cleaned once.
func updateFullText(served, token, rel string, id int, title string) error {
	dir := filepath.Join(served, ftDir)
	if !isDir(dir) || token == "" {
		return nil
	}
	by := map[string]map[string]bool{}
	for _, w := range ftWords(title + " " + ftPageText(served, rel)) {
		k := ftKey(w)
		if by[k] == nil {
			by[k] = map[string]bool{}
		}
		by[k][w] = true
	}
	pages := readFtPages(dir)
	sid := fmt.Sprint(id)
	touch := map[string]bool{}
	for k := range by {
		touch[k] = true
	}
	if old, ok := pages[sid]; ok {
		for _, k := range old {
			touch[k] = true
		}
	} else if ents, err := os.ReadDir(dir); err == nil {
		for _, e := range ents {
			if n := e.Name(); strings.HasSuffix(n, ".json") && !strings.HasPrefix(n, "_") {
				touch[strings.TrimSuffix(n, ".json")] = true
			}
		}
	}
	for k := range touch {
		path := filepath.Join(dir, k+".json")
		sh := ftShard{B: token, W: map[string][]int32{}}
		if raw, err := os.ReadFile(path); err == nil {
			var old ftShard
			if json.Unmarshal(raw, &old) == nil && old.B == token && old.W != nil {
				sh = old
			}
		}
		changed := false
		for w, ids := range sh.W {
			if i := sort.Search(len(ids), func(i int) bool { return ids[i] >= int32(id) }); i < len(ids) && ids[i] == int32(id) && !by[k][w] {
				if len(ids) == 1 {
					delete(sh.W, w)
				} else {
					sh.W[w] = append(ids[:i:i], ids[i+1:]...)
				}
				changed = true
			}
		}
		for w := range by[k] {
			ids := sh.W[w]
			i := sort.Search(len(ids), func(i int) bool { return ids[i] >= int32(id) })
			if i < len(ids) && ids[i] == int32(id) {
				continue
			}
			ids = append(ids, 0)
			copy(ids[i+1:], ids[i:])
			ids[i] = int32(id)
			sh.W[w] = ids
			changed = true
		}
		if !changed {
			if _, err := os.Stat(path); err == nil {
				continue
			}
		}
		data, err := json.Marshal(sh)
		if err != nil {
			return err
		}
		if err := writeAtomic(path, data); err != nil {
			return err
		}
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pages[sid] = keys
	return writeFtPages(dir, pages)
}
