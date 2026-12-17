import type { components } from '@/lib/openapi.gen'

type Folder = components['schemas']['GitTreeFolder']

/** A root directory as the settings write it, without slashes: "apps/api". */
export function cleanRoot(rootDir: string | undefined): string {
  return (rootDir ?? '')
    .trim()
    .replace(/^\.\//, '')
    .replace(/^\/+|\/+$/g, '')
}

/** Folders under the root directory first, then the rest, each part in path order. */
function rootFirst(folders: Folder[], rootDir: string | undefined): Folder[] {
  const root = cleanRoot(rootDir)
  if (!root) return folders
  const inRoot = (p: string) => p === root || p.startsWith(root + '/')
  return [...folders.filter((f) => inRoot(f.path)), ...folders.filter((f) => !inRoot(f.path))]
}

/** Watch path patterns for a repository's folders: /apps/api/** and /apps/api/**\/*.ts for each type of file under it. */
export function watchSuggestions(folders: Folder[], rootDir: string | undefined): string[] {
  const out: string[] = []
  for (const f of rootFirst(folders, rootDir)) {
    if (!f.path) continue // the whole repository: every push, which is what no pattern means anyway
    out.push(`/${f.path}/**`)
    for (const e of f.extensions) out.push(`/${f.path}/**/*.${e}`)
  }
  return out
}

/** Root directory choices: each folder of the repository. */
export function folderSuggestions(folders: Folder[], rootDir: string | undefined): string[] {
  return rootFirst(folders, rootDir)
    .filter((f) => f.path)
    .map((f) => `/${f.path}`)
}

/** The suggestions that contain what was typed, ignoring case and a leading slash. */
export function filterSuggestions(all: string[], typed: string, exclude: string[] = []): string[] {
  const q = typed.trim().toLowerCase().replace(/^\/+/, '')
  const skip = new Set(exclude)
  const hits = all.filter((s) => !skip.has(s) && (!q || s.toLowerCase().includes(q)))
  if (!q) return hits
  // Those where a folder name starts with what was typed come first: "we" puts /web before /templates/open-webui.
  const atSegment = (s: string) => ('/' + s.toLowerCase().replace(/^\/+/, '')).includes('/' + q)
  return [...hits.filter(atSegment), ...hits.filter((s) => !atSegment(s))]
}
