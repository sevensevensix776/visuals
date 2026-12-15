package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"visuals/page/doc"
)

const fixtureRecord = `# Record
## Done
- 09:10 Shipped the thing. More detail here [[a|b]].
- 10:20 Fixed the other: with a colon.
## Next
- Wire the box
## Needs me
- Approve the spend. Pick: yes
- (done) old one. Pick: no
## Threads
- tangent A: open
- tangent B: done
`

func fixtureServed(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	t.Setenv("PAGE_SERVED", d)
	t.Setenv("PAGE_NO_THUMBS", "1") // never start node/Playwright in tests
	os.WriteFile(filepath.Join(d, "ship-2026-11-13-frontend-abc123.html"), []byte("<title>Ship it</title>"), 0o644)
	os.WriteFile(filepath.Join(d, "shot-one.png"), []byte("x"), 0o644)
	os.Mkdir(filepath.Join(d, "ship-2026-11-12-api-ff00"), 0o755)
	os.WriteFile(filepath.Join(d, "ship-2026-11-12-api-ff00", "index.html"), []byte("<title>Api</title>"), 0o644)
	os.Mkdir(filepath.Join(d, "ship-2026-11-12-api-ff00", "after"), 0o755)
	os.WriteFile(filepath.Join(d, "ship-2026-11-12-api-ff00", "after", "a.png"), []byte("x"), 0o644)
	return d
}

func TestTodayRendersRecordAndShots(t *testing.T) {
	d := fixtureServed(t)
	rec := filepath.Join(t.TempDir(), "rec.md")
	os.WriteFile(rec, []byte(fixtureRecord+"- saw shot-one.png\n"), 0o644)
	if err := cmdToday([]string{rec}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(d, "today.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(b)
	for _, want := range []string{"1 for you. 1 in flight. 2 done.", "Approve the spend", "Shots today", "shot-one", "Shipped the thing."} {
		if !strings.Contains(h, want) {
			t.Errorf("today.html missing %q", want)
		}
	}
	if strings.Contains(h, "old one") {
		t.Error("a (done...) Needs line must be dropped")
	}
	if _, err := os.Stat(filepath.Join(d, "index.html")); err != nil {
		t.Error("today must rebuild index.html")
	}
}

func TestTodayFailsWhenRecordNamesMissingShot(t *testing.T) {
	fixtureServed(t)
	rec := filepath.Join(t.TempDir(), "rec.md")
	os.WriteFile(rec, []byte(fixtureRecord+"- see gone.png\n"), 0o644)
	if err := cmdToday([]string{rec}); err == nil {
		t.Fatal("page check must reject a named shot that is not shown")
	}
}

func TestSectionAndSentenceHelpers(t *testing.T) {
	if got := recordSection(fixtureRecord, "Needs"); len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	if got := firstSentence("Fixed it: then more"); got != "Fixed it:" {
		t.Fatalf("got %q", got)
	}
	if got := mdSafe("[[a|b]]"); got != "[ [a|b] ]" {
		t.Fatalf("got %q", got)
	}
	long, _ := buildToday("## Done\n- 09:00 "+strings.Repeat("é", 200)+"\n", t.TempDir(), time.Now())
	if !strings.Contains(string(long), strings.Repeat("é", 150)+"…") {
		t.Fatal("head must cut at 150 characters, not bytes")
	}
}

func TestIndexGroupsByDayWithKindsAndShipSuffix(t *testing.T) {
	d := fixtureServed(t)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "index.html"))
	h := string(b)
	for _, want := range []string{
		"Friday Nov 13", "Thursday Nov 12", `<span class="k">Shipped</span>`,
		"Ship it · frontend-abc123.html", "Api · api-ff00",
		`src="ship-2026-11-12-api-ff00/after/a.png"`, // folder png is the thumbnail
	} {
		if !strings.Contains(h, want) {
			t.Errorf("index.html missing %q", want)
		}
	}
	if strings.Index(h, "Friday Nov 13") > strings.Index(h, "Thursday Nov 12") {
		t.Error("newest day must come first")
	}
}

func TestIndexUsesSharedStylesheet(t *testing.T) {
	d := fixtureServed(t)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "index.html"))
	css, _ := doc.CSSLinkedFonts()
	if !strings.Contains(string(b), css) {
		t.Error("index.html must embed the shared stylesheet")
	}
	if strings.Contains(string(b), "--card:") || !strings.Contains(string(b), `class="gcard"`) {
		t.Error("index.html still has its own inline CSS or lost the card class")
	}
}

// 2026-12-14: a Needs line with an install command in its heading made docket-today exit 1 every hour.
func TestTodayHeadingDropsPathsAndReadsBracketPick(t *testing.T) {
	q, pick := splitPick("Backup stopped: run on forge `sudo ~/forge-kit/proddump/install-proddump.sh` (pick: yes, today).")
	if got := headingText(q); got != "Backup stopped: run on forge" || pick != "yes, today" {
		t.Fatalf("heading %q pick %q", got, pick)
	}
	if got := headingText("Read /Users/alex/x.md (proof: cortana doctor)."); got != "Read" {
		t.Fatalf("got %q", got)
	}
}
