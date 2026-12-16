// Builds the site's content from docs/ (the documentation the CLI and the MCP server also serve):
// the guides, the architecture, the ADRs and the roadmap, with a home page. docs/ stays plain
// Markdown that reads well on GitHub; links that leave it (examples, scripts, templates, research
// notes) are pointed at the repository on GitHub here, so the site has no broken links.
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { dirname, join, posix, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const repo = resolve(here, '..')
const docs = join(repo, 'docs')
const out = join(here, 'content')
const github = 'https://github.com/servera-build/servera'

// What the site publishes, relative to docs/. The rest (research, design, formal) stays on GitHub.
const published = ['guides', 'architecture', 'adr', 'ROADMAP.md']

rmSync(out, { recursive: true, force: true })
mkdirSync(out, { recursive: true })
cpSync(join(here, 'home.md'), join(out, 'index.md'))
cpSync(join(here, 'public'), join(out, 'public'), { recursive: true }) // VitePress serves srcDir/public
if (existsSync(join(docs, 'images'))) cpSync(join(docs, 'images'), join(out, 'images'), { recursive: true })

const isPublished = (docsRel) => published.some((p) => docsRel === p || docsRel.startsWith(p + '/')) || docsRel.startsWith('images/')

function rewrite(md, fileDocsRel) {
  // [text](target) and ![alt](target), leaving absolute URLs, anchors and mail links alone.
  return md.replace(/(!?\[[^\]]*\]\()([^)\s]+)(\))/g, (all, open, target, close) => {
    if (/^(https?:|mailto:|#)/.test(target)) return all
    const [path, hash = ''] = target.split('#')
    if (!path) return all
    const abs = posix.normalize(posix.join(posix.dirname('docs/' + fileDocsRel), path))
    if (abs.startsWith('docs/') && isPublished(abs.slice(5))) return all
    // Outside what the site publishes: the file or folder on GitHub.
    const onDisk = join(repo, abs)
    const kind = existsSync(onDisk) && statSync(onDisk).isDirectory() ? 'tree' : 'blob'
    return `${open}${github}/${kind}/main/${abs}${hash ? '#' + hash : ''}${close}`
  })
}

// HTML the documentation means as HTML; any other <word> in prose is a placeholder (<name>,
// <service>-<project>) that Vue would take for a tag, and {{ for an interpolation.
const html = new Set(['a', 'b', 'br', 'code', 'details', 'div', 'em', 'i', 'img', 'kbd', 'p', 'pre', 'span', 'strong', 'sub', 'summary', 'sup', 'table', 'tbody', 'td', 'th', 'thead', 'tr', 'ul', 'ol', 'li'])
function escapeProse(md) {
  let fence = null
  return md
    .split('\n')
    .map((line) => {
      const f = line.match(/^\s*(```+|~~~+)/)
      if (f) {
        if (!fence) fence = f[1]
        else if (line.trim().startsWith(fence)) fence = null
        return line
      }
      if (fence) return line
      // Leave inline code spans alone: the markdown renderer escapes them.
      return line
        .split(/(`+[^`]*`+)/)
        .map((part, i) =>
          i % 2 === 1
            ? part
            : part
                .replace(/<(\/?)([A-Za-z][\w.-]*)([^<>]*)>/g, (m, slash, tag) => (html.has(tag.toLowerCase()) ? m : `&lt;${slash}${tag}${m.slice(1 + slash.length + tag.length, -1)}&gt;`))
                .replace(/\{\{/g, '&#123;&#123;'),
        )
        .join('')
    })
    .join('\n')
}

function copy(docsRel) {
  const src = join(docs, docsRel)
  if (statSync(src).isDirectory()) {
    for (const name of readdirSync(src)) if (name.endsWith('.md') || statSync(join(src, name)).isDirectory()) copy(posix.join(docsRel, name))
    return
  }
  const dest = join(out, docsRel)
  mkdirSync(dirname(dest), { recursive: true })
  writeFileSync(dest, escapeProse(rewrite(readFileSync(src, 'utf8'), docsRel)))
}
for (const p of published) copy(p)
console.log(`content: ${relative(repo, out)} from docs/`)
