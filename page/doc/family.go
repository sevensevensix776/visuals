package doc

import (
	"encoding/base64"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"visuals/page/tokens"
)

// House theme (brand "family"): a personal look. Cream paper, navy ink, rules and code; gold for the headline and
// heading full stops, rules and link underlines. Gold is never body text, so --accent (used as text and as a button
// fill) stays navy in light mode, and --gold carries the rules. Every colour lives in this block.
// famInk is the navy of the page: also the code-block ground. The palette lives in tokens/house.json ("house.family").
var famInk = tokens.MustHouse().Family.Light.Get("--fg")

// familyMarkPx is the rendered size of the house seal. familyMarkAlt is its alt text.
const (
	familyMarkPx  = 56
	familyMarkAlt = "House seal"
)

var familyCSS = tokens.MustHouse().FamilyCSS() +
	`.mark.seal{height:` + fmt.Sprint(familyMarkPx) + `px;width:auto}` +
	`@media(prefers-color-scheme:dark){:root:not([data-theme="light"]) .mark.seal{filter:brightness(0) invert(.93) sepia(.15)}}` +
	`h1 i.fs,h2 i.fs{font-style:normal;color:var(--gold)}` +
	`a{color:var(--fg);text-decoration:underline;text-decoration-color:var(--gold);text-underline-offset:3px;text-decoration-thickness:1px}` +
	`details[open]{border-color:var(--gold)}` +
	`.md blockquote,.md .callout{border-left-color:var(--gold)}` +
	`pre{background:` + famInk + `;color:#f4efdc;border-radius:var(--r-card)}pre code{background:none;color:#f4efdc}` +
	`.rcpt{border-top:1px solid var(--fg)}` +
	`.rcpt .rl i{border-bottom-color:rgba(7,35,87,.35)}` +
	`@media (prefers-color-scheme:dark){:root:not([data-theme=light]) .rcpt .rl i{border-bottom-color:rgba(250,247,236,.35)}}` +
	`:root[data-theme=dark] .rcpt .rl i{border-bottom-color:rgba(250,247,236,.35)}` +
	`.rcpt .rl.sum{border-top:1px solid var(--fg)}`

// headline puts the gold full stop on a family page heading. Other brands get the plain text.
func headline(brand, text string) template.HTML {
	if brand != "family" {
		return template.HTML(template.HTMLEscapeString(text))
	}
	t := strings.TrimRight(text, " ")
	t = strings.TrimSuffix(t, ".")
	return template.HTML(template.HTMLEscapeString(t) + `<i class="fs">.</i>`)
}

// familyMarkSource is the path of the house seal image, or "" when there is none. The image is yours and stays out of
// the repo. Search order: $PAGE_SEAL (PAGE_FAMILY_MARK and PAGE_FAMILY_SEAL still work), then ~/.config/page/seal.png.
// With no image the page shows a plain placeholder mark.
func familyMarkSource() string {
	for _, k := range []string{"PAGE_SEAL", "PAGE_FAMILY_MARK", "PAGE_FAMILY_SEAL"} {
		if p := os.Getenv(k); p != "" {
			return p
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		p := filepath.Join(home, ".config", "page", "seal.png")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// sealPlaceholder is the neutral mark used when no seal image is set: a navy ring with a gold dot.
const sealPlaceholder = `<svg class="mark seal" role="img" aria-label="` + familyMarkAlt + `" viewBox="0 0 56 56" width="56" height="56"><circle cx="28" cy="28" r="25" fill="none" stroke="currentColor" stroke-width="3"/><circle cx="28" cy="28" r="6" fill="#b8963e"/></svg>`

// familySealHTML returns the mark as a small inline PNG (a 256 px copy cached outside the repo), or the placeholder.
func familySealHTML() (template.HTML, error) {
	src := familyMarkSource()
	if src == "" {
		return sealPlaceholder, nil
	}
	if _, err := os.Stat(src); err != nil {
		return "", fmt.Errorf("family mark not found at %s: %w", src, err)
	}
	cacheDir, _ := os.UserCacheDir()
	small := filepath.Join(cacheDir, "page", "seal-256-"+filepath.Base(src)) // keyed by source file
	if st, err := os.Stat(small); err != nil || st.Size() == 0 {
		if err := os.MkdirAll(filepath.Dir(small), 0o755); err != nil {
			return "", err
		}
		if out, err := exec.Command("sips", "-Z", "256", src, "--out", small).CombinedOutput(); err != nil {
			return "", fmt.Errorf("sips: %v: %s", err, out)
		}
	}
	b, err := os.ReadFile(small)
	if err != nil {
		return "", err
	}
	return template.HTML(`<img class="mark seal" alt="` + familyMarkAlt + `" src="data:image/png;base64,` +
		base64.StdEncoding.EncodeToString(b) + `">`), nil
}
