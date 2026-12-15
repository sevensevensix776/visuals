package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The full-text rebuild re-read all ~2,200 served pages and rewrote ~900 shards on every `page index` (speed hunt
// 2026-12-15: 7-12 s a run, ~2,300 runs a week, mostly Cortana's inbox-page). Two caches make an unchanged page free:
//   - ftTextCache keeps each page's word list keyed by path, size and mtime, and by this binary's own size and mtime,
//     so a new build (new word rules) starts cold. It lives in the user cache dir, never under served/ (not public).
//   - writeIfChanged skips a shard whose bytes are already on disk.
// Both only skip work; the output is byte-identical to a full rebuild (TestFullTextCacheMatchesColdBuild).

type ftCached struct {
	Size  int64    `json:"s"`
	MT    int64    `json:"m"`
	Words []string `json:"w"`
}

type ftTextCache struct {
	path    string
	Version string              `json:"v"`
	Sum     string              `json:"sum,omitempty"` // hash of the last written shards and pages
	Token   string              `json:"tok,omitempty"` // the token those shards carry
	Pages   map[string]ftCached `json:"p"`
	dirty   bool
}

func ftBinaryVersion() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	st, err := os.Stat(exe)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s|%d|%d", exe, st.Size(), st.ModTime().UnixNano())
}

// ftCachePath is the cache file for one served dir; tests point PAGE_FT_CACHE at a temp file.
func ftCachePath(served string) string {
	if p := os.Getenv("PAGE_FT_CACHE"); p != "" {
		return p
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	h := sha256.Sum256([]byte(served))
	return filepath.Join(dir, "page", "fulltext-"+hex.EncodeToString(h[:6])+".json")
}

func loadFtTextCache(served string) *ftTextCache {
	c := &ftTextCache{path: ftCachePath(served), Version: ftBinaryVersion(), Pages: map[string]ftCached{}}
	if c.path == "" || c.Version == "" {
		return c
	}
	if raw, err := os.ReadFile(c.path); err == nil {
		var old ftTextCache
		if json.Unmarshal(raw, &old) == nil && old.Version == c.Version && old.Pages != nil {
			c.Pages, c.Sum, c.Token = old.Pages, old.Sum, old.Token
		}
	}
	return c
}

// words returns the page's words (title excluded), from the cache when the file is unchanged.
func (c *ftTextCache) words(served, rel string) []string {
	st, err := os.Stat(filepath.Join(served, filepath.FromSlash(rel)))
	if err != nil {
		return ftWords(ftPageText(served, rel))
	}
	if e, ok := c.Pages[rel]; ok && e.Size == st.Size() && e.MT == st.ModTime().UnixNano() {
		return e.Words
	}
	w := ftWords(ftPageText(served, rel))
	c.Pages[rel] = ftCached{Size: st.Size(), MT: st.ModTime().UnixNano(), Words: w}
	c.dirty = true
	return w
}

// save keeps only the pages seen this run, so deleted pages leave the cache.
func (c *ftTextCache) save(seen map[string]bool) {
	if c.path == "" || c.Version == "" {
		return
	}
	for rel := range c.Pages {
		if !seen[rel] {
			delete(c.Pages, rel)
			c.dirty = true
		}
	}
	if !c.dirty {
		return
	}
	data, err := json.Marshal(c)
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(c.path), 0o755) == nil {
		_ = writeAtomic(c.path, data)
	}
}

// writeIfChanged writes data unless the file already holds exactly these bytes.
func writeIfChanged(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil && string(old) == string(data) {
		return nil
	}
	return writeAtomic(path, data)
}

// mergeWords is ftWords(title + " " + text) given ftWords(text): both are sorted and unique, so the union is too.
func mergeWords(title string, text []string) []string {
	tw := ftWords(title)
	if len(tw) == 0 {
		return text
	}
	out := make([]string, 0, len(tw)+len(text))
	i, j := 0, 0
	for i < len(tw) || j < len(text) {
		switch {
		case j == len(text) || (i < len(tw) && tw[i] < text[j]):
			out = append(out, tw[i])
			i++
		case i == len(tw) || text[j] < tw[i]:
			out = append(out, text[j])
			j++
		default:
			out = append(out, tw[i])
			i++
			j++
		}
	}
	return out
}

// ftContentSum hashes the shard words and the page map (both sorted by json.Marshal's map-key order).
func ftContentSum(shards map[string]map[string][]int32, pages ftPages) string {
	h := sha256.New()
	a, _ := json.Marshal(shards)
	b, _ := json.Marshal(pages)
	h.Write(a)
	h.Write([]byte{0})
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

// reuse reports whether the shards on disk are the ones this sum describes: the same sum, and a shard on disk
// still carries the saved token (another writer, such as updateFullText, would have moved it).
func (c *ftTextCache) reuse(sum, dir string) bool {
	if c.Sum == "" || c.Sum != sum || c.Token == "" {
		return false
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".json") || strings.HasPrefix(n, "_") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return false
		}
		var sh struct {
			B string `json:"b"`
		}
		return json.Unmarshal(raw, &sh) == nil && sh.B == c.Token
	}
	return false
}
