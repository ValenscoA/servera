import { expect, test } from 'vitest'
import type { UpgradeInfo, VersionInfo } from './types'
import { phaseOf, upgradedJustNow } from './upgrade'

const info = (over: Partial<UpgradeInfo> = {}): UpgradeInfo => ({ available: false, stale: false, runningDeploys: 0, nodes: [], nodesRunning: false, nodesDone: [], ...over })
const status = (step: string, state = 'running', version = 'v0.1.0-rc.91') =>
  ({ state, step, detail: '', version, from: 'v0.1.0-rc.90', startedAt: '2026-12-16T10:00:00Z', updatedAt: '2026-12-16T10:00:40Z', log: '', running: true }) as UpgradeInfo['status']

test('follows the upgrader through its steps', () => {
  const t = 'v0.1.0-rc.91'
  expect(phaseOf(info({ status: status('Starting') }), false, t)).toBe('download')
  expect(phaseOf(info({ status: status('Pulling ghcr.io/x/servera-server@sha256:ab') }), false, t)).toBe('download')
  expect(phaseOf(info({ status: status('Backing up the control-plane database to /x') }), false, t)).toBe('backup')
  expect(phaseOf(info({ status: status('Switching to ghcr.io/x (v0.1.0-rc.91)') }), false, t)).toBe('restart')
  expect(phaseOf(info({ status: status('Backing up the control-plane database to /x') }), true, t)).toBe('restart')
  expect(phaseOf(info({ status: status('Now on v0.1.0-rc.91', 'succeeded') }), false, t)).toBe('servers')
  expect(phaseOf(info({ nodesRunning: true }), false, t)).toBe('servers')
})

const v = (over: Partial<VersionInfo> = {}): VersionInfo => ({ current: 'v0.1.0-rc.91', updateAvailable: false, checkEnabled: true, behind: [], mustUpdate: false, notice: {}, ...over })
const now = Date.parse('2026-12-16T10:05:00Z')

test('celebrates an upgrade from the dashboard once it carried every server', () => {
  const plan = { version: 'v0.1.0-rc.91', from: 'v0.1.0-rc.90', startedAt: '2026-12-16T10:00:00Z', phase: 'done' as const, finishedAt: '2026-12-16T10:01:12Z' }
  const nodes = [1, 2, 3].map((i) => ({ name: `n${i}`, version: 'v0.1.0-rc.91', online: true, controlPlane: i === 1, canUpgrade: true }))
  expect(upgradedJustNow(v(), info({ plan, nodes }), now)).toEqual({ from: 'v0.1.0-rc.90', to: 'v0.1.0-rc.91', servers: 3, seconds: 72 })
  expect(upgradedJustNow(v(), info({ plan: { ...plan, phase: 'servers', finishedAt: undefined } }), now)).toBeNull()
  expect(upgradedJustNow(v({ notice: { seen: 'v0.1.0-rc.91' } }), info({ plan }), now)).toBeNull()
  expect(upgradedJustNow(v(), info({ plan }), Date.parse('2026-12-16T11:00:00Z'))).toBeNull()
})

test('celebrates an upgrade started elsewhere too', () => {
  const u = info({ status: status('Now on v0.1.0-rc.91', 'succeeded') })
  expect(upgradedJustNow(v({ upgradedAt: '2026-12-16T10:00:45Z' }), u, now)).toEqual({ from: 'v0.1.0-rc.90', to: 'v0.1.0-rc.91', servers: 1, seconds: 40 })
  expect(upgradedJustNow(v(), u, now)).toBeNull()
})
