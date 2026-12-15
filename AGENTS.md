# visuals: instructions for AI assistants

Use this repo when someone asks for a flowchart, diagram, chart, drawing or post image. Rules for the look: `docs/STYLE.md`. If the commands below are missing, run `./install.sh`.

| They want | Do this |
|---|---|
| An image to post | Write a JSON spec, then `infographic render <spec.json> --open`. Fields and copy rules: `infographic/README.md` |
| Flowchart, system map, timeline, org chart, sequence | Write D2, then `diagram <name>.d2 --theme light --png --check -o <name>`. Use `--theme dark` for posts and slides. Examples: `docs/styles/` |
| A flowchart of steps (how a change behaves; rule on each arrow) | Write `<name>.arch` with `size: flow` and `start: <id>`, then `diagram <name>.arch --theme light --png --check -o <name>`. Example: `docs/styles/flow-steps.arch`. In a Docket doc: a `:::diagram arch` block (no icons there) |
| A system map where each part needs an icon | Write `<name>.arch` cards (`node id @col,row: tab \| name \| caption \| icon.png`). Example: `docs/styles/web-app.arch` |
| A flow with amounts (money, a funnel) | Write `<name>.sankey` (`source,target,value` per line), then `diagram <name>.sankey --theme light --png --check -o <name>`. Example: `docs/styles/sankey.sankey` |
| Two scales, items ranked (effort vs impact) | Write `<name>.quad` (`name, x, y` per line), then `diagram <name>.quad --theme light --png --check -o <name>`. Example: `docs/styles/quadrant.quad` |
| A start-to-end bridge (cash, a metric) | Write `<name>.waterfall` (`label, +/-value`, `= total`), then `diagram <name>.waterfall --theme light --png --check -o <name>`. Example: `docs/styles/waterfall.waterfall` |
| One number per day over weeks (activity) | Write `<name>.heatmap` (`YYYY-MM-DD, value`), then `diagram <name>.heatmap --theme light --png --check -o <name>`. Example: `docs/styles/heatmap.heatmap` |
| A chart | Copy `infographic/examples/chart/` and change the numbers |
| A doodle or illustration | `visuals-image "<subject>"`. About $0.01 |

Rules:

- Read the PNG before you say it is done. A green check does not mean it looks right.
- Never draw a real person. Use a simple generic figure.
- Never invent a number. Say where each one came from.
- Do not hardcode a colour or font. They come from `theme/776.json`.
- `visuals-image` needs `OPENAI_API_KEY`. If it is missing, tell the person to set it (`export OPENAI_API_KEY=...`). Never put a key in a file in this repo.
- Nothing posts by itself. Hand the person the PNG.

## This repo is public

There is one repo: https://github.com/sevensevensix776/visuals, branch `master`, public. Every commit you push is public.

- Commit as `visuals <noreply@example.com>` (set in this clone's git config). Never a personal email.
- A private pre-push hook (`.git/hooks/pre-push`, not in the repo) blocks private names, emails, hosts, IPs and font files in every pushed commit. If it fails, fix the commit; never bypass it.
- The hook cannot see inside images. Look at every new image before you push it.
- Only `theme/fonts/FjallaOne-Regular.ttf` may be committed. Other fonts are licensed and stay local (gitignored).
- Drafts that must stay private go in a gitignored folder (for example `image-gen/776-lowfi/`).
- History before 2026-12-15 is archived privately. Ask the maintainer if you need it.
