package doc

// Cerebro-flavoured Markdown for `page md`. Each extension also reads as plain Markdown on GitHub.
//
//	:::tiles ... :::        one "value | label" per line, "{hot}" at the end marks a hot tile
//	:::more Title ... :::   an accordion row (details/summary) holding Markdown
//	:::timeline, :::hours, :::decisions   the spec section kinds of those names (mdblocks.go)
//	> [!ASK] / [!RISK] / [!DONE] / [!NOTE]   GitHub alerts become callouts
//	[[text|context]]        the same hover note `page render` makes
//	@org:Name  ENG-123      a Cerebro organization link and an Atlas ticket link
//	<!-- live: CMD -->VALUE<!-- /live · DATE -->   shows VALUE and "as of DATE"; CMD is never run
//	:::diagram ENGINE       a diagram drawn by Options.Diagram (diagram.go)
//	:::compare Title        before and after pictures and a clip (compare.go)
//	:::problems key=true    a numbered problem set or its answer key (problems.go)
//	:::any-other-name       a failure box "unknown block NAME" with the source
//
// The tiles, the accordion and the hover are the blocks `page render` draws (blocks.go); only the callout,
// the live note and the link tweaks below add CSS, and only on md pages.

import (
	"context"
	"html"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	mdFenceOpen = regexp.MustCompile(`^:::\s*(tiles|more|chart|table|query|filters|metrics|timeline|hours|decisions|diagram|compare|problems|tracker)\b\s*(.*)$`)
	mdFenceAny  = regexp.MustCompile(`^:::\s*\S`)
	// mdFenceName is a ':::' line that names a block. When mdFenceOpen does not know the name, the block is a failure box.
	mdFenceName = regexp.MustCompile(`^:::\s*([A-Za-z][\w-]*)`)
)

// mdFence reads a ':::' block that starts at lines[i]. ok is false when lines[i] opens none.
func mdFence(lines []string, i int) (kind, arg string, body []string, next int, ok bool) {
	m := mdFenceOpen.FindStringSubmatch(strings.TrimSpace(lines[i]))
	if m == nil {
		return "", "", nil, i, false
	}
	body, next = mdFenceBody(lines, i)
	return m[1], strings.TrimSpace(m[2]), body, next, true
}

// mdFenceBody reads the lines inside the ':::' block that opens at lines[i]; next is the line after its closer.
func mdFenceBody(lines []string, i int) (body []string, next int) {
	depth := 1
	j := i + 1
	for ; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j])
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") { // a fenced code block hides its ':::' lines
			f := t[:3]
			body = append(body, lines[j])
			for j++; j < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[j]), f); j++ {
				body = append(body, lines[j])
			}
			if j < len(lines) {
				body = append(body, lines[j])
			}
			continue
		}
		if t == ":::" {
			depth--
			if depth == 0 {
				return body, j + 1
			}
		} else if mdFenceAny.MatchString(t) {
			depth++
		}
		body = append(body, lines[j])
	}
	return body, j // an unclosed block runs to the end of the file
}

// mdTiles reads the inline lines of a :::tiles block.
func mdTiles(body []string) tilesBlock {
	var t tilesBlock
	for _, l := range body {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		hot := false
		if strings.HasSuffix(l, "{hot}") {
			hot = true
			l = strings.TrimSpace(strings.TrimSuffix(l, "{hot}"))
		}
		parts := strings.Split(l, "|")
		v, label, spark := parts[0], "", ""
		if len(parts) > 1 {
			label = strings.Join(parts[1:], "|")
		}
		if n := len(parts); n > 2 {
			if s, ok := strings.CutPrefix(strings.TrimSpace(parts[n-1]), "spark="); ok {
				spark, label = s, strings.Join(parts[1:n-1], "|")
			}
		}
		t.tiles = append(t.tiles, tile{value: strings.TrimSpace(v), label: mdInline(strings.TrimSpace(label)),
			spark: sparkSVG(parseNums(spark), false), hot: hot})
	}
	return t
}

var (
	mdAlertRe = regexp.MustCompile(`^\[!(ASK|RISK|DONE|NOTE)\]\s*$`)
	mdAskRe   = regexp.MustCompile(`^(?:[-*]\s+)?\*\*(What happened|Proposal|Risk|Next|Question|Who|When):?\*\*:?\s*(.*)$`)
	mdAskKeys = []string{"What happened", "Proposal", "Risk", "Next"}
	// mdOrderRe is the line "Order: <pin> <order-id>" in an ASK body. It makes the buttons cortana:// links into the app.
	mdOrderRe = regexp.MustCompile(`^(?:[-*]\s+)?Order:\s*([a-z0-9-]{1,40})\s+([A-Za-z0-9-]{1,80})$`)
)

// mdState is the per-render state: the ask counter, plus the doc's title and source path, which every decision
// button copies so a pasted reply says which doc and decision it answers (: "so we can copy and show
// which doc/decisions it's for"). A fresh one starts every document, so numbers never leak.
type mdState struct {
	asks     int
	doc, src string
	// dir is the doc's folder: data blocks read src= files relative to it.
	dir string
	// queries are the doc's :::query blocks by name (filled by the first mdBodyS call, which sees the whole doc);
	// ids are the anchors already given to charts and tables, so each one is unique.
	queries map[string]Query
	// cubes are the queries already embedded for the filter script; filtered is true once a filter block is drawn.
	cubes    map[string]bool
	filtered bool
	// daysCol is the column of the page's date-range filter ("" when it has none); compare=prior needs it.
	daysCol string
	// wide is the front matter "layout: wide" (a dashboard grid across the viewport); bar is true once a :::filters block is drawn.
	wide, bar bool
	ids       map[string]bool
	// print is Options.Print: every accordion is drawn open.
	print bool
	// sections counts the :::timeline, :::hours and :::decisions blocks drawn (their element ids); chips is true once
	// one of them has filter chips, which need their script.
	sections  int
	chips     bool
	decisions bool
	// diagram is Options.Diagram; diagrams counts the :::diagram blocks drawn with it.
	diagram  func(context.Context, string, string) (DiagramSVG, error)
	diagrams int
	// compared is true once a :::compare block is drawn (its style is in the page).
	compared bool
	// chipped is true once the status chip style is in the page.
	chipped bool
	// problems is true once a :::problems block is drawn (its style is in the page).
	problems bool
}

// mdPlainRe strips the inline marks for copied text: [[visible|context]] keeps visible, ** and ` go.
var mdPlainRe = regexp.MustCompile(`\[\[([^|\]]*)\|[^\]]*\]\]`)

func mdPlain(s string) string {
	s = mdPlainRe.ReplaceAllString(s, "$1")
	return strings.NewReplacer("**", "", "`", "").Replace(s)
}

// askCopyPrefix is what every reply copied from decision n starts with: a "Doc:" line naming the doc and its
// source file, then "Decision n (question): ", so the answer typed or copied after it is the last line.
// With no doc title or path it falls back to the bare "n " of the old replies.
func askCopyPrefix(st *mdState, n int, q string) string {
	num := strconv.Itoa(n)
	if st == nil || (st.doc == "" && st.src == "") {
		return num + " "
	}
	doc := st.doc
	if st.src != "" {
		if doc != "" {
			doc += " — "
		}
		doc += st.src
	}
	return "Doc: " + doc + "\nDecision " + num + " (" + mdPlain(q) + "): "
}

// mdAlert reads a GitHub alert quote (q = the quote lines without ">"). ok is false for a plain quote.
func mdAlert(q []string, st *mdState) (block, bool) {
	if len(q) == 0 {
		return nil, false
	}
	m := mdAlertRe.FindStringSubmatch(strings.TrimSpace(q[0]))
	if m == nil {
		return nil, false
	}
	kids, _ := mdParse(strings.Join(q[1:], "\n"), st)
	return alertBlock{kind: strings.ToLower(m[1]), body: q[1:], kids: kids}, true
}

// mdExtCSS is the only CSS `page md` adds to the shared stylesheet (callouts and the live note).
const mdExtTemplate = `.md .callout{background:var(--panel);border:1px solid var(--line);border-left:4px solid var(--accent);border-radius:0 var(--r-card) var(--r-card) 0;padding:12px 16px;display:flex;flex-direction:column;gap:8px}
.md .callout>p,.md .callout>ul{margin:0}
.callout .co-h{font-size:.75rem;font-weight:700;letter-spacing:.08em;text-transform:uppercase;color:var(--accent-ink)}
.callout.risk{border-left-color:var(--bad)}.callout.risk .co-h{color:var(--bad)}
.callout.done{border-left-color:var(--good)}.callout.done .co-h{color:var(--good)}
.callout.note{border-left-color:var(--muted)}.callout.note .co-h{color:var(--muted)}
.ask{border-top:$(--ask-top-rule) solid var(--fg);padding-top:$(--ask-pad-top);margin:0 0 $(--ask-below);display:grid;grid-template-columns:$(--ask-number-col) 1fr;column-gap:$(--ask-col-gap)}
.ask .n{font-size:$(--ask-number);font-weight:600;color:var(--accent-ink);line-height:.95;letter-spacing:$(--ask-number-tracking)}
.ask .k{font-size:$(--ask-kicker);line-height:1.4;font-weight:600;letter-spacing:$(--ask-kicker-tracking);text-transform:uppercase;color:var(--muted)}
.ask .meta{display:flex;justify-content:space-between;align-items:baseline;gap:$(--ask-meta-gap)}.ask .meta .k{color:var(--accent-ink);font-weight:700}
.ask .q{font-size:$(--ask-question);font-weight:600;letter-spacing:$(--ask-question-tracking);line-height:1.2;margin-top:$(--ask-question-top);color:var(--fg)}
.ask .rows{grid-column:2;margin-top:$(--ask-rows-top)}
.ask .r{display:grid;grid-template-columns:$(--ask-label-col) 1fr;gap:$(--ask-row-gap);padding:$(--ask-row-pad) 0;border-top:1px solid var(--line)}
.ask .r>.k{font-size:$(--ask-row-label);font-weight:700;letter-spacing:0;text-transform:none;color:var(--fg);padding-top:1px}
.ask .v ul{margin:0;padding-left:$(--ask-list-indent)}.ask .v li{margin:0 0 $(--ask-list-gap);line-height:1.5}.ask .v li:last-child{margin-bottom:0}
.ask .v{min-width:0;overflow-wrap:anywhere;font-size:$(--ask-value);line-height:1.55}
.ask .r.next{background:var(--panel);border-left:$(--ask-next-bar) solid var(--accent);padding-left:$(--ask-next-pad);margin-left:$(next-pull);border-radius:0 $(--ask-next-radius) $(--ask-next-radius) 0}
.ask .r.next .v{font-weight:500}
.ask .reply{grid-column:2;margin-top:$(--ask-reply-top);font-size:$(--ask-button);color:var(--muted)}
.ask .reply{display:flex;flex-wrap:wrap;gap:$(--ask-reply-gap);align-items:center}
.ask .rbtn{font:500 $(--ask-button)/1 inherit;font-family:inherit;padding:$(--ask-button-pad);border-radius:$(--ask-button-radius);border:1px solid var(--line);background:var(--panel);color:var(--fg);cursor:pointer}
.ask .rbtn:hover{border-color:var(--accent)}
.ask .rbtn.yes{background:var(--accent-fill,var(--accent));border-color:var(--accent-fill,var(--accent));color:#fff}
.ask .rbtn.done{opacity:.7}
.ask .chip{margin-top:$(--ask-chip-top);font-weight:600;font-size:$(--ask-button);line-height:1.3;font-family:inherit;background:var(--accent-fill,var(--accent));border-color:var(--accent-fill,var(--accent));color:#fff;border-radius:var(--r-card);padding:$(--ask-chip-pad)}
.ask .chip:hover{opacity:.9}
.ask .rhint{font-size:$(--ask-hint);color:var(--muted)}
@media(max-width:560px){.ask{grid-template-columns:$(--ask-m-number-col) 1fr;column-gap:$(--ask-m-col-gap)}.ask .n{font-size:$(--ask-m-number)}.ask .r{grid-template-columns:1fr;gap:$(--ask-m-row-gap)}}
.live{font-weight:600}.live small{font-weight:400;color:var(--muted);font-size:.75em;margin-left:6px}
@media print{.callout{border:1pt solid #000;border-left:4pt solid #000;background:#fff}.callout .co-h{color:#000}.ask{border-top-color:#000}.ask .n,.ask .k{color:#000}.ask .r.next{background:#fff;border-left-color:#000}.ask .chip{background:#fff;color:#000}.ask .rbtn{background:#fff;color:#000;border:1pt solid #000}.ask .rhint{display:none}}
`

// Links `page md` makes from @org:Name and ENG-123. The Atlas pattern comes from cerebro-stack
// packages/server/src/slack-endpoints.ts (https://cerebro.ai/atlas/ENG-N). The organization link is the
// network list page (cerebro-frontend NetworkRoutes.ORGANIZATION_LIST) with the same ?search= the contact list takes.
const (
	atlasTicketURL = "https://cerebro.ai/atlas/"
	orgSearchURL   = "https://cerebro.ai/network/organizations?search="
)

var (
	mdLiveRe = regexp.MustCompile(`(?s)<!--\s*live:.*?-->(.*?)<!--\s*/live\s*(?:[·-]\s*)?([0-9][0-9-]*)?\s*-->`)
	mdOrgRe  = regexp.MustCompile(`(^|[^\w])@org:(?:"([^"]+)"|([\p{L}\p{N}][\p{L}\p{N}._&'-]*))`)
	mdEngRe  = regexp.MustCompile(`(^|[^\w/\[.-])ENG-(\d+)\b`)
	mdHover  = regexp.MustCompile(`\[\[[^\[\]]*\|[^\[\]]*\]\]`)
)

// mdExtInline swaps the Cerebro inline forms for \x01N\x01 stash marks; mdUnstash puts the html back.
// codes holds the code-span marks (\x00N\x00) already cut from s, so a hover note can get its backticks back.
func mdExtInline(s string, codes []string, stash *[]string) string {
	put := func(h string) string {
		*stash = append(*stash, h)
		return "\x01" + strconv.Itoa(len(*stash)-1) + "\x01"
	}
	s = mdLiveRe.ReplaceAllStringFunc(s, func(m string) string {
		g := mdLiveRe.FindStringSubmatch(m)
		h := `<span class="live">` + html.EscapeString(strings.TrimSpace(g[1]))
		if g[2] != "" {
			h += `<small>as of ` + html.EscapeString(g[2]) + `</small>`
		}
		return put(h + `</span>`)
	})
	s = mdHover.ReplaceAllStringFunc(s, func(m string) string {
		for i, c := range codes { // codes[i] is the html of the span; rebuild the raw backticks from it
			m = strings.Replace(m, "\x00"+strconv.Itoa(i)+"\x00", "`"+html.UnescapeString(strings.TrimSuffix(strings.TrimPrefix(c, "<code>"), "</code>"))+"`", 1)
		}
		return put(string(inline(m)))
	})
	s = mdOrgRe.ReplaceAllStringFunc(s, func(m string) string {
		g := mdOrgRe.FindStringSubmatch(m)
		name, tail := g[2], ""
		if name == "" {
			name = strings.TrimRight(g[3], ".-'&")
			tail = g[3][len(name):]
		}
		return g[1] + put(`<a href="`+orgSearchURL+url.QueryEscape(name)+`" rel="noopener noreferrer">`+html.EscapeString(name)+`</a>`) + tail
	})
	var b strings.Builder
	last := 0
	for _, l := range mdEngRe.FindAllStringSubmatchIndex(s, -1) {
		if strings.HasPrefix(s[l[1]:], "](") { // the text of a Markdown link: leave it
			continue
		}
		id := "ENG-" + s[l[4]:l[5]]
		b.WriteString(s[last:l[3]])
		b.WriteString(put(`<a href="` + atlasTicketURL + id + `" rel="noopener noreferrer">` + id + `</a>`))
		last = l[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func mdUnstash(s string, stash []string) string {
	for i := len(stash) - 1; i >= 0; i-- {
		s = strings.Replace(s, "\x01"+strconv.Itoa(i)+"\x01", stash[i], 1)
	}
	return s
}

// tipScript is the hover-note script of `page render`, the same source (tipJS), closed on its own.
func tipScript() string { return tipJS + "})();" }

// mdReceipt reads a ```receipt fenced block: one 'label | value | note' line per row. A line that ends with {sum} is
// the total line. Label and note take inline Markdown.
func mdReceipt(body []string) receiptBlock {
	var r receiptBlock
	for _, l := range body {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		sum := false
		if strings.HasSuffix(l, "{sum}") {
			sum = true
			l = strings.TrimSpace(strings.TrimSuffix(l, "{sum}"))
		}
		parts := pipeFields(l, 3)
		row := receiptRow{label: mdInline(parts[0]), value: parts[1], sum: sum}
		if parts[2] != "" {
			row.note = mdInline(parts[2])
		}
		r = append(r, row)
	}
	return r
}

// srcDir is the folder of the doc at src ("" when the doc came from stdin or a test).
func srcDir(src string) string {
	if src == "" {
		return ""
	}
	return filepath.Dir(src)
}

// mdTilesData is a :::tiles src= block: the tiles come from the data file's "tiles" list (value, label, hot, detail,
// spark) and the row ends with the file's source and as-of line. The label takes no Markdown here.
func mdTilesData(kv map[string]string, st *mdState) block {
	d := loadData(st, kv, nil)
	if d.Err != "" {
		return tilesBlock{tiles: []tile{{value: "unknown", label: html.EscapeString(d.Err)}}, foot: asOfHTML(d)}
	}
	t := tilesBlock{foot: asOfHTML(d)}
	for _, x := range d.Tiles {
		tip := ""
		if x.Detail != "" {
			tip = `<span class="tipbody" hidden><span class="tp">` + html.EscapeString(x.Detail) + `</span></span>`
		}
		t.tiles = append(t.tiles, tile{value: x.Value, label: html.EscapeString(x.Label), spark: sparkSVG(x.Spark, false), tip: tip, hot: x.Hot})
	}
	return t
}
