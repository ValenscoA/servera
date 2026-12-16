# Documentation site

[docs.servera.build](https://docs.servera.build), built with [VitePress](https://vitepress.dev) from
[`docs/`](../docs): the guides, the architecture, the decisions (ADRs) and the roadmap.

```bash
npm install
npm run dev      # http://localhost:5173
npm run build    # site/.vitepress/dist
```

`prepare.mjs` copies what the site publishes from `docs/` into `content/` (ignored by Git), points
links that leave it at GitHub and escapes placeholders such as `<name>` in prose, so `docs/` stays
plain Markdown that reads well on GitHub and in `servera docs`. The sidebar's groups are in
`.vitepress/config.mjs`: a new guide goes in one of them, or lands in "More guides".

`.github/workflows/docs.yml` publishes it on GitHub Pages on every push to main that changes `docs/`
or `site/`.
