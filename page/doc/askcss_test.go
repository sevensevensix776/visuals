package doc

import (
	"strings"
	"testing"

	"visuals/page/tokens"
)

// The ASK card CSS is built from house.json "house.ask": no card size is typed in Go.
func TestAskCSSFollowsHouseJSON(t *testing.T) {
	css := mdExtCSS + answerCSS
	if strings.Contains(css, "$(") {
		t.Fatal("unfilled placeholder in the ASK CSS")
	}
	ask := tokens.MustHouse().Ask
	// every house.ask value appears in the CSS (a key nothing reads is dead)
	for _, v := range ask {
		if strings.HasPrefix(v.Name, "$") {
			continue
		}
		if !strings.Contains(css, v.Value) {
			t.Errorf("%s=%s is not used by the ASK CSS", v.Name, v.Value)
		}
	}
	for _, want := range []string{
		".ask .q{font-size:21px;font-weight:600;letter-spacing:-.03em;line-height:1.2;margin-top:2px",
		"grid-template-columns:116px 1fr;gap:14px;padding:9px 0",
		"margin-left:-15px;border-radius:0 0 0 0", // Docket is square (Asif 2026-12-14 "let's be zero corners on docket")
	} {
		if !strings.Contains(css, want) {
			t.Errorf("default ASK CSS lost %q", want)
		}
	}
}

// Changing a house.ask key in an in-memory copy of house.json changes the page CSS; the default does not.
func TestAskCSSMovesWithSource(t *testing.T) {
	orig := append([]byte(nil), tokens.Source()...)
	base := askCSS(mdExtTemplate)
	for _, c := range []struct{ old, new, was, now string }{
		{`"--ask-question": "21px"`, `"--ask-question": "31px"`, ".ask .q{font-size:21px", ".ask .q{font-size:31px"},
		{`"--ask-row-pad": "9px"`, `"--ask-row-pad": "19px"`, "padding:9px 0", "padding:19px 0"},
		{`"--ask-next-radius": "0"`, `"--ask-next-radius": "18px"`, "border-radius:0 0 0 0", "border-radius:0 18px 18px 0"},
	} {
		if strings.Count(string(orig), c.old) != 1 {
			t.Fatalf("test setup: %q not found once in house.json", c.old)
		}
		restore := tokens.UseSource([]byte(strings.Replace(string(orig), c.old, c.new, 1)))
		got := askCSS(mdExtTemplate)
		restore()
		if !strings.Contains(base, c.was) || !strings.Contains(got, c.now) || strings.Contains(got, c.was) {
			t.Errorf("%s: page CSS did not follow (want %q, not %q)", c.old, c.now, c.was)
		}
	}
	if askCSS(mdExtTemplate) != base {
		t.Error("default ASK CSS is not stable")
	}
}
