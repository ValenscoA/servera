import type { UpgradeInfo, VersionInfo } from './types'

/** The steps of the one-click upgrade (ADR 0070). */
export type Phase = 'download' | 'backup' | 'restart' | 'servers'

/** Which step the upgrade is on, from the upgrader's own step line and the servers' progress. */
export function phaseOf(u: UpgradeInfo | undefined, restarting: boolean, target: string): Phase {
  const st = u?.status
  if (u?.nodesRunning || u?.plan?.phase === 'servers') return 'servers'
  if (st?.state === 'succeeded' && same(st.version, target)) return 'servers'
  if (restarting) return 'restart'
  const step = st?.step ?? ''
  if (/^backing up/i.test(step)) return 'backup'
  if (/^(switching|starting servera|waiting|checking)|healthy/i.test(step)) return 'restart'
  return 'download'
}

export const same = (a = '', b = '') => a.replace(/^v/, '') === b.replace(/^v/, '')


/** What the celebration says: from which version, how many servers, how long it took. */
export interface Upgraded {
  from: string
  to: string
  servers: number
  seconds?: number
}

/** The upgrade the dashboard should celebrate: one that ended in the last half hour, not yet seen. */
export function upgradedJustNow(v: VersionInfo | undefined, u: UpgradeInfo | undefined, now = Date.now()): Upgraded | null {
  if (!v || !u || v.notice.seen === v.current) return null
  const recent = (at?: string) => !!at && now - new Date(at).getTime() < 30 * 60_000
  const plan = u.plan
  if (plan && same(plan.version, v.current)) {
    if (plan.phase !== 'done' || !recent(plan.finishedAt)) return null
    const seconds = plan.finishedAt ? Math.round((new Date(plan.finishedAt).getTime() - new Date(plan.startedAt).getTime()) / 1000) : undefined
    return { from: plan.from, to: v.current, servers: u.nodes.length, seconds }
  }
  // Upgraded another way (an earlier dashboard, or the command line).
  const st = u.status
  if (!recent(v.upgradedAt) || st?.state !== 'succeeded' || !same(st.version, v.current)) return null
  const seconds = Math.round((new Date(st.updatedAt).getTime() - new Date(st.startedAt).getTime()) / 1000)
  return { from: st.from ?? '', to: v.current, servers: 1, seconds }
}

