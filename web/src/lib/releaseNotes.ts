import type { VersionInfo } from './types'

/**
 * The headlines of a release's notes: the bold lead of each entry, as CHANGELOG.md writes them
 * ("- **Functions.** A service can be…"), the Added section's first. Long leads are left out: a
 * headline names a feature, it does not explain it.
 */
export function headlines(notes: string): string[] {
  const order = ['added', 'changed', 'fixed', 'security']
  const bySection = new Map<string, string[]>()
  let section = ''
  for (const line of notes.split('\n')) {
    const h = /^#{2,4}\s+(.+?)\s*$/.exec(line)
    if (h) {
      section = h[1].toLowerCase()
      continue
    }
    const m = /^[-*]\s+\*\*(.+?)\*\*/.exec(line)
    if (!m || !order.includes(section)) continue
    const lead = m[1].replace(/[.:]$/, '').trim()
    if (lead.length > 48) continue
    bySection.set(section, [...(bySection.get(section) ?? []), lead])
  }
  return order.flatMap((s) => bySection.get(s) ?? [])
}

/**
 * "Functions · Functions scale to zero · 3 more": a release in a line of about `budget` characters.
 * Headlines are joined with dots, not words: each starts with a capital, as a sentence would not.
 */
export function summary(notes: string, max = 3, budget = 60): string {
  const all = headlines(notes)
  const shown: string[] = []
  for (const h of all.slice(0, max)) {
    if (shown.length > 0 && [...shown, h].join(' · ').length > budget) break
    shown.push(h)
  }
  // "1 more" says less than the one headline it stands for: show it when the line can take it.
  if (all.length - shown.length === 1 && [...shown, all[shown.length]].join(' · ').length <= budget + 24) shown.push(all[shown.length])
  const rest = all.length - shown.length
  return [...shown, ...(rest > 0 ? [`${rest} more`] : [])].join(' · ')
}

/** Whether a release's notes have a Security section: its notice cannot be put aside. */
export const fixesSecurity = (notes: string) => /^#{2,4}\s+Security\s*$/m.test(notes)

/** How long after an upgrade its notice still shows, for an administrator who has not been back. */
const UPGRADED_FOR = 14 * 24 * 3600_000

/** Which notice shows, if any: a newer release first, then a recent upgrade. */
export function noticeOf(v: VersionInfo, now = Date.now()): { kind: 'available' | 'upgraded' } | null {
  if (v.updateAvailable && v.latest && (v.mustUpdate || v.notice.dismissed !== v.latest.version)) return { kind: 'available' }
  if (v.installed && v.upgradedAt && v.notice.seen !== v.current && now - new Date(v.upgradedAt).getTime() < UPGRADED_FOR) return { kind: 'upgraded' }
  return null
}
