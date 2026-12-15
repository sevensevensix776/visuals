package doc

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"visuals/page/tokens"
)

// theme is the part of theme/776.json this tool reads (dark mode colours).
// Light mode is defined in docs/STYLE.md, not in the JSON, so it is constants here.
type theme struct {
	Colors map[string]string `json:"colors"`
	Font   struct {
		Family   string `json:"family"`
		Fallback string `json:"fallback"`
	} `json:"font"`
}

func loadTheme() (theme, error) {
	var t theme
	b, err := assets.ReadFile("assets/776.json")
	if err != nil {
		return t, err
	}
	if err := json.Unmarshal(b, &t); err != nil {
		return t, err
	}
	for _, k := range []string{"ink", "panel", "paper", "muted", "line", "accent", "lavender", "body"} {
		if t.Colors[k] == "" {
			return t, fmt.Errorf("theme/776.json: colors.%s missing", k)
		}
	}
	return t, nil
}

// fontB64 returns a font file as base64, or "" when no font directory holds it.
func fontB64(name string) string {
	b, ok := readFont(name)
	if !ok {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

// buildCSS returns the whole stylesheet with fonts inlined as data: URIs.
func buildCSS() (string, error) { return buildCSSWith(false) }

// buildCSSWith builds the stylesheet. linked=true points @font-face at the relative files FontFiles() names
// (for the home pages, which sit at the served root); false inlines them as data: URIs.
func buildCSSWith(linked bool) (string, error) {
	t, err := loadTheme()
	if err != nil {
		return "", err
	}
	// The two @font-face rules appear only when the font files exist (see fonts.go); otherwise the system stack serves.
	var faces string
	if linked {
		if _, ok := readFont("Switzer-Regular.ttf"); ok {
			faces += "@font-face{font-family:" + t.Font.Family + ";src:url(" + FontURLRegular + ") format(\"truetype\");font-weight:400}\n"
		}
		if _, ok := readFont("Switzer-Semibold.ttf"); ok {
			faces += "@font-face{font-family:" + t.Font.Family + ";src:url(" + FontURLSemibold + ") format(\"truetype\");font-weight:600}\n"
		}
	} else {
		if reg := fontB64("Switzer-Regular.ttf"); reg != "" {
			faces += "@font-face{font-family:" + t.Font.Family + ";src:url(data:font/ttf;base64," + reg + ") format(\"truetype\");font-weight:400}\n"
		}
		if semi := fontB64("Switzer-Semibold.ttf"); semi != "" {
			faces += "@font-face{font-family:" + t.Font.Family + ";src:url(data:font/ttf;base64," + semi + ") format(\"truetype\");font-weight:600}\n"
		}
	}
	// Colours come from tokens/house.json (the one token source); the font family stays with theme/776.json.
	h, err := tokens.LoadHouse()
	if err != nil {
		return "", err
	}
	fam := t.Font.Family + "," + t.Font.Fallback
	r := strings.NewReplacer("__FACES__", faces, "__DARK__", h.Dark.CSS(), "__LIGHT__", h.Light.CSS(), "__PRINT__", h.Print.CSS(), "__FAMILY__", t.Font.Family, "__FONT__", fam)
	css := r.Replace(cssTemplate) + lightboxStyle() + vizCSS + queryCSS + filtersCSS
	if Next() {
		css += airCSS
	}
	return css, nil
}

// Light mode values: docs/STYLE.md "Light mode, for docs".
// Corners go through two roles only: --r-card (panels, cards, tiles, details) and --r-control (buttons,
// chips, tags, code). Both are 0: Docket is square (Asif 2026-12-13: "for docket let's do square").
// Only true circles (dots, avatars) keep 50%. Write a new corner as var(--r-card|--r-control), never px.
const cssTemplate = `
__FACES__:root{__LIGHT__;
--font:__FONT__;--mono:ui-monospace,Menlo,monospace;
--r-card:0;--r-control:0}
@media (prefers-color-scheme: dark){:root:not([data-theme="light"]){__DARK__}}
:root[data-theme="dark"]{__DARK__}
*{box-sizing:border-box}
html{-webkit-text-size-adjust:100%}
body{margin:0;background:var(--bg);color:var(--body);font:16px/1.5 var(--font);padding:22px 16px 48px;overflow-wrap:break-word}
/* phones: break-word does not shrink a table cell or a grid item, so a long URL or command set the page width; anywhere does */
@media(max-width:640px){body{overflow-wrap:anywhere}.md table{overflow-wrap:break-word}}
.wrap{max-width:1280px;margin:0 auto;display:flex;flex-direction:column;gap:22px}
h1,h2,h3{color:var(--fg);font-weight:600;letter-spacing:-.03em;margin:0;line-height:1.1}
h1{font-size:clamp(2rem,4vw,3rem);letter-spacing:-.05em}
h2{font-size:1.45rem;display:flex;gap:12px;align-items:baseline;flex-wrap:wrap}
h2 small{font-size:.8rem;font-weight:400;letter-spacing:0;color:var(--muted)}
p{margin:0}
b{color:var(--fg);font-weight:600}
.top{display:flex;align-items:center;justify-content:space-between;gap:16px;flex-wrap:wrap}
.mark{height:26px;width:auto}
.eyebrow{font-size:.9rem;color:var(--muted)}
.lede{font-size:1.1rem;max-width:90ch;color:var(--fg)}
.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:8px}
.tile{background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);padding:7px 14px}
.tile b{display:block;font-size:1.6rem;line-height:1.15;font-weight:600;letter-spacing:-.04em;color:var(--fg)}
.tile.hot b{color:var(--accent-ink)}
.tile span{color:var(--muted);font-size:.9rem}
.tile{position:relative}
.tileicon{position:absolute;right:14px;top:12px;color:var(--muted)}
.tileicon svg{width:44px;height:44px}
.tile.hot .tileicon{color:var(--accent)}
.hours{display:flex;gap:6px;flex-wrap:wrap}
.hr{display:flex;flex-direction:column;align-items:center;gap:2px;min-width:64px;padding:8px 6px;background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);color:var(--fg)}
.hr .hl{font-size:.8rem;color:var(--muted)}
.hr svg.wx{width:28px;height:28px}
.hr b{font-size:1.05rem;font-weight:600}
.hr .hrain{font-size:.8rem;color:var(--muted)}
.hr.hot{border-color:var(--accent);color:var(--accent-ink)}
.hr.hot b,.hr.hot .hrain,.hr.hot .hl{color:var(--accent-ink)}
.stats{display:flex;flex-wrap:wrap;align-items:center;gap:4px 12px;font-size:1.15rem;color:var(--body)}
.stats .stat{color:var(--body);text-decoration:none;display:inline-flex;align-items:center;gap:6px}
.stats .stat b{color:var(--fg);font-weight:600}
.stats a.stat{border-bottom:1px solid var(--line)}
.stats a.stat:hover{border-bottom-color:var(--accent)}
.stats .stat.hot b{color:var(--accent-ink)}
.stats .sep{color:var(--muted)}
@media (max-width:640px){.stats{gap:20px 20px}.stats .sep{display:none}.stats a.stat{position:relative}.stats a.stat:not(.spk)::after{content:"";position:absolute;left:-6px;right:-6px;top:-10px;bottom:-9px}}
.stats .staticon svg{width:22px;height:22px;display:block;color:var(--muted)}
.wxline{font-size:1.05rem;color:var(--fg);max-width:72ch}
.wxs{position:relative;height:196px;padding:0 30px;color:var(--fg)}
.wxicons,.wxplot,.wxaxis{position:absolute;left:30px;right:30px}
.wxicons{top:0;height:26px}
.wxplot{top:62px;bottom:48px}
.wxaxis{bottom:0;height:20px}
.wxplot svg{position:absolute;inset:0;width:100%;height:100%;overflow:visible}
.wxpath{fill:none;stroke:var(--fg);stroke-width:2;vector-effect:non-scaling-stroke;stroke-linecap:round;stroke-linejoin:round}
.wxgrid{stroke:var(--line);stroke-width:1;vector-effect:non-scaling-stroke;opacity:.6}
.wxnow{stroke:var(--muted);stroke-width:1;stroke-dasharray:3 3;vector-effect:non-scaling-stroke}
.wxband{fill:var(--accent);fill-opacity:.16}
.wxdot{position:absolute;width:11px;height:11px;margin:-5.5px 0 0 -5.5px;border-radius:50%;background:var(--accent);border:2px solid var(--bg);box-sizing:content-box}
.wxm{position:absolute;transform:translate(-50%,-100%);margin-top:-9px;font-size:.9rem;font-weight:600;color:var(--fg);white-space:nowrap}
.wxm.below{transform:translate(-50%,0);margin-top:9px}
.wxm.now{color:var(--accent-ink)}
.wxm.wx-start{transform:translate(-6px,-100%)}.wxm.wx-end{transform:translate(calc(-100% + 6px),-100%)}
.wxm.below.wx-start{transform:translate(-6px,0)}.wxm.below.wx-end{transform:translate(calc(-100% + 6px),0)}
.wxm.wxm.side-l{transform:translate(calc(-100% - 10px),-50%);margin-top:0}.wxm.wxm.side-r{transform:translate(10px,-50%);margin-top:0}
.wxm.wxm.side-u{margin-top:-30px}
.wxi{position:absolute;top:0;transform:translateX(-50%);color:var(--fg)}
.wxi.wx-start{transform:none}.wxi.wx-end{transform:translateX(-100%)}
.wxi svg{width:24px;height:24px;display:block}
.wxaxis span{position:absolute;top:0;transform:translateX(-50%);font-size:.8rem;color:var(--muted);white-space:nowrap}
@media screen and (max-width:560px){.wxaxis .thin{display:none}}
.wxaxis .wx-start{transform:none}.wxaxis .wx-end{transform:translateX(-100%)}
.wxlegend{font-size:.8rem;color:var(--muted);display:flex;align-items:center;gap:8px}
.wxlegend i{width:18px;height:10px;border-radius:var(--r-control);background:var(--accent);opacity:.16;display:inline-block}
section{display:flex;flex-direction:column;gap:7px;min-width:0}
details{background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);overflow:hidden}
details[open]{border-color:var(--accent)}
.rcpt{display:flex;flex-direction:column;background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);padding:14px 22px}
.rcpt .rl{display:flex;align-items:baseline;gap:10px;padding:7px 0;font-size:.95rem;color:var(--body)}
.rcpt .rl small{font-size:.8rem;color:var(--muted)}
.rcpt .rl i{flex:1;min-width:16px;border-bottom:1px dotted var(--muted);transform:translateY(-4px)}
.rcpt .rl b{font-weight:600;color:var(--fg);font-variant-numeric:tabular-nums;white-space:nowrap}
.rcpt .rl.sum{border-top:1px solid var(--fg);margin-top:8px;padding-top:12px;font-size:1.2rem;letter-spacing:-.02em;color:var(--fg)}
summary{list-style:none;cursor:pointer;display:grid;grid-template-columns:2.2rem minmax(0,1fr) auto 1.2rem;gap:12px;align-items:center;padding:7px 16px}
summary::-webkit-details-marker{display:none}
summary .n{font-weight:600;color:var(--accent-ink);font-size:1.1rem}
summary .t{color:var(--fg);font-weight:600}
summary .t em{font-style:normal;font-weight:400;color:var(--muted)}
summary .chev{color:var(--muted);transition:transform .15s}
details[open] summary .chev{transform:rotate(90deg)}
@media(prefers-reduced-motion:reduce){summary .chev{transition:none}}
.chips{display:flex;flex-wrap:wrap;gap:8px;margin:0 0 14px}
.chip{font:inherit;font-size:.85rem;font-weight:600;padding:5px 12px;border-radius:var(--r-card);border:1px solid var(--line);background:transparent;color:var(--body);cursor:pointer}
.chip b{color:var(--muted);font-weight:600;margin-left:4px}
.chip[aria-pressed="true"]{background:var(--accent-fill,var(--accent));border-color:var(--accent-fill,var(--accent));color:#fff}
.chip[aria-pressed="true"] b{color:#fff}
.tagpill{display:inline-block;font-size:.72rem;font-weight:500;padding:1px 8px;border-radius:var(--r-card);background:var(--soft);color:var(--accent-ink);vertical-align:middle;margin-left:6px}
details[hidden]{display:none}
.pill{font-size:13px;font-weight:500;line-height:18px;padding:4px 12px;border-radius:var(--r-card);white-space:nowrap;background:var(--soft);color:var(--accent-ink);max-width:26ch;overflow:hidden;text-overflow:ellipsis}
.pill.done{background:color-mix(in srgb,var(--good) 12%,transparent);color:var(--good)}
.pill.hold{background:color-mix(in srgb,var(--muted) 14%,transparent);color:var(--muted)}
.body{padding:0 16px 10px calc(2.2rem + 28px);display:grid;grid-template-columns:repeat(auto-fit,minmax(min(260px,100%),1fr));gap:8px 28px}
.body>div{min-width:0}
.body h4{margin:0 0 4px;font-size:.75rem;letter-spacing:.08em;text-transform:uppercase;color:var(--muted);font-weight:600}
.body ul,.card ul{margin:0;padding-left:18px} .body li,.card li{margin-bottom:3px}
.body .wide{grid-column:1/-1}
.pickline{color:var(--fg);font-weight:600}
code{font-family:var(--mono);font-size:.82em;background:var(--soft);color:var(--accent-ink);padding:1px 5px;border-radius:var(--r-control);word-break:break-all}
.shot{background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);padding:10px 14px;margin:0}
.shot-h{display:flex;flex-wrap:wrap;align-items:baseline;gap:4px 12px;margin-bottom:12px}.shot-h h3{margin:0}
.shot-h .sub{color:var(--muted)}.shot-h .when{margin-left:auto;color:var(--muted);font-variant-numeric:tabular-nums;font-size:.9em}
.ba{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(420px,100%),1fr));gap:12px}
.shot figure{margin:0;min-width:0}.shot figcaption{font-size:.75rem;letter-spacing:.06em;text-transform:uppercase;color:var(--muted);font-weight:600;margin-bottom:6px}
.shot figcaption.aft{color:var(--accent-ink)}
.shot video{max-height:460px;width:auto;max-width:100%}
.shot img{width:100%;max-height:640px;object-fit:contain;object-position:top;background:#fff}
.shot img,.shot video{display:block;height:auto;border:1px solid var(--line);border-radius:var(--r-card);background:#000}.shot img{background:#fff}
.shot .clip{margin-top:12px}.shot ul{margin:12px 0 0}.shot .miss{color:var(--muted);font-style:italic;margin:10px 0 0}
@media (min-width:1100px){.shot:has(.clip){display:grid;grid-template-columns:minmax(0,2fr) minmax(0,1fr);gap:0 16px;align-items:start}.shot:has(.clip)>.shot-h,.shot:has(.clip)>ul,.shot:has(.clip)>.miss{grid-column:1/-1}.shot:has(.clip)>.clip{margin-top:0}}
@media print{.shot video{display:none}}
.grid2{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(380px,100%),1fr));gap:10px}
.card{background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);padding:12px 16px;min-width:0}
.card h3{font-size:1.05rem;margin-bottom:5px}
table{border-collapse:collapse;width:100%;font-size:.92rem}
td,th{text-align:left;padding:5px 8px;border-bottom:1px solid var(--line);vertical-align:top}
th{font-size:.72rem;letter-spacing:.08em;text-transform:uppercase;color:var(--muted);font-weight:600}
.scroll{overflow-x:auto;max-width:100%}
.plain{margin:0;padding-left:20px} .plain li{margin-bottom:4px}
.reply{display:flex;gap:12px;align-items:center;flex-wrap:wrap}
.reply pre{margin:0;flex:1;min-width:min(260px,100%);font:600 .95rem var(--mono);white-space:pre-wrap;background:var(--soft);color:var(--fg);padding:12px 14px;border-radius:var(--r-card)}
button.copy{font:500 .875rem/24px var(--font);border:0;background:var(--accent-fill,var(--accent));color:#fff;border-radius:var(--r-control);padding:6px 16px;cursor:pointer}
.muted{color:var(--muted)}
.foot{font-size:.85rem;color:var(--muted)}
.tl{background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);padding:12px}
.tl svg{display:block;min-width:760px;width:100%;height:auto;font-family:var(--font)}
.tl text{font-size:13px;fill:var(--body)}
.tl .lane{fill:var(--fg);font-weight:600}
.tl .tick,.tl .shadelbl{fill:var(--muted);font-size:11px}
.tl .grid{stroke:var(--line);stroke-width:1}
.tl .laneline{stroke:var(--muted);stroke-width:1}
.tl .shade{fill:var(--soft)}
.tl .conn{stroke:var(--muted);stroke-width:1}
.tl .d-you{fill:var(--accent)}
.tl .d-live{fill:var(--good)}
.tl .d-waiting{fill:var(--panel);stroke:var(--muted);stroke-width:2}
.fig{margin:0}
.fig img{display:block;width:100%;height:auto;border-radius:var(--r-card);border:1px solid var(--line)}
.fig figcaption{color:var(--muted);font-size:.9rem;margin-top:6px}
.gal{max-width:1400px}
.gal h1 b{color:var(--accent-ink)}
.gal h2{font-size:.75rem;font-weight:600;text-transform:uppercase;letter-spacing:.2em;color:var(--muted);margin-top:8px}
.gal-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(260px,100%),1fr));gap:16px}
.gcard{display:block;background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);overflow:hidden;color:var(--fg);text-decoration:none;transition:transform .12s,border-color .12s}
.gcard:hover{transform:translateY(-2px);border-color:var(--accent)}
@media(prefers-reduced-motion:reduce){.gcard{transition:none}.gcard:hover{transform:none}}
.gthumb{aspect-ratio:16/10;background:var(--bg);overflow:hidden;border-bottom:1px solid var(--line)}
.gthumb img,.gthumb video{width:100%;height:100%;object-fit:cover;object-position:top;display:block}
.gblank{width:100%;height:100%}
.gmeta{display:flex;justify-content:space-between;padding:10px 12px 0;font-size:.7rem;letter-spacing:.12em;text-transform:uppercase;color:var(--muted)}
.gt{padding:4px 12px 12px;font-size:.9rem;font-weight:600;line-height:1.3}
.gcard:hover .gt{color:var(--accent-ink)}
.md-fm{display:flex;flex-wrap:wrap;gap:4px 18px;font-size:.8rem;color:var(--muted)}
.md-fm .own{font-size:.72rem;opacity:.75}
.md-fm span b{color:var(--accent-ink);font-weight:600;text-transform:uppercase;letter-spacing:.06em;font-size:.72rem;margin-right:6px}
.md{width:100%;max-width:920px;margin-inline:auto;display:flex;flex-direction:column;gap:10px}
.md h1{font-size:clamp(1.8rem,3.5vw,2.4rem)}
.md h2{font-size:1.45rem;margin-top:24px;margin-bottom:4px}
.md h3{font-size:1.15rem;margin-top:12px}
.md h4,.md h5,.md h6{color:var(--fg);font-size:1rem;margin:0}
.md ul,.md ol{margin:0;padding-left:22px}.md li{margin-bottom:2px}
a{color:var(--accent-ink);font-weight:500;text-decoration:none}
a:hover{text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:3px}
.md a{color:var(--accent-ink);font-weight:500;text-decoration:none}
.md img{max-width:100%;max-height:520px;width:auto;object-fit:contain;height:auto;border-radius:var(--r-card);border:1px solid var(--line)}
.md hr{border:0;border-top:1px solid var(--line);width:100%;margin:2px 0}
.md blockquote{margin:0;padding:2px 16px;border-left:3px solid var(--accent);color:var(--muted)}
.md pre{margin:0;background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);padding:12px 14px;overflow-x:auto;font:.85rem/1.5 var(--mono);color:var(--fg)}
.md pre code{background:none;color:inherit;padding:0;font-size:inherit;word-break:normal}
.md-jsx{background:var(--soft);border:1px dashed var(--accent);border-radius:var(--r-card);padding:10px 14px;font:.85rem/1.5 var(--mono);color:var(--accent-ink);white-space:pre-wrap;overflow-wrap:anywhere}
.md table{display:block;overflow-x:auto}
.wrap.full{max-width:none}
.wrap:has(>.md:not(.wide))>.top{max-width:920px;width:100%;margin-inline:auto}
.md video{max-height:520px;max-width:100%}
@media (min-width:1000px){section:has(>.shot){display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}section:has(>.shot)>h2{grid-column:1/-1}section:has(>.shot)>.shot:has(.ba figure+figure){grid-column:1/-1}}
.nav{display:flex;flex-wrap:wrap;gap:6px 18px}
.nav a{color:var(--accent-ink);font-weight:500;text-decoration:none}
.mails{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(640px,100%),1fr));gap:16px;align-items:start}
.mailfig{margin:0;background:#fff;border:1px solid var(--line);border-radius:var(--r-card);overflow:hidden;min-width:0}
.mailfig figcaption{padding:8px 12px;font-size:.8rem;color:var(--body);background:var(--panel);border-bottom:1px solid var(--line)}
.mail{overflow-x:auto}
[hidden]{display:none!important}
@media screen{.notes-sec{display:none}}
.tip{cursor:help}
.tip-inline{border-bottom:1px dotted var(--accent-ink)}
.tip-box:hover,.tip-box:focus-visible{outline:1px dotted var(--muted);outline-offset:2px}
.tip:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.tl .tip:hover text,.tl .tip:focus text{text-decoration:underline dotted}
#tip{position:absolute;top:0;left:0;z-index:50;max-width:min(360px,calc(100vw - 16px));background:var(--tipbg);border:1px solid var(--tipline);border-radius:0;box-shadow:0 2px 6px rgba(0,0,0,.08),0 4px 34px rgba(0,0,0,.08);padding:4px 9px;font-size:13px;line-height:20px;color:var(--body);font-family:var(--font);font-weight:400;text-transform:none;letter-spacing:0;white-space:normal}
#tip .tp{display:block}
#tip .tp+.tp{margin-top:6px}
#tip a{color:var(--accent-ink);text-decoration:underline;word-break:break-all}
#tip::before,#tip::after{content:"";position:absolute;pointer-events:none}
#tip::after{left:calc(var(--tx,50%) - 7px);width:14px;height:8px;background:var(--tipbg)}
#tip::before{left:calc(var(--tx,50%) - 8px);width:16px;height:9px;background:var(--tipline)}
#tip[data-side=below]::after{top:-7px;clip-path:polygon(50% 0,100% 100%,0 100%)}
#tip[data-side=below]::before{top:-9px;clip-path:polygon(50% 0,100% 100%,0 100%)}
#tip[data-side=above]::after{bottom:-7px;clip-path:polygon(0 0,100% 0,50% 100%)}
#tip[data-side=above]::before{bottom:-9px;clip-path:polygon(0 0,100% 0,50% 100%)}
@media (max-width:640px){summary{grid-template-columns:1.6rem minmax(0,1fr) 1rem}summary .pill{display:none}.body{padding:0 16px 16px}.grid2{grid-template-columns:1fr}}
@media print{
.chips{display:none}
details[hidden]{display:block}
.tagpill{background:#fff;color:#000;border:1pt solid #000;border-radius:var(--r-control);padding:0 5px}
@page{size:Letter;margin:0.4in}
:root:root:root{__PRINT__}
html,body{background:#fff!important;color:#000}
body{font-size:9.5pt;line-height:1.35;padding:0;-webkit-print-color-adjust:economy;print-color-adjust:economy}
.wrap{max-width:none;width:100%;gap:12px}
header{gap:6px!important}
h1{font-size:20pt}
h2{font-size:12pt;gap:8px;border-bottom:1.5pt solid #000;padding-bottom:5pt;margin:14pt 0 5pt;break-after:avoid}
h2 small{font-size:8.5pt;color:#444}
.lede{font-size:10.5pt;max-width:none}
.mark{height:18px} /* full color in PDFs too (2026-11-17); a mono printer renders it gray on its own */
.eyebrow{color:#000}
section{gap:6px}
.tiles{display:flex;flex-wrap:nowrap;gap:8px}
.tile{flex:1 1 0;min-width:0;padding:6px 8px;border:1pt solid #000;border-radius:var(--r-control);background:#fff;break-inside:avoid}
.tile b{font-size:17pt;color:#000}
.tile span{color:#222;font-size:8.5pt}
.tile.hot{border:3pt solid #000}
.hr{border:1pt solid #000;background:#fff;color:#000;break-inside:avoid}.hr.hot{border:2.5pt solid #000}.hr .hl,.hr .hrain,.hr.hot b,.hr.hot .hrain,.hr.hot .hl{color:#000}.tileicon{color:#000}
.tile.hot b{font-weight:800}
.stats{font-size:10.5pt}.stats a.stat{border:0}.stats .stat.hot b{font-weight:800}
.wxpath{stroke:#000}.wxgrid{stroke:#999}.wxnow{stroke:#000}.wxband{fill:#000;fill-opacity:.12}.wxdot{background:#000;border-color:#fff}.wxm.now,.wxm{color:#000}.wxs{height:150px}.wxplot{top:50px;bottom:40px}.wxlegend i{background:#000}
details,.card,.tl{break-inside:avoid;background:#fff;border:1pt solid #000;border-radius:var(--r-control);overflow:visible}
details::details-content{content-visibility:visible;display:block;height:auto}
summary{padding:5px 8px;gap:8px;grid-template-columns:1.6rem minmax(0,1fr) auto}
summary::-webkit-details-marker,summary::marker{display:none;content:""}
summary .chev{display:none}
summary .n,summary .t{color:#000}
summary .t em{color:#333}
.pill,.pill.done,.pill.hold{background:#fff;color:#000;border:1pt solid #000;border-radius:var(--r-control);padding:1px 6px;max-width:none;overflow:visible;text-overflow:clip;white-space:normal}
.pill.done{font-weight:600}
.pill.hold{font-style:italic;border-style:dashed}
.body{padding:0 8px 6px calc(1.6rem + 16px);gap:4px 16px;grid-template-columns:repeat(auto-fit,minmax(200px,1fr))}
.body h4{color:#000;font-size:7.5pt}
.body li,.card li{margin-bottom:1px}
.grid2{grid-template-columns:1fr 1fr;gap:8px}
.card{padding:6px 10px}
code{background:#fff;color:#000;border:.5pt solid #777}
table{font-size:9pt}
tr{break-inside:avoid}
td,th{padding:3px 6px;border-bottom:.5pt solid #000}
th{color:#000;border-bottom:1pt solid #000}
.scroll{overflow:visible}
.reply pre{background:#fff;color:#000;border:1pt solid #000;padding:6px 8px}
button.copy,#tip,.tipbody{display:none!important}
.tip-inline{border-bottom:0}
.tip,.tip-box{cursor:auto}
.tl{padding:6px}
.tl svg{min-width:0}
.tl text{fill:#000}
.tl .d-you,.tl .d-live{fill:#000}
.tl .d-waiting{fill:#fff;stroke:#000}
.tl .shade{fill:#e6e6e6}
.tl .grid,.tl .laneline,.tl .conn{stroke:#777}
.foot{color:#222}
.fig img{border:0;margin:0 auto;width:auto;max-width:100%;max-height:9in}
.gal-grid{display:block}.gcard{break-inside:avoid;margin-bottom:8px;border:.5pt solid #000}
.md pre,.md-jsx{background:#fff;color:#000;border:.5pt solid #000}
.md blockquote{border-left-color:#000;color:#222}
.notes-sec{display:flex;break-inside:avoid}
.notes{display:flex;flex-direction:column}
.ruled{height:0.3in;border-bottom:.5pt solid #000}
}
`

// Relative urls the home pages use for the Switzer fonts; FontFiles holds the bytes served there.
const (
	FontURLRegular  = "assets/switzer-400.ttf"
	FontURLSemibold = "assets/switzer-600.ttf"
)

// CSSLinkedFonts is CSS() with the fonts as relative file urls instead of data: URIs. Only for pages at the
// served root (the two home pages); every other page stays self-contained.
func CSSLinkedFonts() (string, error) { return buildCSSWith(true) }

// FontFiles maps a served path (relative to the served dir) to the font bytes that path must hold.
// A font that is not installed is left out, and the page falls back to the system stack.
func FontFiles() (map[string][]byte, error) {
	out := map[string][]byte{}
	for p, n := range map[string]string{FontURLRegular: "Switzer-Regular.ttf", FontURLSemibold: "Switzer-Semibold.ttf"} {
		if b, ok := readFont(n); ok {
			out[p] = b
		}
	}
	return out, nil
}

// HaveFonts reports whether the Switzer files are installed, so a home page knows to preload them.
func HaveFonts() bool {
	_, ok := readFont("Switzer-Regular.ttf")
	return ok
}

// FontPreload is the <link> that starts the 400 weight early (empty when the font is not installed).
func FontPreload() string {
	if !HaveFonts() {
		return ""
	}
	return `<link rel="preload" as="font" type="font/ttf" crossorigin href="` + FontURLRegular + `">`
}
