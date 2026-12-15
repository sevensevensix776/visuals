package main

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func ftSnapshot(t *testing.T, d string) map[string]string {
	t.Helper()
	m := map[string]string{}
	ents, _ := os.ReadDir(filepath.Join(d, ftDir))
	for _, e := range ents {
		m[e.Name()] = string(mustRead(t, filepath.Join(d, ftDir, e.Name())))
	}
	return m
}

// A warm rebuild (word cache hit, shards skipped) writes exactly what a cold one does, and a changed page still
// updates: the cache only skips work (speed hunt 2026-12-15).
func TestFullTextCacheMatchesColdBuild(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NEXT", "1")
	cache := filepath.Join(t.TempDir(), "ft.json")
	t.Setenv("PAGE_FT_CACHE", cache)
	page := filepath.Join(d, "deep.html")
	os.WriteFile(page, []byte(`<html><head><title>Deep doc</title></head><body><p>nightingale lark</p></body></html>`), 0o644)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	cold := ftSnapshot(t, d)
	if _, err := os.Stat(cache); err != nil {
		t.Fatalf("no word cache written: %v", err)
	}
	shard := filepath.Join(d, ftDir, ftKey("nightingale")+".json")
	before, _ := os.Stat(shard)
	time.Sleep(20 * time.Millisecond)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	warm := ftSnapshot(t, d)
	if len(warm) != len(cold) {
		t.Fatalf("warm has %d files, cold %d", len(warm), len(cold))
	}
	for k, v := range cold {
		if warm[k] != v {
			t.Fatalf("%s differs after a warm rebuild", k)
		}
	}
	if after, _ := os.Stat(shard); !after.ModTime().Equal(before.ModTime()) {
		t.Error("unchanged shard was rewritten")
	}
	// change the page: the new word appears, the dropped one goes
	time.Sleep(20 * time.Millisecond)
	os.WriteFile(page, []byte(`<html><head><title>Deep doc</title></head><body><p>nightingale wren</p></body></html>`), 0o644)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	if ids := readShard(t, d, "wren").W["wren"]; len(ids) != 1 {
		t.Errorf("new word not indexed: %v", ids)
	}
	if ids := readShard(t, d, "lark").W["lark"]; len(ids) != 0 {
		t.Errorf("dropped word still indexed: %v", ids)
	}
}

func TestMergeWordsEqualsFtWordsOfConcat(t *testing.T) {
	title, body := "Zebra apple the Mango", "apple banana mango kiwi"
	got := mergeWords(title, ftWords(body))
	want := ftWords(title + " " + body)
	if !sort.StringsAreSorted(got) || len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}
