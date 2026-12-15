# page
`page` turns Markdown or a JSON spec into one self-contained HTML page. It can also publish pages to **Docket**, a local folder of rendered pages (the address is set with `DOCKET_URL`, default `http://localhost/`). The command is `page`.
Turns a JSON spec into one self-contained HTML page in the 776 look. The author writes only data. The colours, font, mark, wide layout, accordions and light/dark modes come from the binary, so every page looks the same.

Built for reports, reviews and catch-up pages that an AI assistant writes for a person to read. The output is one file: fonts are base64 when installed, the mark is inline SVG, no external URL.

## Use

```bash
page example > spec.json          # a full example, every kind
page check spec.json              # every error listed with its path; exit 1 on failure
page render spec.json -o out.html # runs check first; prints path and size
page open out.html                # Google Chrome
```

Install: `./install.sh` builds `bin/page` and links it to `~/.local/bin/page`. Rebuild by hand: `cd page && go generate ./... && go build -o ../bin/page .`

`go generate` copies the theme and mark from `theme/` and `infographic/assets/` into `page/doc/assets/` so the binary embeds them. Fonts are not embedded: `page` looks for Switzer at run time (see [`../theme/fonts/README.md`](../theme/fonts/README.md)) and uses the system font when it is missing. Change the look in `theme/776.json` (dark colours, font) or `doc/style.go` (light colours, from `docs/STYLE.md`), never in a spec.

**Library.** The renderer is the Go package `visuals/page/doc` (every `.go` file named below lives in `doc/` unless it is a CLI command); the `page` binary is a thin CLI over it. A Go program renders a doc in process with `doc.Render(md, doc.Options{Name, Src})`, which prints the same bytes as `page md`. `doc/testdata/golden/*.html` freezes the full output of every block; `go test ./doc` fails on any byte change, and `go test ./doc -run TestGolden -update` rewrites them after an intended change. The tests run with no font installed, so the golden files hold no font.

## Spec

Text fields take three marks only: `**bold**`, `` `code` `` and `[[visible text|context text]]`. All other markup shows as text.

## Context popovers

Hover or tap for more context. Two ways to add it:

- **Inline:** `[[cent|Compared as exact decimals. **12 of 12** matched.]]` in any text field that takes bold and code (lede, note, sub, pick, why, example, risk, proof, body_md, list items, table cells, pill, foot). The visible text gets a dotted underline. The context takes `**bold**`, `` `code` `` and `https://` links; any other URL (`javascript:`, `http:`) stays plain text. Do not wrap a `[[...]]` inside `**bold**`, and do not nest them.
- **`detail`** (a string, or a list of strings for paragraphs) on a tile, on a timeline event, and on a table row via `row_details[]` (one entry per row, `""` for none; also works for a table inside an accordion). On the pill of an accordion or decision item use `pill_detail`. These show a dotted outline on hover and `cursor: help`.

Hover opens the popover (desktop). Click or tap pins it; click again, click outside, or press Esc to close. Tab to a trigger to open it, Enter to pin. The popover stays inside the viewport and flips above when there is no room below. It is one small inline script; nothing loads from outside. A pill is hidden on narrow phones, so keep anything essential out of `pill_detail`.

`page check` also enforces evidence (`evidence.go`): a .png/.mp4 named anywhere on the page must be shown on it (a shot, or `![](file.png)`), and each open decision must carry one real item (a number, link, `code` or a proper name).

`page check` rejects an unclosed `[[`, a `[[` with no `|`, empty text or context, and a nested `[[`, with the path of the field.

Top level (`"v": 1` required):

| Field | Notes |
|---|---|
| `title` | Browser tab title, 2-4 words |
| `eyebrow`, `heading`, `lede` | Small label, big heading, intro line |
| `tiles[]` | `{value, label, hot, detail}`; `hot` turns the number purple. Use it for the one thing to look at first |
| `sections[]` | `{heading, note, kind, ...}` |
| `foot` | Last line |
| `dense` | `true` packs the first screen: a half-size heading, and Expand all sits on the first section's own line. Off by default |

Section kinds:

| Kind | Fields |
|---|---|
| `decisions` | `items[] {title, sub, pick, state: open\|done\|hold, why[], example[], risk, proof[], open, pill_detail}`; optional `reply {text}` adds a copy-reply box. `pick` is required. Rows are closed unless `open: true` |
| `accordion` | `items[] {title, sub, pill, pill_detail, body_md[], table {columns, rows, row_details}, open}` |
| `table` | `columns[]`, `rows[][]`, `row_details[]` |
| `list` | `items[]` strings |
| `cards` | `items[] {title, body_md[]}`, two across |
| `notes` | `lines` (1-40, default 8). Ruled blank writing lines. Print only: hidden on screen |
| `hours` | `items[] {label, icon, temp, rain, hot}`. One cell per hour: time, a weather icon (`clear-day`, `clear-night`, `partly-cloudy`, `cloudy`, `drizzle`, `rain`, `thunder`, `fog`, `wind`, `snow`), temperature, optional rain chance; `hot` draws the cell in the accent colour. A tile may also carry `icon` (same names), drawn large in its corner. Icons are embedded from `icons/weather/` by `go generate` |
| `wxstrip` | `line` (words above the strip), `now` (hour label of now), `items[]` (the hour cells, as `hours`), `fold`: `true` shows the words alone and the strip opens under them. Use it for a weather strip that should stay out of the way until opened |
| `receipt` | `items[] {label, value, note, sum}`. Dotted-leader lines (label, dots, value), like a receipt. `sum: true` is the total line: a rule above, larger type. Label and note take `**bold**` and `` `code` ``. Any theme can use it; the house theme draws it navy with gold accents |
| `timeline` | `lanes[]`, `start`, `end` (`HH:MM`), `shade[] {from, to, label}`, `events[] {lane, at, label, tone: you\|live\|waiting, detail}` |

Filter chips: a `decisions` section with `"filter_by": "tags"` shows one chip per tag over its items (each item carries `"tags": ["x"]`), with counts and an All chip. Each row gets a small pill per tag. Clicking a chip hides the other rows and puts the choice in the URL hash (`#tag=x`; `"filter_key": "domain"` makes it `#domain=x`); `"filter_tags": [...]` fixes the chip order and keeps a chip for a tag with no rows, so a link opens already filtered. Print shows every row and no chips. A second group combines with the first (for example Work / Home): `"facet_tags": ["Work", "Home"]` on the section, `"facet": "Home"` on each item, `"facet_key"` for its hash key (default `facet`). It has no All chip: press the lit chip again to clear it. Counts follow the other group's choice, and the last choice of every group is kept per viewer in `localStorage` (a hash in the URL wins).

Unknown keys are errors, so a typo like `itmes` fails instead of dropping content.

## Example

```json
{"v":1,"title":"Weekly Review","heading":"One decision waits.",
 "tiles":[{"value":"1","label":"decision","hot":true}],
 "sections":[{"heading":"Needs you","kind":"decisions","items":[
   {"title":"Ship the parser","pick":"Yes, deploy now","why":["12 of 12 samples parse."],"risk":"Fails closed."}]}]}
```

A full page is in `example.json`; screenshots of it are in `proof/` (light, dark, 390px phone).

## How a skill uses it

1. Write the spec JSON to the scratchpad.
2. `page render spec.json -o page.html`. Fix any errors it lists.
3. Read `page.html` in a headless browser if the page matters, then hand it over (publish as an artifact, or `page open`).

## CSS, Markdown, figures

- `page css` prints the full stylesheet (tokens, light/dark, every class, fonts as data URIs). `page render`, `page md` and `page index` all embed this same stylesheet; paste it in a `<style>` block to hand-write a page in the same look.
- `theme: 776 | house` in a doc's front matter picks the look: 776 (the work look, the default) or house (a personal look: cream, navy, gold, and a seal image of your choice). `brand: family` still works and means `theme: house`; `theme:` wins when both are set. An unknown theme is refused. A spec takes the same `"theme"` field.
- `page md --check FILE` checks a doc against DOC-SHAPE.md (exit 1 and a list of what is missing). `page md file.md [-o out.html]` renders Markdown: front matter as a small header, headings, lists, tables, fenced code, quotes, links, images. MDX/JSX tags (`<Figure ... />`, `import`/`export`) show as a plain box; raw HTML is escaped.
- `width: wide | narrow | sheet` in front matter, or `--width` (`doc.Options.Width`, which wins), sets the page width. `wide` is the default and the usual layout. `narrow` is a 680px reading column. `sheet` is a letter-paper page (8.5in, 0.4in margins). `narrow` and `sheet` never use the dashboard grid. An unknown width is refused.
- **PDF.** `page md file.md --pdf out.pdf` writes only the PDF, on US Letter, and never publishes to Docket (it does not go with `-o` or `--check`). In Go: `pdf.Render(ctx, md, doc.Options{Src})` from `visuals/page/doc/pdf`. It renders with `doc.Options{Print: true}`, then runs the installed Google Chrome headless (`--headless=new --no-pdf-header-footer`); without Chrome it stops with an error. A print page prints hover context in brackets after its words (a tile's under its label), opens every `:::more`, drops reply buttons and popover scripts, lets a long accordion or table cross a page, and does not split a card, tile, chart or table row (a block taller than a page still splits). Relative images are read from the doc's folder.
- **Image lightbox (every page):** click or Enter on a content image opens it full size. Esc, a click outside, or the close button shuts it; arrows step through the page's images; wheel or pinch zooms; double-click toggles fit and 100%. Icons under 48px and images inside a link to elsewhere are skipped. One inline script (`lightbox.go`), no outside loads.
- **`page md` syntax.** Beyond plain Markdown, `page md` reads six extensions. Each reads fine as plain Markdown on GitHub, and the tiles, accordion and hover reuse the HTML and CSS of `page render`. Sample: `testdata/page-md-extensions-sample.md`.
  1. Tiles: a `:::tiles` block, one `value | label` per line, `{hot}` at the line end.
     `:::tiles` / `12 | orgs flagged {hot}` / `3 | tickets open` / `:::`
  2. Callouts: GitHub alerts `> [!ASK]`, `[!RISK]`, `[!DONE]`, `[!NOTE]`. An ASK that holds the bold labels `**What happened**`, `**Proposal**`, `**Risk**`, `**Next**` shows the decision block (rule, big number, question, pick pill, rows, reply chips; optional `**Question:**`, `**Who:**`, `**When:**`); otherwise a plain ask callout.
     `> [!ASK]` / `> **What happened**: 12 rows flagged.` / `> **Proposal**: send them.` / `> **Risk**: double send.` / `> **Next**: say yes.`
  3. Hover note: `[[text|context]]`, the same output as `page render` (context takes bold, code, https links).
     `The [[export job|Runs at 02:00 PT.]] is nightly.`
  4. Accordion: a `:::more Title` block with Markdown inside (a nested `:::` pair is fine).
     `:::more How it runs` / `- Source: the outreach table.` / `:::`
  5. Links: `@org:Name` (or `@org:"Two Words"`) links to an organization search page, and `ENG-123` links to a ticket page. The URLs are specific to the author's CRM; point them at your own in `mdext.go`. Both skip code spans and `ENG-` inside a Markdown link. The two URL bases are the constants `orgSearchURL` and `atlasTicketURL` in `mdext.go`.
     `Ask @org:Acme about ENG-548.`
  6. Livedoc values: `<!-- live: CMD -->VALUE<!-- /live · DATE -->` shows VALUE plus a small "as of DATE". `page md` never runs CMD.
     `Rows: <!-- live: wc -l < out.csv -->1,204<!-- /live · 2026-11-18 -->`
- Section kind `figure`: `{heading, kind:"figure", src, alt, caption}`. Top-level `print_size` (`"8.5in 14.8in"`) sets the printed page size so a tall figure stays on one page.
- Page-chrome classes for hand-built pages: `.wrap.full`, `.nav`, `.mails`/`.mailfig`/`.mail` (email review grid), `.gal`/`.gcard` (gallery).


## Blocks from the spec, in Markdown

Three section kinds also have a Markdown form. Each draws with the same code as the spec section (`doc/sections.go`),
passes the same checks, and reads as plain lines on GitHub. A block that fails prints its reason and its source.

```
:::timeline start=10:00 end=15:00 title="Your window"
shade | 10:20-14:05 | away
You | 10:20 | left | you
Jobs | 11:25 | key rotated | live | The old key was 11 months old.
:::

:::hours
9a | rain | 63° | 97% {hot}
4p | cloudy | 66°
:::

:::decisions filter_by=tags filter_key=area filter_tags="To try"
### Ship the parser
- **Pick:** Yes, deploy now
- **Tags:** parser, To try
- **Why:** 12 of 12 samples parse.
:::
```

- `timeline`: `start=` and `end=` are required. A line is `lane | HH:MM | label | tone | detail`; tone is `you`, `live` (default)
  or `waiting`; detail is optional. `shade | HH:MM-HH:MM | label` shades a window. Lanes appear in order of first use
  (`lanes="A,B"` fixes them). `title=` names the figure for screen readers.
- `hours`: `label | icon | temp | rain`, `{hot}` at the line end. Icon names as in the spec table above.
- `decisions`: one `### Title` per row, then bold labels `Pick` (required), `Sub`, `Why`, `Example`, `Risk`, `Proof`, `Tags`
  (comma list) and `State` (`open`, `done`, `hold`). Bullets under a label add to it. It has no answer buttons: use `[!ASK]`
  for a decision to answer.

**One block tree.** `page render` and `page md` build the same blocks (`doc/blocks.go`): the spec through
`doc/fromspec.go` (`doc.FromSpec(spec).Render()`), Markdown through `mdParse`. Each block has one renderer. What differs
is the page shell (header, stats and foot on a spec page; front-matter strip and reading column on a Markdown page) and
the inline marks a text field takes. `doc/testdata/golden-spec/all-kinds.html` freezes every spec kind
(`go test ./doc -run TestGoldenSpec -update` after an intended change).

## Diagrams (`:::diagram`)

```
:::diagram d2 title="Where a doc goes"
doc -> page -> Docket
:::
```

Engines: `d2`, `mermaid`, `sankey`, `quad`, `waterfall`, `heatmap` (the ones the diagram CLI draws; source formats in
`../docs/STYLE.md`). Draw new diagrams in `d2`: `page md --check` warns on `:::diagram mermaid` and fails a
```` ```mermaid ```` code block (it shows as raw text). `page md` and `page refresh` run `diagram --safe` with fixed arguments, the source on stdin, a
60 s timeout, a 64 KB source cap and at most 20 diagrams per doc. The light and dark SVG are cached by source hash in
`~/Library/Caches/page/diagrams` (a changed renderer file draws afresh) and shown as `<img>` data URIs. An SVG with a
script, an event handler, a picture element or an outside link is refused, and d2 `@` imports and `icon:` are refused.
The library runs nothing on its own: a Go program draws diagrams only if it sets `Options.Diagram` (package
`doc/diagram`). A host program that sets none shows the source. A diagram that fails shows its source and
the reason. The look is the 776 theme pack in both page themes.

## Before and after (`:::compare`)

```
:::compare The list page
before: img/before.png
after: img/after.png
clip: img/after.mp4
The filter row moved above the table.
:::
```

Any of `before:`, `after:`, `clip:` (each once); the other lines are the caption. A reference is a path beside the doc
or an http address (an image may also be a `data:image/` URI). A missing file or another kind of address fails the
block, which then shows its source and the reason. The two pictures sit side by side (one column on a phone). Docket
copies of the doc inline local pictures and clips up to 8 MB each; `page md` exits 1 and names any it could not embed, and `--check` fails on a missing one. Paper shows the pictures and names the clip.
The spec `shots` kind is unchanged; ship pages keep using it (they carry commit text that must not be read as
Markdown, a header, and a sub and time line per card).

## Problem sheets (`:::problems`)

```
:::problems sheet
title: Maps
grade: Level 4
name: student1
tests: sharing equally | area of a rectangle
watch: Check the second step.
### 1
Share 30 pencils between 5 friends.
> **Did you know?** a fact
**Answer:** 6 pencils.
**Steps:** 30 &divide; 5 = **6**.
:::
```

The body is the math sheet source format (`personal-repos/math-worksheets`, `internal/mdsheet`): header lines before
`### 1`, problems numbered 1..n, `- ` lines for a guided problem with `[blank]`, a trailing `\` for a line break,
one-line `**Answer:**` and `**Steps:**`. Without `key=true` the page holds no answer, step or watch text at all, also
when the block is broken and shows its source. `key=true` draws the answers instead of the questions. `sheet` starts
each further set on a new sheet of paper and leaves the page's eyebrow line and mark off paper. Use
`width: sheet` for the letter column; `page md FILE --pdf OUT.pdf` prints it. A block with raw HTML, a number out of
order, a problem with no question or answer, or a stray line fails; `page md --check` reports the same errors.
The Markdown source itself holds the answers, so give a pupil the page or the PDF, not the file.

## Data blocks (charts, tables, sparklines) and live pages

Four
fetches anything when it is opened; the numbers are frozen into the HTML until the next render. Code: `vizdata.go`
(data files), `chart.go`, `datatable.go`, `vizcss.go`, `refresh.go`; tests `viz_test.go`. Sample:
`testdata/datablocks/index.md` (and its `data/`).

| Block | Example | Supports |
|---|---|---|
| Chart | `:::chart line src=data/days.json title="People per day" unit=people` … `:::` | `line` or `bar`; `x=` column (default the first), `y="A,B"` columns (default every numeric one), at most 4 hues (more fold into a grey "Other"); one axis from zero on round ticks; legend for 2+ series, end labels on lines (hidden on a phone); hover or tap a column for every value (the page's popover); a `null` is a gap, never a zero; a "Table" view under it |
| Table | `:::table src=data/tools.json sort=Calls desc limit=15 title="Top tools"` … `:::` | click a head to sort (numbers as numbers); filter box over 8 rows (`filter` forces it, `nofilter` hides it); a list cell (`[1,3,2]` in JSON, `spark:1,3,2` in CSV) draws a small bar chart; first column pinned when it scrolls sideways at 390px |
| Tiles from data | `:::tiles src=data/tiles.json` … `:::` | the file's `tiles` list: `value`, `label`, `hot`, `detail` (hover), `spark` (a small trend line) |
| Tile spark inline | `12 \| orgs flagged \| spark=1,3,2,5 {hot}` in a plain `:::tiles` | the trend line under the label; the label takes `[[text\|context]]` |

Data: inline CSV in the block body (header row first), or `src=` a `.csv` or `.json` file **relative to the doc** (an
absolute path or `../` is refused). JSON shape: `{"source", "as_of" (RFC 3339), "columns", "rows", "empty", "error",
"tiles", "query", "params"}`; unknown keys are errors. Every block ends with "Source: … · as of …" (Pacific time; `as_of`, else the
file's modification time; `source=` on the block names an inline source). A file with `"error"` set, or one that is
missing, shows "Unknown." and the reason in place of the block. `"empty"` is the text for zero rows.

Colours: the 776 violet first, then the dataviz skill's orange, aqua and yellow, light and dark each validated with
the skill's `validate_palette.js` against the panel colour (`vizCSS` comment has the result). Past four series the smallest
fold into a grey "Other" (below), never a made-up colour.

**Live pages.** A doc that must stay current names its data command in its front matter:

```
---
title: Usage
run: ./fetch-usage.sh --data data
every: 1h
out: usage/index.html
---
```

- `page refresh DOC.md [-o out.html] [--no-run]` runs `run` with `/bin/sh` in the doc's folder (5 min limit), then
  renders to `out` (inside the served dir) or `-o`. A failed command still renders (each block shows its error or its
  old as-of) and exits 1. `--no-run` renders from the files already there.
- `page refresh --due DIR [--dry-run]` refreshes every `DIR/*/index.md` and `DIR/*.md` whose `every` has passed since
  its out file was written.
- Run `page refresh --due ~/Library/Application Support/page/live` from a scheduler (cron or launchd) every 15 minutes.
  Put a live doc there as `live/<name>/index.md` with its `data/`. `run` is a shell command: only
  put docs you wrote there. `run` and `out` are not shown on the page.

### Query blocks (`:::query`), chart spec, Other, block links

Modelled on datasette-charts. A doc holds its own SQL;
`page refresh` runs it; every block that uses it shows the SQL. Code: `doc/query.go` (parse, show), `query.go`
(run), tests `query_test.go` in both, goldens `query.md`, `chart-other.md`. See `doc/testdata/golden/query.md` for a worked example.

```
---
sources: cwlogs
---
:::query mcp-requests source=cwlogs
SELECT substr(timestamp,6,5) AS "UTC day", count(*) AS "MCP requests"
FROM logs WHERE service='api' AND timestamp >= date(:today,'-13 days') GROUP BY "UTC day" ORDER BY "UTC day"
:::

:::chart bar query=mcp-requests title="MCP requests per day" unit=requests
:::
```

- **Sources are an allowlist on this Mac**, `~/Library/Application Support/page/sources.json` (`PAGE_SOURCES`
  overrides). The doc only names a source; the program and limits come from the file. One driver today, `cwlogs`:
  it runs `<bin> query <sql>` with the SQL as one argument (no shell), and reads one JSON object per line, keeping the

  ```json
  {"sources": {"cwlogs": {"driver": "cwlogs", "bin": "~/bin/cwlogs", "label": "sample request logs",
                          "timeout": "120s", "max_rows": 5000}}}
  ```
- **The doc lists its sources** in front matter (`sources: cwlogs`); a query on any other source fails.
- **Read-only.** One `SELECT` or `WITH … SELECT`; `;`, comments, `ATTACH`, `PRAGMA`, `load_extension` and write
  keywords outside string literals are refused, and the runner wraps it as `SELECT * FROM (<sql>) LIMIT <cap+1>`.
- **Limits.** At most 5,000 rows (more is an error, never a silent cut); 60 s timeout by default, at most 5 min.
- **Params.** `:today` (the Pacific date) and `:now` (UTC, `2006-01-02T15:04:05.000Z`), put in as quoted literals.
- **Result.** `query/<name>.json` next to the doc, mode 0600: the data-file shape plus `query` (the SQL as written)
  and `params`. A failed query writes its `error`, so the block says "Unknown" and why. Rendering never runs a
  query: `page md` and any host program only read the last file. `page query DOC.md` runs the queries and
  prints one line each, without rendering. `page refresh --no-query` skips them.
- **How this was counted.** Every block with `query=` ends with a closed disclosure: the SQL, and the values it
  ran with. If the doc's SQL changed after the run, it says so (the numbers are from the SQL shown).
- **Chart spec.** `x=`, `y=`, `series=` (long rows: one series per value; y sums when an x repeats), `top=N`,
  `sort=COL [desc]`, `limit=N`, `title=`, `unit=`, and `line`/`bar`. Spec for agents, with examples: DOC-SHAPE.md §7.
- **Top N + Other.** Past 4 series (or `top=N`), the largest by total keep the four hues, biggest first; the rest
  sum into one grey "Other" (the muted ink). No fifth hue is ever made up.
- **Block links.** Every chart and table has an `id` from its title (`MCP calls per day` → `#mcp-calls-per-day`,
  `-2` for a repeat). A titled block shows `#`: a click copies the page URL with that anchor; the block is outlined
  when it is the link's target.

### Filters (`:::filters`, `:::metrics`, `filtered` blocks)

A Metabase-style filter bar over one page (the filter bar of a dashboard, kept in the page itself; the original ask: "organize that dashboard by dimension ... allow additional
filters"). Code `doc/filters.go` and `doc/filters.js`; tests `doc/filters_test.go` (runs the script in node); worked
example: a usage dashboard. **Why it runs in the browser:** a `:::query` runs only at `page refresh`, on this Mac,
and its result is frozen into the page, so a filter that re-ran SQL would need a server and a new SQL string per
click. The query returns the grain once (at most 5,000 rows); the page embeds it; a short script filters and re-adds.
No filter value reaches SQL. A URL value (`?f_Person=x`) counts only if it is one of the options built from the
data; cells are written with `textContent`.

```
:::filters
Day | Date range | days 1,3,7 default=3      a date column: last N days ending at the newest day in the data
Person | Person | select                     "All" or one value of the column
:::
:::metrics query=usage
Tool calls | sum:Calls
Writes | sum:Calls@Kind=write
Top feature | top:Area:Calls
:::
:::table query=usage filtered by=Person agg="Calls=sum:Calls,People=distinct:Tool,Share=share:Calls" sort=Calls limit=25
:::
:::chart bar query=usage filtered by=Day agg="Calls=sum:Calls"            columns over time
:::chart bar query=usage filtered by=Area orient=row agg="Calls=sum:Calls" top=12   ranked rows
```

**Click to filter, deltas, strips (2026-11-24).** A bar or row in a filtered chart or table whose `by=` column has a
`select` filter is clickable: it sets that filter (the URL follows), a second click clears it; the filter chip shows it
with its x. `:::metrics query=usage compare=prior spark history=data/usage-history.json` adds, to each numeric tile, "vs
prior N days (value)" and a strip of daily bars (selected days dark). A delta shows only when the prior window starts
after the oldest day held; otherwise the tile says "no prior data". A metric line ending `| down_is_good` colours a
fall green (failures). `history=` is a data file with the query's columns; its days older than the query's
are added (a 90-day SQLite rollup of the raw events). Code `doc/filters.go`,
`doc/filters.js`; test `TestClickSetsFilterAndDeltaNeedsPriorWindow`.

Functions: `sum`, `distinct`, `share` (of the filtered total), `top` (metrics only). `@Col=val` counts only rows where
Col is val. A filter whose column a query lacks skips that query. A block without `filtered` is a snapshot and does not
change; say so in its title. `page md --check` fails a filtered block with no `:::filters`; a wrong column shows
"Unknown" in the block.

## Print

The same HTML prints on a mono laser printer (US Letter, 0.4in margins): white page, black and grey only except the 776 mark, which keeps its full colour (a mono printer renders it grey itself), every row and accordion expanded, no buttons or popovers. `hot` tiles print with a thick border, pills as bordered text, decision state as the pill words. Print with `chrome --headless=new --no-pdf-header-footer --print-to-pdf=out.pdf file://out.html`. Proof: `proof/print.pdf`, `proof/print.png`.

Tests: `go test ./...`.

## Day page and gallery

A Needs line may end `Pick: …` or `(pick: …)`. The decision heading drops code spans with paths, bare paths and `(proof: …)` tails; the full line stays under it.

`page today <record.md>` renders a day record (or set `PAGE_TODAY_RECORD`) into
`served/today.html`, then rebuilds the gallery. `page index` rebuilds `served/index.html` alone: every page and ship
folder, grouped by day, with a thumbnail (a folder png, or a Playwright screenshot cached in `served/.thumbs`, re-shot
only when the page is newer; it shells out to node; set `PAGE_PLAYWRIGHT_DIR` to a folder where `playwright` resolves, default `diagram-gen/`). `PAGE_SERVED` overrides the served dir and
`PAGE_NO_THUMBS=1` skips the screenshots (the tests use both).

A web server's folder listings can use the template `page/assets/browse.html` (embedded in the binary); `page index` installs it to `~/Library/Application Support/page/browse.html` when the bytes differ. Edit the repo copy, never that one.

## Personal pages: `"brand": "family"` (the house theme)

A spec with `"brand": "family"` is a personal record: the header shows your own seal image instead of the 776 mark, and the page takes a cream, navy and gold look: cream paper, navy ink, rules and code; gold for the headline and heading full stops, rules and link underlines (never body text; in dark mode the accent is gold on navy). The full stop is added or kept on the `heading` and every section heading. The colours are one block of constants at the top of `family.go`. The seal is read at render time from `$PAGE_SEAL` or `~/.config/page/seal.png`, shrunk to 256 px in the user cache and inlined. No seal image ships in this repo; with none set the page shows a plain placeholder ring. Work pages leave `brand` empty.

Receipt example (any brand; `page md` takes the same lines in a ```receipt fenced block, one `label | value | note` per line, `{sum}` at the end of the total):

```json
{"heading":"November bills","kind":"receipt","items":[
 {"label":"Electric","value":"$82.10","note":"due Dec 3"},
 {"label":"Water","value":"$40.00","note":"autopay"},
 {"label":"Total","value":"$122.10","sum":true}]}
```


## Design tokens (one source)

`tokens/house.json` is the only place a colour, size or radius is typed: the page look (`house`: light, dark, print, family, the ASK card scale) and, optionally, the palette of a native app (`color`, `space`, `radius`, `layout`, ...).
- Change a value in `house.json`, then run `go run ./cmd/tokens` here. It also writes a SwiftUI `Theme+Tokens.swift` when the output folder (`-swift-path`) exists, and skips it when it does not. `-check` fails when a file is stale.
- The page CSS (`doc/style.go`, `doc/family.go`) reads `house.json` at run time, so the golden tests prove the HTML did not change.
- Drift tests: `go test ./tokens` fails if a committed `Theme+Tokens.swift` was hand-edited (it skips when there is none). `TestHouseDarkMatches776Theme` keeps dark mode equal to `theme/776.json`.
- A color in `color` may be `"@--accent"`: it follows that house variable, so one change moves the page and the app.
- The ASK card sizes (type, tracking, spacing, radii, rule widths) are the `house.ask` keys: they come from `house.json` for both outputs. `doc/mdext.go` and `doc/answer.go` fill their CSS from them. `sagaLine` is `"~--line"`: `--line` composited over `--bg`, never a typed hex.

## UI smells

Rules and the fail list: [`DOC-SHAPE.md`](DOC-SHAPE.md) "UI smells" (source: https://gist.github.com/birep/bb865b2799d3f86d55fde62d7911afbb). `page md --check` and `page check` fail on an emoji, a hype word, a `01 //` label, a file path, a `(proof: ...)` tail, a bare sha or a JSON key in a heading or short version. Code: `doc/uismells.go`.
