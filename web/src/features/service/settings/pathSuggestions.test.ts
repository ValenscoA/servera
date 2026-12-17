import { describe, expect, it } from 'vitest'
import { cleanRoot, filterSuggestions, folderSuggestions, watchSuggestions } from './pathSuggestions'

const folders = [
  { path: '', extensions: ['ts', 'md'] },
  { path: 'apps', extensions: ['ts'] },
  { path: 'apps/api', extensions: ['ts', 'json'] },
  { path: 'apps/web', extensions: ['tsx'] },
  { path: 'docs', extensions: ['md'] },
]

describe('path suggestions', () => {
  it('offers each folder and the file types under it, but not the whole repository', () => {
    expect(watchSuggestions(folders, '')).toEqual([
      '/apps/**',
      '/apps/**/*.ts',
      '/apps/api/**',
      '/apps/api/**/*.ts',
      '/apps/api/**/*.json',
      '/apps/web/**',
      '/apps/web/**/*.tsx',
      '/docs/**',
      '/docs/**/*.md',
    ])
  })

  it('puts the root directory and what is under it first', () => {
    expect(watchSuggestions(folders, '/apps/web/').slice(0, 2)).toEqual(['/apps/web/**', '/apps/web/**/*.tsx'])
    expect(folderSuggestions(folders, 'docs')).toEqual(['/docs', '/apps', '/apps/api', '/apps/web'])
  })

  it('filters by what is typed, without a leading slash or case, leaving out what is added', () => {
    const all = watchSuggestions(folders, '')
    expect(filterSuggestions(all, 'API')).toEqual(['/apps/api/**', '/apps/api/**/*.ts', '/apps/api/**/*.json'])
    expect(filterSuggestions(all, '/docs', ['/docs/**'])).toEqual(['/docs/**/*.md'])
    expect(filterSuggestions(all, '')).toHaveLength(all.length)
  })

  it('puts folders whose name starts with what was typed first', () => {
    const all = ['/templates/open-webui', '/web', '/web/src', '/docs/web-notes']
    expect(filterSuggestions(all, 'we')).toEqual(['/web', '/web/src', '/docs/web-notes', '/templates/open-webui'])
  })

  it('reads a root directory however it was written', () => {
    for (const r of ['apps/api', '/apps/api', 'apps/api/', './apps/api', ' apps/api ']) expect(cleanRoot(r)).toBe('apps/api')
    expect(cleanRoot('/')).toBe('')
  })
})
