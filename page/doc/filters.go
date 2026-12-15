package doc

// :::filters, :::metrics and filtered tables and charts: a Metabase-style filter bar over one page.
//
//	:::query usage source=cwlogs          one row per (day, person, surface, tool): the grain
//	SELECT ... GROUP BY ...
//	:::
//
//	:::filters
//	Day | Date range | days 1,3,7 default=7        a date column: the last N days ending at the newest day in the data
//	Person | Person | select                       a column: "All" or one of its values
//	:::
//
//	:::metrics query=usage                          tiles; each line is "Label | fn:Column"
//	Tool calls | sum:Calls
//	People | distinct:Person
//	Top feature | top:Area:Calls
//	:::
//
//	:::table query=usage filtered by=Person agg="Calls=sum:Calls,People=distinct:Tool" sort=Calls limit=15
//	:::
//	:::chart bar query=usage filtered by=Day agg="Calls=sum:Calls"           columns over time
//	:::chart bar query=usage filtered by=Area orient=row agg="Calls=sum:Calls" top=8
//	:::
//
// Why the filters run in the browser: a :::query runs only at `page refresh`, on this Mac, against a read-only
// source, and its result is frozen into the page. A filter that re-ran SQL would need a server open to every viewer
// and a fresh SQL string per click. Instead the query returns the grain once (at most 5,000 rows, the query
// runner's cap), the page carries those rows, and a short script filters and re-adds them. No filter value ever
// reaches SQL, so nothing can be injected there. A value from the URL (?f_Person=...) counts only when it is one of
// the options built from the data, and every cell is written with textContent, never as HTML.
//
// Functions: sum, distinct, share (a group's share of the filtered total of that column), top (the value of the
// first column with the largest sum of the second; metrics only). "@Col=val" after a column counts only rows
// where Col is val ("Writes=sum:Calls@Kind=write"). Blocks that do not carry "filtered" are not touched.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
)

//go:embed filters.js
var filtersJS string

type filterDef struct {
	Col   string `json:"col"`
	Label string `json:"label"`
	Kind  string `json:"kind"` // days | select
	Opts  []int  `json:"opts,omitempty"`
	Def   int    `json:"def"`
	All   string `json:"all,omitempty"` // the chip text while the filter is on "All"
}

type aggDef struct {
	Label string `json:"label"`
	Fn    string `json:"fn"`
	Col   string `json:"col"`
	Col2  string `json:"col2,omitempty"`
	WCol  string `json:"wcol,omitempty"`
	WVal  string `json:"wval,omitempty"`
}

type metricDef struct {
	Label    string `json:"label"`
	Agg      aggDef `json:"agg"`
	DownGood bool   `json:"down_good,omitempty"` // a fall is good news (writes, failures): colours the delta
}

type blockSpec struct {
	Kind    string      `json:"kind"` // table | bars | metrics
	By      string      `json:"by,omitempty"`
	Aggs    []aggDef    `json:"aggs,omitempty"`
	Metrics []metricDef `json:"metrics,omitempty"`
	Sort    string      `json:"sort,omitempty"`
	Desc    bool        `json:"desc"`
	Limit   int         `json:"limit,omitempty"`
	Orient  string      `json:"orient,omitempty"`
	Compare string      `json:"compare,omitempty"` // metrics: "prior" adds a delta vs the prior window
	Spark   bool        `json:"spark,omitempty"`   // metrics: a daily bar strip in each numeric tile
}

var aggFns = map[string]int{"sum": 1, "distinct": 1, "share": 1, "top": 2}

// parseAgg reads "fn:Col[:Col2][@WCol=WVal]" under a label.
func parseAgg(label, s string) (aggDef, error) {
	a := aggDef{Label: strings.TrimSpace(label)}
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "@"); i >= 0 {
		w := s[i+1:]
		s = s[:i]
		c, v, ok := strings.Cut(w, "=")
		if !ok || strings.TrimSpace(c) == "" {
			return a, fmt.Errorf("%q: the part after @ must be Column=value", w)
		}
		a.WCol, a.WVal = strings.TrimSpace(c), strings.TrimSpace(v)
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 {
		return a, fmt.Errorf("%q: want fn:Column", s)
	}
	a.Fn, a.Col = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	need, ok := aggFns[a.Fn]
	if !ok {
		return a, fmt.Errorf("unknown function %q (use sum, distinct, share or top)", a.Fn)
	}
	if need == 2 {
		if len(parts) != 3 {
			return a, fmt.Errorf("top needs top:GroupColumn:MeasureColumn")
		}
		a.Col2 = strings.TrimSpace(parts[2])
	} else if len(parts) != 2 {
		return a, fmt.Errorf("%s takes one column", a.Fn)
	}
	if a.Label == "" || a.Col == "" {
		return a, fmt.Errorf("an aggregate needs a label and a column")
	}
	return a, nil
}

// parseFilters reads the body of a :::filters block.
func parseFilters(body []string) ([]filterDef, []string) {
	var fs []filterDef
	var errs []string
	seen := map[string]bool{}
	for _, l := range body {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		p := strings.Split(l, "|")
		if len(p) != 3 && len(p) != 4 {
			errs = append(errs, fmt.Sprintf("filter line %q: want Column | Label | days 1,3,7 default=7 (or select)", l))
			continue
		}
		f := filterDef{Col: strings.TrimSpace(p[0]), Label: strings.TrimSpace(p[1])}
		if len(p) == 4 {
			v, ok := strings.CutPrefix(strings.TrimSpace(p[3]), "all=")
			if !ok || v == "" {
				errs = append(errs, fmt.Sprintf("filter line %q: the fourth part is all=<chip text>", l))
				continue
			}
			f.All = v
		}
		kv := strings.Fields(p[2])
		if f.Col == "" || f.Label == "" || len(kv) == 0 || seen[f.Col] {
			errs = append(errs, fmt.Sprintf("filter line %q: needs a column, a label and a kind, and one line per column", l))
			continue
		}
		seen[f.Col] = true
		switch kv[0] {
		case "select":
			f.Kind = "select"
		case "days":
			f.Kind = "days"
			f.Def = -1
			for _, w := range kv[1:] {
				if v, ok := strings.CutPrefix(w, "default="); ok {
					n, err := strconv.Atoi(v)
					if err != nil || n < 0 {
						errs = append(errs, fmt.Sprintf("filter %s: bad default %q", f.Col, v))
					}
					f.Def = n
					continue
				}
				for _, o := range strings.Split(w, ",") {
					if o == "all" {
						f.Opts = append(f.Opts, 0)
						continue
					}
					n, err := strconv.Atoi(o)
					if err != nil || n < 1 {
						errs = append(errs, fmt.Sprintf("filter %s: bad day count %q", f.Col, o))
						continue
					}
					f.Opts = append(f.Opts, n)
				}
			}
			if len(f.Opts) == 0 {
				errs = append(errs, fmt.Sprintf("filter %s: list the day counts, e.g. days 1,3,7", f.Col))
			}
			if f.Def < 0 && len(f.Opts) > 0 {
				f.Def = f.Opts[len(f.Opts)-1]
			}
			ok := false
			for _, o := range f.Opts {
				ok = ok || o == f.Def
			}
			if !ok && len(f.Opts) > 0 {
				errs = append(errs, fmt.Sprintf("filter %s: default %d is not one of the options", f.Col, f.Def))
			}
		default:
			errs = append(errs, fmt.Sprintf("filter %s: kind %q is not days or select", f.Col, kv[0]))
			continue
		}
		fs = append(fs, f)
	}
	return fs, errs
}

// filtersBarHTML is the bar. The script fills the controls from the data, so the options are always the real values.
func filtersBarHTML(fs []filterDef, note string) string {
	cfg, _ := json.Marshal(fs)
	if note == "" {
		note = "Filters apply to blocks tagged filtered"
	}
	return `<div class="fbar" data-cfg="` + html.EscapeString(string(cfg)) + `"><div class="fbarin"></div>` +
		`<span class="fnote" title="` + html.EscapeString(note) + `">` + html.EscapeString(note) + `</span></div>` + "\n"
}

// cubeHTML embeds a query's rows once per page for the filter script.
func cubeHTML(st *mdState, name string, d Dataset) string { return cubeRoleHTML(st, name, "", d) }

// cubeRoleHTML is cubeHTML for a named role: "history" rows are older days of the same query, kept apart from it.
func cubeRoleHTML(st *mdState, name, role string, d Dataset) string {
	if st.cubes == nil {
		st.cubes = map[string]bool{}
	}
	key := name + "~" + role
	if st.cubes[key] {
		return ""
	}
	st.cubes[key] = true
	rows := make([][]any, len(d.Rows))
	for i, r := range d.Rows {
		o := make([]any, len(r))
		for j, c := range r {
			if c.IsNum {
				o[j] = c.Num
			} else {
				o[j] = c.Text
			}
		}
		rows[i] = o
	}
	roleAttr := ""
	if role != "" {
		roleAttr = ` data-role="` + html.EscapeString(role) + `"`
	}
	b, _ := json.Marshal(map[string]any{"columns": d.Columns, "rows": rows}) // json.Marshal escapes < > &
	return `<script type="application/json" class="cube" data-q="` + html.EscapeString(name) + `"` + roleAttr + `>` + string(b) + `</script>` + "\n"
}

// checkSpec checks a block's columns against the query's columns.
func checkSpec(spec blockSpec, cols []string) error {
	have := map[string]bool{}
	for _, c := range cols {
		have[c] = true
	}
	need := func(c, what string) error {
		if c != "" && !have[c] {
			return fmt.Errorf("%s names column %q, which the query does not return (it returns %s)", what, c, strings.Join(cols, ", "))
		}
		return nil
	}
	if err := need(spec.By, "by="); err != nil {
		return err
	}
	check := func(a aggDef) error {
		for _, c := range []string{a.Col, a.Col2, a.WCol} {
			if err := need(c, "agg "+a.Label); err != nil {
				return err
			}
		}
		return nil
	}
	for _, a := range spec.Aggs {
		if err := check(a); err != nil {
			return err
		}
	}
	for _, m := range spec.Metrics {
		if err := check(m.Agg); err != nil {
			return err
		}
	}
	return nil
}

func specError(msg string) string {
	return `<div class="dt"><div class="dataerr"><b>Unknown.</b> ` + html.EscapeString(msg) + `</div></div>` + "\n"
}

// filteredBlockHTML draws the shell of one filtered table or chart ("" kind: not a filtered block).
func filteredBlockHTML(kind string, bare []string, kv map[string]string, st *mdState) (string, bool) {
	filtered := false
	for _, w := range bare {
		filtered = filtered || w == "filtered"
	}
	if !filtered || kv["query"] == "" {
		return "", false
	}
	st.filtered = true
	d := loadData(st, kv, nil)
	spec := blockSpec{Kind: "table", By: kv["by"], Sort: kv["sort"], Desc: true}
	if kind == "chart" {
		spec.Kind, spec.Orient = "bars", kv["orient"]
	}
	if n, err := strconv.Atoi(firstNonEmpty(kv["limit"], kv["top"])); err == nil && n > 0 {
		spec.Limit = n
	}
	for _, w := range bare {
		if w == "asc" {
			spec.Desc = false
		}
	}
	title := kv["title"]
	id := blockID(st, title, kind)
	if d.Err != "" {
		return `<div class="dt" id="` + id + `">` + ctitleHTML(title, id) + errHTML(d) + `</div>` + "\n", true
	}
	if spec.By == "" {
		return specError("filtered " + kind + " needs by=<column>"), true
	}
	for _, part := range strings.Split(kv["agg"], ",") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		label, def, ok := strings.Cut(part, "=")
		if !ok {
			return specError("agg " + strconv.Quote(part) + ": want Label=fn:Column"), true
		}
		a, err := parseAgg(label, def)
		if err != nil {
			return specError("agg " + label + ": " + err.Error()), true
		}
		if a.Fn == "top" {
			return specError("agg " + label + ": top is for :::metrics"), true
		}
		spec.Aggs = append(spec.Aggs, a)
	}
	if len(spec.Aggs) == 0 {
		return specError("filtered " + kind + " needs agg=\"Label=sum:Column\""), true
	}
	if spec.Sort == "" && kind == "table" {
		spec.Sort = spec.Aggs[0].Label
	}
	if err := checkSpec(spec, d.Columns); err != nil {
		return `<div class="dt" id="` + id + `">` + ctitleHTML(title, id) + errHTML(Dataset{Err: err.Error()}) + `</div>` + "\n", true
	}
	sj, _ := json.Marshal(spec)
	var b strings.Builder
	b.WriteString(cubeHTML(st, kv["query"], d))
	attrs := ` data-q="` + html.EscapeString(kv["query"]) + `" data-spec="` + html.EscapeString(string(sj)) + `"`
	if kind == "chart" {
		b.WriteString(`<figure class="chart fb"` + attrs + ` id="` + id + `">` + ctitleHTML(title, id) + `<div class="fbody"></div>` + asOfHTML(d) + `</figure>` + "\n")
		return b.String(), true
	}
	b.WriteString(`<div class="dt fb"` + attrs + ` id="` + id + `">` + ctitleHTML(title, id))
	b.WriteString(`<input class="dtf" type="search" placeholder="Filter rows" aria-label="Filter rows" hidden>`)
	b.WriteString(`<div class="scroll dtw"><table><thead><tr>`)
	cols := append([]string{spec.By}, aggLabels(spec.Aggs)...)
	for i, c := range cols {
		cls, num := "", ""
		if i > 0 {
			cls, num = ` class="num"`, ` data-num="1"`
		}
		b.WriteString(`<th` + cls + `><button type="button" data-col="` + strconv.Itoa(i) + `"` + num + `>` + html.EscapeString(c) + `</button></th>`)
	}
	b.WriteString(`</tr></thead><tbody></tbody></table></div><div class="asof fbnote"></div>` + asOfHTML(d) + `</div>` + "\n")
	return b.String(), true
}

func ctitleHTML(title, id string) string {
	if title == "" {
		return ""
	}
	return `<div class="ctitle"><span>` + html.EscapeString(title) + `</span><span class="fbadge">Filtered</span>` + linkHTML(id) + `</div>`
}

func aggLabels(as []aggDef) []string {
	var o []string
	for _, a := range as {
		o = append(o, a.Label)
	}
	return o
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}

// metricsHTML is `:::metrics query=NAME [compare=prior] [history=data/FILE.json] [spark]`: tiles the script fills.
//
//	Writes | sum:Calls@Kind=write | down_is_good     a fall is good news: the delta is green when it falls
//
// compare=prior adds "vs prior N days (value)" to each numeric tile. The prior window is the N days before the
// Day filter's window; the script shows a delta only when that window starts after the oldest day in the data, and
// says "no prior data" otherwise (the oldest day may be a part day, so a window that starts on it does not count).
// history=FILE is a data file with the query's columns (the daily rollup): its days older than the query's oldest
// day are added to the prior window and the strip. spark draws one bar per UTC day in each numeric tile; the days
// inside the selected window are dark, the rest pale.
func metricsHTML(bare []string, kv map[string]string, body []string, st *mdState) string {
	st.filtered = true
	d := loadData(st, kv, nil)
	if d.Err != "" {
		return `<div class="dt">` + errHTML(d) + `</div>` + "\n"
	}
	spec := blockSpec{Kind: "metrics"}
	for _, w := range bare {
		spec.Spark = spec.Spark || w == "spark"
	}
	if c := kv["compare"]; c != "" {
		if c != "prior" {
			return specError("compare=" + c + ": only compare=prior is known")
		}
		if st.daysCol == "" {
			return specError("compare=prior needs a Date range filter (a :::filters line with days) above the metrics")
		}
		spec.Compare = c
	}
	for _, l := range body {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		label, def, ok := strings.Cut(l, "|")
		if !ok {
			return specError("metric line " + strconv.Quote(l) + ": want Label | fn:Column")
		}
		down := false
		if parts := strings.Split(def, "|"); len(parts) == 2 && strings.TrimSpace(parts[1]) == "down_is_good" {
			def, down = parts[0], true
		}
		a, err := parseAgg(label, def)
		if err != nil {
			return specError("metric " + strings.TrimSpace(label) + ": " + err.Error())
		}
		spec.Metrics = append(spec.Metrics, metricDef{Label: a.Label, Agg: a, DownGood: down})
	}
	if len(spec.Metrics) == 0 {
		return specError("metrics has no lines")
	}
	if err := checkSpec(spec, d.Columns); err != nil {
		return `<div class="dt">` + errHTML(Dataset{Err: err.Error()}) + `</div>` + "\n"
	}
	var hist, note string
	if f := kv["history"]; f != "" {
		h := loadData(st, map[string]string{"src": f}, nil)
		if h.Err == "" {
			h.Err = missingColumns(h.Columns, d.Columns)
		}
		if h.Err != "" {
			// Never silent: without the history the deltas can only use the query's own days, and the page says so.
			note = `<div class="asof fnotehist">History unavailable: ` + html.EscapeString(h.Err) + `. Deltas use only the days in the query.</div>` + "\n"
		} else {
			hist = cubeRoleHTML(st, kv["query"], "history", h)
		}
	}
	sj, _ := json.Marshal(spec)
	legend := ""
	if spec.Spark {
		legend = `<div class="asof">Bars: one per UTC day, dark = the selected days. The newest day is partial while it runs.</div>` + "\n"
	}
	return cubeHTML(st, kv["query"], d) + hist + `<div class="tiles fb" data-q="` + html.EscapeString(kv["query"]) + `" data-spec="` + html.EscapeString(string(sj)) + `"></div>` + "\n" +
		legend + note + `<div class="fsrc">` + asOfHTML(d) + `</div>` + "\n"
}

// missingColumns names the first column of want that have lacks ("" when have covers all of want).
func missingColumns(have, want []string) string {
	for _, c := range want {
		if !slices.Contains(have, c) {
			return "column " + c + " is missing"
		}
	}
	return ""
}

const filtersCSS = `
.fbar{display:flex;align-items:center;gap:10px;padding:8px 0;background:var(--bg);border-bottom:1px solid var(--line);position:sticky;top:0;z-index:20;margin:0}
.fbarin{display:flex;flex-wrap:nowrap;gap:8px;align-items:center;overflow-x:auto;scrollbar-width:none;min-width:0;flex:0 1 auto}
.fbarin::-webkit-scrollbar{display:none}
.fchip{position:relative;flex:none;display:inline-flex;align-items:center;gap:2px;height:32px;border:1px solid var(--line);border-radius:var(--r-card);background:var(--panel);color:var(--body);font-size:.85rem;white-space:nowrap}
.fchip:hover{border-color:var(--muted)}
.fct{padding:0 12px;line-height:30px}
.fct::after{content:" \25BE";color:var(--muted);font-size:.8em}
.fchip select{position:absolute;inset:0;width:100%;height:100%;opacity:0;cursor:pointer;font-size:16px}
.fchip.on{border-color:var(--accent);background:var(--soft);color:var(--accent-ink)}
.fchip.on .fct{padding-right:4px}
.fchip.on .fct::after{content:""}
.fx{position:relative;z-index:1;flex:none;width:22px;height:22px;margin-right:5px;border:0;border-radius:50%;background:none;color:var(--accent-ink);font:inherit;font-size:1rem;line-height:20px;padding:0;cursor:pointer}
.fx:hover{background:var(--accent);color:#fff}
.fx[hidden],.freset[hidden]{display:none}
.freset{flex:none;font:inherit;font-size:.85rem;padding:4px 6px;border:0;background:none;color:var(--muted);cursor:pointer}
.freset:hover{color:var(--fg);text-decoration:underline}
.fnote{margin-left:auto;font-size:.75rem;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;min-width:0}
@media (max-width:1100px){.fnote{display:none}}
@media (max-width:560px){.fbar{margin:0 -16px;padding:8px 16px}.fbarin{flex:1 1 auto}}
.fbadge{flex:none;font-size:.68rem;letter-spacing:.06em;text-transform:uppercase;color:var(--accent-ink);background:var(--soft);border-radius:var(--r-card);padding:1px 7px}
.ctitle>span.fbadge{flex:none;align-self:center}
.fbadge.snap{color:var(--muted);background:none;border:1px solid var(--line)}
.wrap.wide{max-width:none}
body:has(.wrap.wide){padding-left:clamp(16px,2.5vw,48px);padding-right:clamp(16px,2.5vw,48px)}
.md.wide{max-width:none;display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:14px;align-items:start}
.md.wide>*{grid-column:1/-1;min-width:0}
.md.wide>.cell{grid-column:span 12}
@media (min-width:1100px){.md.wide>.cell.cell-chart,.md.wide>.cell.half{grid-column:span 6}.md.wide>.cell.full{grid-column:1/-1}}
.md.wide>.cell>.chart,.md.wide>.cell>.dt{height:100%}
.md.wide h2{margin-top:14px}
.md.wide .dt table{display:table;width:100%}
.md.wide .tiles{grid-template-columns:repeat(auto-fit,minmax(150px,1fr))}
.tile.txt b{font-size:1.4rem;letter-spacing:-.02em;overflow-wrap:anywhere}
.fcols{display:flex;gap:6px;align-items:flex-end;padding-top:4px}
.fcol{flex:1;min-width:0;display:flex;flex-direction:column;align-items:center;gap:3px}
.fcw{width:100%;height:150px;display:flex;align-items:flex-end;justify-content:center}
.fcw i{display:block;width:70%;max-width:44px;background:var(--s1);border-radius:var(--r-control) var(--r-control) 0 0}
.fcv{font-size:.72rem;color:var(--fg);font-variant-numeric:tabular-nums}
.fcl{font-size:.72rem;color:var(--muted);white-space:nowrap}
.frows{display:flex;flex-direction:column;gap:6px}
.frow{display:grid;grid-template-columns:minmax(0,10em) minmax(0,1fr) 4.5em;gap:8px;align-items:center;font-size:.85rem}
.frl{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:var(--body)}
.frt{height:12px;background:var(--line);border-radius:var(--r-control);overflow:hidden}
.frt i{display:block;height:100%;background:var(--s1)}
.frv{text-align:right;font-variant-numeric:tabular-nums;color:var(--fg)}
.fsrc{margin-top:6px}
@media (max-width:560px){.frow{grid-template-columns:minmax(0,7em) minmax(0,1fr) 3.5em}.fcw{height:120px}.fcv{font-size:.65rem}}
.fclick{cursor:pointer;border-radius:var(--r-control)}
.fclick:hover{background:var(--soft)}
.fclick:focus-visible{outline:2px solid var(--s1);outline-offset:1px}
.fsel{background:var(--soft)}
.frow.fclick{padding:2px 4px;margin:-2px -4px}
.fcol.fclick{padding:2px 0}
tr.fclick td:first-child{color:var(--accent-ink);text-decoration:underline;text-decoration-color:var(--line);text-underline-offset:3px}
.fhint{margin-top:8px;font-size:.75rem;color:var(--muted)}
.tdelta{font-size:.8rem;margin-top:1px;font-variant-numeric:tabular-nums;color:var(--muted)}
.tdelta.good{color:var(--good)}
.tdelta.bad{color:var(--bad,#b5544f)}
.tsp{display:flex;align-items:flex-end;gap:2px;height:22px;margin-top:6px}
.tsp i{display:block;flex:1;min-width:2px;background:var(--s1);border-radius:var(--r-control) var(--r-control) 0 0}
.tsp i.off{opacity:.3}
@media print{.tsp i.off{opacity:1;background:var(--line)}}
@media print{.fbar{display:none}}
`

// checkFilters: every :::filters line parses, and a doc with filtered blocks has a :::filters block.
func checkFilters(lines []string) []Problem {
	var out []Problem
	hasBar, hasDays, uses := false, false, 0
	for i := 0; i < len(lines); i++ {
		kind, arg, body, next, ok := mdFence(lines, i)
		if !ok {
			continue
		}
		switch {
		case kind == "filters":
			hasBar = true
			fs, errs := parseFilters(body)
			for _, f := range fs {
				hasDays = hasDays || f.Kind == "days"
			}
			if len(errs) > 0 {
				for _, e := range errs {
					out = append(out, Problem{i + 1, e})
				}
			}
		case kind == "metrics":
			uses++
			if _, kv := blockArgs(arg); kv["compare"] != "" && !hasDays {
				out = append(out, Problem{i + 1, "compare=prior needs a days filter (a :::filters line like Day | Date range | days 1,3,7) above it"})
			}
		case kind == "chart" || kind == "table":
			bare, _ := blockArgs(arg)
			for _, w := range bare {
				if w == "filtered" {
					uses++
				}
			}
		}
		if kind != "more" {
			i = next - 1
		}
	}
	if uses > 0 && !hasBar {
		out = append(out, Problem{1, "the doc has filtered blocks and no :::filters block"})
	}
	return out
}

// wrapCell puts a chart or table in a grid cell on a "layout: wide" page. Charts take half the row on a wide screen
// and tables the whole row; the bare word "half" or "full" on the block overrides.
func wrapCell(st *mdState, kind string, bare []string, h string) string {
	if !st.wide {
		return h
	}
	cls := "cell cell-" + kind
	for _, w := range bare {
		if w == "half" || w == "full" {
			cls += " " + w
		}
	}
	return `<div class="` + cls + `">` + h + `</div>` + "\n"
}

// snapTag marks an unfiltered titled block "snapshot" on a page that has a filter bar.
func snapTag(st *mdState, h string) string {
	if !st.bar {
		return h
	}
	return strings.Replace(h, `</span><a class="clink"`, `</span><span class="fbadge snap">snapshot</span><a class="clink"`, 1)
}

func wideCls(st *mdState) string {
	if st.wide {
		return " wide"
	}
	return ""
}
