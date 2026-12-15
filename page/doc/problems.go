package doc

// :::problems [key=true] [sheet] is a numbered problem set in the body format of a math sheet source
// (personal-repos/math-worksheets, internal/mdsheet). Without key=true it draws the pupil's sheet and puts no
// answer, step or watch note in the page at all; with key=true it draws the answers. "sheet" starts each further
// set on a new sheet of paper and leaves the page's eyebrow line off paper. On GitHub it reads as headings and text.
//
//	:::problems sheet
//	title: Maps               optional header lines, before the first problem
//	sub: One line under it
//	grade: Level 4
//	name: student1                draws the Name and Date lines
//	tests: sharing | area     drawn as the "Tests:" line
//	watch: what to look for   key only
//	### 1                     problems run 1..n
//	The question. A trailing backslash is a line break.
//	- a guided line with a [blank]
//	> **Did you know?** a fact
//	**Answer:** 42
//	**Steps:** 6 &times; 7
//	:::

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

type problem struct {
	q, fact, answer, steps string
	guided                 []string
}

type problemSet struct {
	title, sub, grade, name, watch string
	tests                          []string
	probs                          []problem
}

var (
	problemTagRe  = regexp.MustCompile(`</?[a-zA-Z]`)
	problemHideRe = regexp.MustCompile(`(?i)^\W*(answer|steps|watch)\b`)
)

// parseProblems reads one block's body. It is as strict as the math sheet parser: raw HTML, a number out of order,
// a problem without a question or an answer, or a stray line is an error, so half a sheet never reaches paper. An
// error names the line's number, never its text, because the text may be an answer.
func parseProblems(body []string) (problemSet, []string) {
	var s problemSet
	var errs, q []string
	var cur *problem
	fail := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	flush := func() {
		if cur == nil {
			return
		}
		cur.q = strings.TrimSpace(strings.Join(q, " "))
		if cur.q == "" || cur.answer == "" {
			fail("problem %d needs a question and an **Answer:** line", len(s.probs)+1)
		}
		s.probs = append(s.probs, *cur)
		cur, q = nil, nil
	}
	for i, l := range body {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		if problemTagRe.MatchString(t) {
			fail("line %d: raw HTML is not allowed", i+1)
			continue
		}
		if rest, ok := strings.CutPrefix(t, "### "); ok {
			flush()
			cur = &problem{}
			if n, err := strconv.Atoi(strings.TrimSpace(rest)); err != nil || n != len(s.probs)+1 {
				fail("line %d: problem headings run 1..n (want ### %d)", i+1, len(s.probs)+1)
			}
			continue
		}
		if cur == nil {
			k, v, ok := strings.Cut(t, ":")
			v = strings.TrimSpace(v)
			switch {
			case ok && k == "title":
				s.title = v
			case ok && k == "sub":
				s.sub = v
			case ok && k == "grade":
				s.grade = v
			case ok && k == "name":
				s.name = v
			case ok && k == "watch":
				s.watch = v
			case ok && k == "tests":
				for _, x := range strings.Split(v, "|") {
					if x = strings.TrimSpace(x); x != "" {
						s.tests = append(s.tests, x)
					}
				}
			default:
				fail("line %d: before ### 1 only title:, sub:, grade:, name:, tests: and watch:", i+1)
			}
			continue
		}
		if v, ok := strings.CutPrefix(t, "**Answer:**"); ok {
			cur.answer = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(t, "**Steps:**"); ok {
			cur.steps = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(t, "> "); ok {
			cur.fact = strings.TrimPrefix(v, "**Did you know?** ")
		} else if v, ok := strings.CutPrefix(t, "- "); ok {
			cur.guided = append(cur.guided, v)
		} else if cur.answer != "" || cur.steps != "" { // text after the key lines would print on the pupil's sheet
			fail("line %d: text after the **Answer:** or **Steps:** line (each is one line)", i+1)
		} else if v, ok := strings.CutSuffix(t, `\`); ok {
			q = append(q, v+"\x02")
		} else {
			q = append(q, t)
		}
	}
	flush()
	if len(s.probs) == 0 {
		fail("no problems (start each with ### 1, ### 2, ...)")
	}
	return s, errs
}

// problemText is the inline Markdown of a sheet line; entities such as &times; are written out first (the result is
// escaped like any other text), and [blank] is a line to write on.
func problemText(s string) string {
	h := mdInline(html.UnescapeString(s))
	h = strings.ReplaceAll(h, "\x02 ", "<br>")
	h = strings.ReplaceAll(h, "\x02", "<br>")
	return strings.ReplaceAll(h, "[blank]", `<span class="pq-blank"></span>`)
}

type problemsBlock struct {
	arg  string
	body []string
}

func (p problemsBlock) write(b *strings.Builder, st *mdState) {
	bare, kv := blockArgs(p.arg)
	set, errs := parseProblems(p.body)
	key, own := false, false
	for k, v := range kv {
		switch {
		case k == "key" && (v == "true" || v == "false"):
			key = v == "true"
		default:
			errs = append(errs, fmt.Sprintf("unknown setting %s=%s (key=true)", k, v))
		}
	}
	for _, w := range bare {
		if w != "sheet" {
			errs = append(errs, fmt.Sprintf("unknown word %q (sheet)", w))
		}
		own = true
	}
	if len(errs) > 0 {
		src := []string{":::" + strings.TrimSpace("problems "+p.arg)}
		hiding := false // everything after an answer or steps line, up to the next problem, may belong to the answer
		for _, l := range p.body {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "###") {
				hiding = false
			}
			if m := problemHideRe.FindStringSubmatch(t); m != nil || hiding {
				hiding = hiding || !strings.EqualFold(m[1], "watch") // m is nil only while already hiding
				if kv["key"] != "true" {
					l = "(hidden: not a key)"
				}
			}
			src = append(src, l)
		}
		failedBlock{source: strings.Join(append(src, ":::"), "\n"), reason: strings.Join(errs, "; ")}.write(b, st)
		return
	}
	if !st.problems {
		st.problems = true
		b.WriteString(problemsCSS)
	}
	cls := "pset"
	if key {
		cls += " key"
	}
	if own {
		cls += " sheet"
	}
	b.WriteString(`<div class="` + cls + `">`)
	if set.title != "" || set.grade != "" {
		b.WriteString(`<div class="ps-head"><div>`)
		if set.title != "" {
			b.WriteString(`<div class="ps-title">` + problemText(set.title) + "</div>")
		}
		if set.sub != "" {
			b.WriteString(`<div class="ps-sub">` + problemText(set.sub) + "</div>")
		}
		b.WriteString("</div>")
		if set.grade != "" {
			b.WriteString(`<div class="ps-grade">` + problemText(set.grade) + "</div>")
		}
		b.WriteString("</div>")
	}
	if set.name != "" {
		if key {
			b.WriteString(`<div class="ps-who">` + problemText(set.name) + "</div>")
		} else {
			b.WriteString(`<div class="ps-meta"><div>Name: <span>` + problemText(set.name) + `</span></div><div>Date: <span></span></div></div>`)
		}
	}
	if len(set.tests) > 0 {
		t := make([]string, len(set.tests))
		for i, x := range set.tests {
			t[i] = problemText(x)
		}
		b.WriteString(`<div class="ps-tests"><b>Tests:</b> ` + strings.Join(t, " &middot; ") + "</div>")
	}
	for i, q := range set.probs {
		n := strconv.Itoa(i+1) + "."
		if key {
			b.WriteString(`<div class="pk"><b>` + n + " " + problemText(q.answer) + "</b>")
			if q.steps != "" {
				b.WriteString("<div>" + problemText(q.steps) + "</div>")
			}
			b.WriteString("</div>")
			continue
		}
		pc, tag := "pq", ""
		if len(q.guided) > 0 {
			pc, tag = "pq guided", ` <span class="pq-tag">Guided</span>`
		}
		b.WriteString(`<div class="` + pc + `"><b class="pq-n">` + n + "</b>" + tag + `<div class="pq-text">` + problemText(q.q) + "</div>")
		if len(q.guided) > 0 {
			b.WriteString(`<div class="pq-steps">`)
			for _, g := range q.guided {
				b.WriteString("<div>" + problemText(g) + "</div>")
			}
			b.WriteString("</div>")
		} else {
			b.WriteString(`<div class="pq-work"><span>Show your thinking</span></div>`)
		}
		b.WriteString(`<div class="pq-ans">Answer:<span></span></div>`)
		if q.fact != "" {
			b.WriteString(`<div class="pq-fact"><b>Did you know?</b> ` + problemText(q.fact) + "</div>")
		}
		b.WriteString("</div>")
	}
	if key && set.watch != "" {
		b.WriteString(`<div class="pk-watch"><b>Watch for:</b> ` + problemText(set.watch) + "</div>")
	}
	b.WriteString("</div>\n")
}

// problemsCSS goes before the first :::problems of a page, so a page with none does not change. On paper the work
// boxes and spacing shrink, so a set of five fits one letter sheet.
const problemsCSS = `<style>.pset{display:flex;flex-direction:column;gap:8px;min-width:0;line-height:1.4}
.ps-head{display:flex;justify-content:space-between;align-items:flex-end;gap:12px;border-bottom:2px solid var(--accent);padding-bottom:6px}
.ps-title{font-size:22px;font-weight:600;letter-spacing:-.02em;color:var(--fg)}.ps-sub{font-size:13px;color:var(--muted)}
.ps-grade{font-size:13px;font-weight:600;border:1px solid var(--fg);border-radius:var(--r-control);padding:2px 9px;white-space:nowrap}
.ps-who{font-weight:600}.ps-meta{display:flex;flex-wrap:wrap;gap:8px 30px;font-size:14px}
.ps-meta span{display:inline-block;min-width:140px;border-bottom:1px solid var(--muted);padding-left:6px}
.ps-tests{font-size:12px;border-bottom:1px solid var(--line);padding-bottom:4px}.ps-tests b{text-transform:uppercase;letter-spacing:.05em;font-size:11px}
.pq{border:1.5px solid var(--line);border-radius:var(--r-card);padding:8px 12px;break-inside:avoid}.pq.guided{border-style:dashed;border-color:var(--fg)}
.pq-n{font-size:15px}.pq-tag{font-size:10px;font-weight:700;letter-spacing:.06em;text-transform:uppercase;border:1px solid var(--fg);border-radius:var(--r-control);padding:1px 5px;margin-left:6px}
.pq-text{font-size:15px;margin:3px 0 6px}
.pq-work{height:78px;border-top:1px dashed var(--muted)}.pq-work span{font-size:10px;color:var(--muted);letter-spacing:.05em;text-transform:uppercase}
.pq-steps{font-size:13px;color:var(--muted);border-top:1px dashed var(--muted);padding-top:4px}.pq-steps div{margin-bottom:5px}
.pq-blank{display:inline-block;width:90px;margin:0 3px;border-bottom:1px solid var(--muted)}
.pq-ans{font-size:13px;margin-top:5px}.pq-ans span{display:inline-block;width:150px;margin-left:6px;border-bottom:2px solid var(--fg)}
.pq-fact{font-size:12px;margin-top:5px;padding:2px 8px;border-left:3px solid var(--accent)}
.pk{border:1px solid var(--line);border-radius:var(--r-card);padding:5px 12px;break-inside:avoid;font-size:14px}.pk div{font-size:13px;color:var(--body)}
.pk-watch{font-size:12.5px;padding:3px 10px;border-left:3px solid var(--accent);break-inside:avoid}
@media print{.wrap:has(.pset.sheet)>.top{display:none}.md .pset~.pset.sheet{break-before:page}
.pset{gap:4px;line-height:1.25}.ps-head{padding-bottom:3px}.ps-title{font-size:18px}.ps-meta{font-size:12.5px}.ps-tests{font-size:11px;padding-bottom:2px}
.pq{padding:2px 10px 3px}.pq-n{font-size:13px}.pq-text{font-size:13.5px;margin:0 0 2px}.pq-work{height:50px}.pq-steps{font-size:12px;padding-top:2px}.pq-steps div{margin-bottom:3px}
.pq-ans{font-size:12.5px;margin-top:1px}.pq-fact{font-size:10.5px;margin-top:2px}.pk{padding:2px 10px;font-size:12px}.pk div{font-size:11px}.pk-watch{font-size:10.5px}}</style>
`
