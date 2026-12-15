import { expect, test } from 'vitest'
import { fixesSecurity, headlines, noticeOf, summary } from './releaseNotes'
import type { Release, VersionInfo } from './types'

const notes = `## Unreleased

### Added

- **Functions.** A service can be a few files of code.
- **Functions scale to zero.** A new function that answers requests runs nothing.
- **A domain for every web service by itself.** An app whose first deployment answers.

### Changed

- **Deploys go live sooner.** A new container's health is checked every 100 ms.
- **Log times are written like every other time in the dashboard, the day before the month**, and so on.

### Upgrade notes

- **Not a headline.** Upgrade notes are not.
`

test('takes the bold leads, Added first, leaving out long ones and upgrade notes', () => {
  expect(headlines(notes)).toEqual(['Functions', 'Functions scale to zero', 'A domain for every web service by itself', 'Deploys go live sooner'])
})

test('sums a release up in a line', () => {
  expect(summary(notes)).toBe('Functions · Functions scale to zero · 2 more')
  expect(summary('### Fixed\n\n- **One.** x\n- **Two.** y')).toBe('One · Two')
  expect(summary('### Added\n\n- **A.**\n- **B.**\n- **C.**')).toBe('A · B · C')
  expect(summary('### Fixed\n\n- **Backups of large databases resume.** x\n- **The canvas keeps its zoom.** y')).toBe(
    'Backups of large databases resume · The canvas keeps its zoom',
  )
  expect(summary('No entries.')).toBe('')
})

test('finds a Security section', () => {
  expect(fixesSecurity(notes)).toBe(false)
  expect(fixesSecurity('### Security\n\n- **A fix.**')).toBe(true)
})

const rel = (version: string): Release => ({ version, url: '', publishedAt: '2026-12-16T00:00:00Z', notes: '', prerelease: true })
const base: VersionInfo = { current: 'v0.1.0-rc.18', updateAvailable: false, checkEnabled: true, behind: [], mustUpdate: false, notice: {} }

test('offers a newer release until it is put aside, unless it must be taken', () => {
  const v: VersionInfo = { ...base, updateAvailable: true, latest: rel('v0.1.0-rc.19'), behind: [rel('v0.1.0-rc.19')] }
  expect(noticeOf(v)?.kind).toBe('available')
  expect(noticeOf({ ...v, notice: { dismissed: 'v0.1.0-rc.19' } })).toBeNull()
  expect(noticeOf({ ...v, notice: { dismissed: 'v0.1.0-rc.19' }, mustUpdate: true })?.kind).toBe('available')
  expect(noticeOf({ ...v, notice: { dismissed: 'v0.1.0-rc.18' } })?.kind).toBe('available')
})

test('says once, for two weeks, that the installation was upgraded', () => {
  const now = Date.parse('2026-12-20T00:00:00Z')
  const v: VersionInfo = { ...base, installed: rel('v0.1.0-rc.18'), upgradedAt: '2026-12-16T00:00:00Z' }
  expect(noticeOf(v, now)?.kind).toBe('upgraded')
  expect(noticeOf({ ...v, notice: { seen: 'v0.1.0-rc.18' } }, now)).toBeNull()
  expect(noticeOf(v, Date.parse('2027-01-10T00:00:00Z'))).toBeNull()
  expect(noticeOf({ ...v, upgradedAt: undefined }, now)).toBeNull()
})
