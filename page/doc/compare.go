package doc

// :::compare [Title] is a before and an after picture side by side, with an optional clip under them. It draws the
// same card as a spec's "shots" item. Other lines in the body are the caption (Markdown). On GitHub it reads as the
// file names and the caption.
//
//	:::compare The list page
//	before: img/before.png
//	after: img/after.png
//	clip: img/after.mp4
//	The filter row moved above the table.
//	:::

import (
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type compareBlock struct {
	title string
	body  []string
}

var (
	compareKeyRe  = regexp.MustCompile(`^(before|after|clip):\s*(.*)$`)
	compareImages = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".svg"}
	compareClips  = []string{".mp4", ".webm", ".mov", ".m4v"}
)

// compareRef says what is wrong with one picture or clip reference, "" when nothing is: an http(s) address, an
// image data URI, or a path with the right ending that, when the doc's folder is known, names a file.
func compareRef(key, ref, dir string) string {
	if ref == "" {
		return key + ": names no file"
	}
	if key != "clip" && strings.HasPrefix(ref, "data:image/") {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		return key + ": use a relative path or an http address"
	}
	if u.Scheme != "" || u.Host != "" {
		return ""
	}
	kinds := compareImages
	if key == "clip" {
		kinds = compareClips
	}
	if !slices.Contains(kinds, strings.ToLower(filepath.Ext(u.Path))) {
		return fmt.Sprintf("%s: %s does not end in %s", key, ref, strings.Join(kinds, " "))
	}
	if dir != "" && !filepath.IsAbs(u.Path) { // a "/..." path belongs to the server that shows the page
		if i, err := os.Stat(filepath.Join(dir, filepath.FromSlash(u.Path))); err != nil || i.IsDir() {
			return key + ": no file " + ref
		}
	}
	return ""
}

func (c compareBlock) write(b *strings.Builder, st *mdState) {
	refs := map[string]string{}
	var errs, caption []string
	para := false
	for _, l := range c.body {
		t := strings.TrimSpace(l)
		if m := compareKeyRe.FindStringSubmatch(t); m != nil {
			if _, dup := refs[m[1]]; dup {
				errs = append(errs, m[1]+": is written twice (one :::compare per pair)")
				continue
			}
			refs[m[1]] = strings.TrimSpace(m[2])
			if e := compareRef(m[1], refs[m[1]], st.dir); e != "" {
				errs = append(errs, e)
			}
			continue
		}
		switch {
		case t == "":
			para = false
		case para:
			caption[len(caption)-1] += " " + t
		default:
			caption, para = append(caption, t), true
		}
	}
	if len(refs) == 0 {
		errs = append(errs, "no before:, after: or clip: line")
	}
	if len(errs) > 0 {
		failedBlock{source: ":::" + strings.TrimSpace("compare "+c.title) + "\n" + strings.Join(c.body, "\n") + "\n:::",
			reason: strings.Join(errs, "; ")}.write(b, st)
		return
	}
	if !st.compared {
		st.compared = true
		b.WriteString(compareCSS)
		if Next() {
			b.WriteString(compareFlipCSS + compareFlipJS)
		}
	}
	b.WriteString(`<div class="shot cmp">`)
	if c.title != "" {
		b.WriteString(`<div class="shot-h"><h3>` + mdInline(c.title) + "</h3></div>")
	}
	if refs["before"] != "" || refs["after"] != "" {
		if Next() && refs["before"] != "" && refs["after"] != "" {
			b.WriteString(compareFlipSwitch)
		}
		b.WriteString(`<div class="ba">`)
		for _, side := range [][3]string{{"before", "Before", ""}, {"after", "After", ` class="aft"`}} {
			if ref := refs[side[0]]; ref != "" {
				alt := side[1]
				if c.title != "" {
					alt += ": " + mdPlain(c.title)
				}
				b.WriteString("<figure><figcaption" + side[2] + ">" + side[1] + `</figcaption><img src="` + html.EscapeString(ref) +
					`" alt="` + html.EscapeString(alt) + `" loading="lazy"></figure>`)
			}
		}
		b.WriteString("</div>")
	}
	if ref := refs["clip"]; ref != "" {
		b.WriteString(`<figure class="clip"><figcaption>Clip</figcaption><video src="` + html.EscapeString(ref) +
			`" controls muted playsinline preload="metadata"></video></figure>`)
		name := ref
		if strings.HasPrefix(ref, "data:") {
			name = "in the web page"
		}
		b.WriteString(`<p class="cmp-paper">Clip (not printed): ` + html.EscapeString(name) + "</p>")
	}
	for _, p := range caption {
		b.WriteString("<p>" + mdInline(p) + "</p>")
	}
	b.WriteString("</div>\n")
}

// compareCSS goes before the first :::compare of a page, so a page with none does not change. It narrows the shared
// shot card to a doc's column and keeps it one column on a phone.
const compareCSS = `<style>.md .cmp{display:block}.md .cmp .ba{grid-template-columns:repeat(auto-fit,minmax(min(300px,100%),1fr))}
.md .cmp img{width:100%;max-height:640px}.md .cmp .shot-h{margin-bottom:8px}.md .cmp p{margin:10px 0 0}.md .cmp.shot>.clip{margin-top:12px}.cmp-paper{display:none}
@media print{.md .cmp .ba{grid-template-columns:1fr 1fr}.md .cmp .clip{display:none}.md .cmp .cmp-paper{display:block}}</style>
`

// Phone flip (preview, PAGE_NEXT=1). At 390 px a before/after pair stacks to two screens, so the user cannot see the
// change. A script adds .flipon to each pair; on a phone the pictures then share one grid cell and a Before | After
// switch (or a tap on the picture) shows one at a time. Both pictures stay in the cell, so the box keeps the taller
// one's height. Without the script nothing changes: both pictures stack as before.
const compareFlipSwitch = `<div class="cmp-sw" role="group" aria-label="Show before or after"><button type="button" data-s="before" aria-pressed="false">Before</button><button type="button" data-s="after" aria-pressed="true">After</button></div>`

const compareFlipCSS = `<style id="cmp-flip-style">.cmp-sw{display:none}
@media (max-width:600px){.md .cmp.flipon .cmp-sw{display:flex;margin:0 0 8px;border:1px solid var(--line);border-radius:var(--r-card);overflow:hidden}
.md .cmp.flipon .cmp-sw button{flex:1;min-height:44px;border:0;background:transparent;color:var(--muted);font:inherit;font-weight:600;cursor:pointer}
.md .cmp.flipon .cmp-sw button+button{border-left:1px solid var(--line)}
.md .cmp.flipon .cmp-sw button[aria-pressed=true]{background:var(--accent);color:var(--bg)}
.md .cmp.flipon .ba{display:grid;grid-template-columns:minmax(0,1fr)}
.md .cmp.flipon .ba figure{grid-area:1/1}.md .cmp.flipon .ba figure.off{visibility:hidden;pointer-events:none}
.md .cmp.flipon .ba img{width:auto;max-width:100%;max-height:520px;display:block;margin:0 auto}}</style>
`

const compareFlipJS = `<script id="cmp-flip-script">(function(){
function show(c,s){c.querySelectorAll('.cmp-sw button').forEach(function(b){b.setAttribute('aria-pressed',b.dataset.s===s?'true':'false')});
var f=c.querySelectorAll('.ba figure');f.forEach(function(g,i){g.classList.toggle('off',(i===0)!==(s==='before'))})}
function init(){document.querySelectorAll('.cmp').forEach(function(c){if(c.querySelectorAll('.ba figure').length===2&&c.querySelector('.cmp-sw')){c.classList.add('flipon');show(c,'after')}})}
document.addEventListener('click',function(e){var t=e.target;if(!t.closest)return;var b=t.closest('.cmp.flipon .cmp-sw button');var c=t.closest('.cmp.flipon');
if(!c||!matchMedia('(max-width:600px)').matches)return;
if(b){e.preventDefault();show(c,b.dataset.s);return}},true);
// A tap on the picture still opens the lightbox (zoom); only the switch flips.
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',init);else init()})()</script>
`
