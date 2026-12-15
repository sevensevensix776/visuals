package doc

// vizCSS styles the data blocks (charts, data tables, sparklines, the as-of line). It is part of every page's
// stylesheet (buildCSS), so `page render` and `page md` share it.
//
// Series colours (dataviz skill, validate_palette.js, 2026-11-23):
//
//	light on #f4f3ee: #776bce,#eb6834,#1baf7a,#eda100 — every gate passes; contrast WARN on 2-4, so the
//	  chart always carries a legend, direct end labels and the Table view (the skill's relief rule).
//	dark on #1a1a19:  #9085e9,#d95926,#199e70,#c98500 — every gate passes, all four >= 3:1.
//
// The 776 violet is slot 1, so a one-series chart is in the brand colour.
const vizCSS = `
:root{--s1:#776bce;--s2:#eb6834;--s3:#1baf7a;--s4:#eda100}
@media (prefers-color-scheme: dark){:root:not([data-theme="light"]){--s1:#9085e9;--s2:#d95926;--s3:#199e70;--s4:#c98500}}
:root[data-theme="dark"]{--s1:#9085e9;--s2:#d95926;--s3:#199e70;--s4:#c98500}
.s1{--c:var(--s1)}.s2{--c:var(--s2)}.s3{--c:var(--s3)}.s4{--c:var(--s4)}
.chart,.dt{margin:0;background:var(--panel);border:1px solid var(--line);border-radius:var(--r-card);padding:10px 14px 8px;display:flex;flex-direction:column;gap:8px;min-width:0}
.ctitle{font-weight:600;color:var(--fg);font-size:.95rem}
.clegend{display:flex;flex-wrap:wrap;gap:4px 14px;font-size:.82rem;color:var(--body)}
.clegend span{display:inline-flex;align-items:center;gap:6px}
.clegend i{width:12px;height:12px;border-radius:var(--r-control);background:var(--c)}
.cbody{display:grid;grid-template-columns:auto minmax(0,1fr) auto;grid-template-rows:220px auto;margin-top:6px;font-size:.72rem}
.cy{position:relative;width:3.2em;font-size:.72rem;color:var(--muted);font-variant-numeric:tabular-nums}
.cy span{position:absolute;right:8px;transform:translateY(50%);line-height:1}
.cplot{position:relative;min-width:0}
.cgl{position:absolute;left:0;right:0;border-top:1px solid var(--line)}
.cgl.zero{border-top-color:var(--muted)}
.clines{position:absolute;inset:0;width:100%;height:100%;overflow:visible}
.clines polyline{fill:none;stroke:var(--c);stroke-width:2;stroke-linejoin:round;stroke-linecap:round}
.cbars{position:absolute;inset:0;display:flex}
.cbg{flex:1;position:relative;display:flex;gap:2px;min-width:0;justify-content:center}
.cbg::before,.cbg::after{content:"";flex:0 1 16%}
.cb{flex:1;position:relative;max-width:44px}
.cb i{position:absolute;left:0;right:0;background:var(--c);border-radius:var(--r-control) var(--r-control) 0 0}
.chits{position:absolute;inset:0;display:flex}
.chit{flex:1;position:relative;outline:none;cursor:crosshair}
.chit::before{content:"";position:absolute;top:0;bottom:0;left:50%;border-left:1px solid var(--muted);opacity:0}
.chart-bar .chit::before{left:0;right:0;border:0;background:var(--fg)}
.chit:hover::before,.chit:focus-visible::before,.chit[aria-describedby]::before{opacity:.35}
.chart-bar .chit:hover::before,.chart-bar .chit:focus-visible::before,.chart-bar .chit[aria-describedby]::before{opacity:.06}
.cdot{position:absolute;left:50%;width:9px;height:9px;margin:0 0 -4.5px -4.5px;border-radius:50%;background:var(--c);box-shadow:0 0 0 2px var(--panel);opacity:0}
.chit:hover .cdot,.chit:focus-visible .cdot,.chit[aria-describedby] .cdot,.chit.last .cdot{opacity:1}
.cend{position:relative;min-width:0;width:var(--endw,6em);font-size:.75rem;color:var(--body);padding-left:8px}
.cend span{position:absolute;left:8px;transform:translateY(50%);white-space:nowrap;line-height:1;display:flex;align-items:center;gap:4px}
.cend span::before{content:"";width:8px;height:2px;background:var(--c);border-radius:var(--r-control)}
.cxl{display:flex;color:var(--muted)}
.cxl span{flex:1;min-width:0;text-align:center;white-space:normal;overflow-wrap:normal;padding-top:4px}.cxl{overflow-x:hidden;overflow-x:clip}
.ctt{display:flex;flex-direction:column;gap:2px;min-width:140px}
.ctt b{color:var(--fg)}
.ctr{display:flex;align-items:center;gap:6px}
.ctr i{width:10px;height:10px;border-radius:var(--r-control);background:var(--c)}
.ctr em{font-style:normal;margin-left:auto;padding-left:12px;color:var(--fg);font-variant-numeric:tabular-nums;font-weight:600}
.ctab summary{display:inline-block;cursor:pointer;font-size:.8rem;color:var(--muted);padding:0;list-style:none}
.ctab summary::-webkit-details-marker{display:none}
.ctab summary::before{content:"\25B8  "}.ctab[open] summary::before{content:"\25BE  "}
.chart details.ctab,.chart details.ctab[open]{background:none;border:0;border-radius:0;overflow:visible}
.ctab table{margin-top:6px;font-size:.85rem}
.num{text-align:right;font-variant-numeric:tabular-nums}
.asof{font-size:.75rem;color:var(--muted)}
.dataerr{font-size:.9rem;color:var(--fg);border-left:3px solid var(--bad);padding:6px 10px}
.dataempty{font-size:.9rem;color:var(--muted);padding:6px 0}
.dtf{font:inherit;font-size:.9rem;padding:7px 10px;border:1px solid var(--line);border-radius:var(--r-card);background:var(--bg);color:var(--fg);max-width:280px;width:100%}
.dtw{max-height:none}
.dt table{font-size:.9rem}
.dt th{padding:0;position:sticky;top:0;background:var(--panel)}
.dt th button{font:inherit;letter-spacing:inherit;text-transform:inherit;color:inherit;background:none;border:0;padding:8px;cursor:pointer;width:100%;text-align:inherit;white-space:nowrap}
.dt th button:hover{color:var(--fg)}
.dt th[aria-sort=ascending] button::after{content:" \25B4"}.dt th[aria-sort=descending] button::after{content:" \25BE"}
.dt td:first-child,.dt th:first-child{position:sticky;left:0;background:var(--panel);z-index:1}
.dt tr[hidden]{display:none}
.dt td:not(.num):not(:first-child){min-width:10em}
.cxl span:first-child{text-align:left}.cxl span:last-child{text-align:right;display:flex;justify-content:flex-end}
.spark{display:block;width:100%;height:26px;margin-top:6px;overflow:visible}
.spark polyline{fill:none;stroke:var(--s1);stroke-width:2;stroke-linejoin:round;stroke-linecap:round}
.tile.hot .spark polyline{stroke:var(--accent)}
.sparkbar{width:96px;height:20px;margin:0}
.sparkbar rect{fill:var(--s1)}
.datablocks{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,420px),1fr));gap:14px}
@media (max-width:560px){.cbody{grid-template-rows:180px auto}.cxl span.odd{visibility:hidden}.cend{width:0;padding:0;overflow:hidden;visibility:hidden}.chart,.dt{padding:12px 10px 8px}}
@media print{.chart,.dt{border:1pt solid #000;background:#fff;break-inside:avoid}.dtf,.ctab summary{display:none}.ctab{display:block}.chart details.ctab>*{display:block}.clines polyline{stroke-width:1.5}.dt th,.dt td:first-child{position:static;background:#fff}}
`

// queryCSS: the copy-a-link "#" on titled charts and tables, the grey Other series, the target highlight, and the
// closed "How this was counted" under a query-backed block.
const queryCSS = `
.so{--c:var(--muted)}
.ctitle{display:flex;align-items:baseline;gap:8px}
.ctitle>span{flex:1;min-width:0}
.clink{flex:none;color:var(--muted);text-decoration:none;font-weight:500;padding:0 4px;border-radius:var(--r-control);opacity:.55}
.clink:hover,.clink:focus-visible{opacity:1;color:var(--fg)}
.clink[data-copied]::after{content:" copied";font-size:.75rem}
.chart:target,.dt:target{outline:2px solid var(--s1);outline-offset:2px}
.chart,.dt{scroll-margin-top:16px}
.howq summary{display:inline-block;cursor:pointer;font-size:.75rem;color:var(--muted);list-style:none;padding:0}
.howq summary::-webkit-details-marker{display:none}
.howq summary::before{content:"\25B8  "}.howq[open] summary::before{content:"\25BE  "}
.chart details.howq,.chart details.howq[open],.dt details.howq,.dt details.howq[open]{background:none;border:0;border-radius:0;overflow:visible;padding:0;margin:0}
.howq pre{margin:6px 0 0;font-size:.75rem;white-space:pre-wrap;word-break:break-word;max-width:100%}
.howqnote{font-size:.75rem;color:var(--muted);margin-top:4px}
@media print{.clink{display:none}.howq{display:block}.howq>*{display:block}}
`
