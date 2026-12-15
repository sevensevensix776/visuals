package doc

// Status chips and the :::tracker block.
//
//	| Job | State |
//	| daily-recap | {Done} |          a table cell holding only {Word} draws a pill; Word comes from a fixed list
//
//	:::tracker Open items
//	Pi gate | Held | Sam picks the model | SL
//	:::                                 columns item | state | next | owner; a count by state on top; owner as initials
//
// The colours follow Cerebro ui/StatusBadge: green, amber, grey, red. design-migration owns StatusBadge and will send its
// colour map; until then statusChipClass holds the four groups, so one edit here brings the map in.

import (
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// statusChipClass maps a chip word (lower case) to its colour class. The word list is closed: {Foo} stays plain text.
var statusChipClass = map[string]string{
	"done": "ok", "live": "ok", "working": "ok", "passed": "ok", "shipped": "ok", "decided": "ok",
	"held": "warn", "blocked": "warn", "waiting": "warn", "review": "warn", "needs me": "warn", "needs you": "warn",
	"idle": "idle", "parked": "idle", "draft": "idle", "open": "idle", "todo": "idle",
	"failed": "bad", "broken": "bad", "stopped": "bad",
}

var chipRe = regexp.MustCompile(`^\{([A-Za-z][A-Za-z ]*)\}$`)

// chipHTML returns the pill for a state word, or "" when the word is not on the list.
func chipHTML(word string) string {
	cls, ok := statusChipClass[strings.ToLower(strings.TrimSpace(word))]
	if !ok {
		return ""
	}
	return `<span class="chip-s ` + cls + `">` + html.EscapeString(strings.TrimSpace(word)) + `</span>`
}

// mdCellChip turns a table cell that is exactly {Word} into a pill; any other cell is returned as it came.
func mdCellChip(raw, rendered string) string {
	if m := chipRe.FindStringSubmatch(strings.TrimSpace(raw)); m != nil {
		if h := chipHTML(m[1]); h != "" {
			return h
		}
	}
	return rendered
}

// chipWordsLine lists the words for an error message.
func chipWordsLine() string {
	var w []string
	for k := range statusChipClass {
		w = append(w, k)
	}
	sort.Strings(w)
	return strings.Join(w, ", ")
}

const chipCSS = `<style>.md .chip-s{display:inline-block;font-size:.78rem;font-weight:600;line-height:1.3;padding:2px 10px;border-radius:var(--r-card);white-space:nowrap;background:color-mix(in srgb,var(--c) 15%,transparent);color:color-mix(in srgb,var(--c) 78%,var(--body))}
.md .chip-s.ok{--c:#16a34a}.md .chip-s.warn{--c:#d97706}.md .chip-s.idle{--c:#6b7280}.md .chip-s.bad{--c:#dc2626}
.md .own{display:inline-flex;align-items:center;justify-content:center;min-width:1.9rem;height:1.9rem;border-radius:var(--r-card);background:var(--soft);color:var(--accent-ink);font-size:.75rem;font-weight:700}</style>`

// initials: "Alex Doe" -> "AD", "AA" -> "AA", "manager" -> "M".
func initials(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if !strings.ContainsAny(s, " -") && s == strings.ToUpper(s) {
		return s
	}
	var out []rune
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '-' }) {
		out = append(out, []rune(strings.ToUpper(f))[0])
		if len(out) == 3 {
			break
		}
	}
	return string(out)
}

// trackerBlock is :::tracker Title with "item | state | next | owner" lines.
type trackerBlock struct {
	title string
	body  []string
}

// parseTracker returns the rows, or the reasons it cannot (a short row, a state not on the list).
func parseTracker(body []string) (rows [][4]string, errs []string) {
	for _, l := range body {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		p := splitRow(l)
		if len(p) < 2 {
			errs = append(errs, "line needs item | state | next | owner: "+l)
			continue
		}
		var r [4]string
		copy(r[:], p)
		r[1] = strings.Trim(r[1], "{}")
		if chipHTML(r[1]) == "" {
			errs = append(errs, "state "+r[1]+" is not one of: "+chipWordsLine())
			continue
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 && len(errs) == 0 {
		errs = append(errs, "no rows")
	}
	return rows, errs
}

func (t trackerBlock) write(b *strings.Builder, st *mdState) {
	rows, errs := parseTracker(t.body)
	if len(errs) > 0 {
		failedBlock{source: ":::" + strings.TrimSpace("tracker "+t.title) + "\n" + strings.Join(t.body, "\n") + "\n:::",
			reason: strings.Join(errs, "; ")}.write(b, st)
		return
	}
	if !st.chipped {
		st.chipped = true
		b.WriteString(chipCSS)
	}
	// count by state, in first-seen order
	var order []string
	count := map[string]int{}
	for _, r := range rows {
		k := strings.ToLower(r[1])
		if count[k] == 0 {
			order = append(order, r[1])
		}
		count[k]++
	}
	var tl tilesBlock
	for _, s := range order {
		tl.tiles = append(tl.tiles, tile{value: strconv.Itoa(count[strings.ToLower(s)]), label: html.EscapeString(s),
			hot: statusChipClass[strings.ToLower(s)] == "bad" || statusChipClass[strings.ToLower(s)] == "warn"})
	}
	if t.title != "" {
		b.WriteString(`<h3>` + mdInline(t.title) + "</h3>")
	}
	tl.write(b, st)
	tb := tableBlock{head: []string{"Item", "State", "Next", "Owner"}}
	for _, r := range rows {
		own := ""
		if i := initials(r[3]); i != "" {
			own = `<span class="own" title="` + html.EscapeString(strings.TrimSpace(r[3])) + `">` + html.EscapeString(i) + `</span>`
		}
		tb.rows = append(tb.rows, []string{mdInline(r[0]), chipHTML(r[1]), mdInline(r[2]), own})
	}
	tb.write(b, st)
}

// chipStyleBlock puts the chip style before the first table that holds a chip.
type chipStyleBlock struct{}

func (chipStyleBlock) write(b *strings.Builder, st *mdState) {
	if !st.chipped {
		st.chipped = true
		b.WriteString(chipCSS)
	}
}
