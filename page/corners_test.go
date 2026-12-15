package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Docket is square (Asif 2026-12-13: "for docket let's do square"). Every corner goes through
// var(--r-card) or var(--r-control), both 0 in :root. This fails on a new fixed px corner in any CSS
// string in the Go source, so a later edit cannot quietly bring rounding back. 50% (dots, avatars),
// 0 and $(token) values are allowed.
func TestNoFixedCorners(t *testing.T) {
	decl := regexp.MustCompile("border-(?:top-|bottom-)?(?:left-|right-)?radius:([^;}\"`]*)")
	px := regexp.MustCompile(`[1-9][0-9.]*px`)
	found := 0
	err := filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != "." && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range decl.FindAllStringSubmatch(string(b), -1) {
			if px.MatchString(m[1]) {
				t.Errorf("%s: fixed corner %q; use var(--r-card) or var(--r-control)", p, m[0])
			}
			found++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// The scan must see the corners it guards, or a broken regex would pass silently.
	if found < 50 {
		t.Fatalf("scanned only %d corner declarations; the scan is broken", found)
	}
}
