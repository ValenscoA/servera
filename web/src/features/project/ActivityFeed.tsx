import { ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { StatusDot } from '@/components/ui/Badge'
import { settingLabel, settingValue } from '@/lib/changes'
import { cn } from '@/lib/cn'
import { pluralize, relativeTime } from '@/lib/format'
import { useCanvas, useChangeSets } from '@/lib/queries'
import { deploymentStatusInfo } from '@/lib/status'
import { triggerName } from '@/lib/triggers'
import type { ChangeSet, Deployment } from '@/lib/types'

type Item = { kind: 'set'; at: string; set: ChangeSet } | { kind: 'deploy'; at: string; name: string; d: Deployment }

// The status a change set shows: the one that needs a look first.
const order = ['failed', 'crashed', 'queued', 'waiting', 'building', 'deploying', 'active', 'removed']

/**
 * The environment's recent activity (ADR 0056): changes deployed together, with their note and who
 * deployed them, and the other deployments of each service, newest first.
 */
export function ActivityFeed({ projectId, envId }: { projectId: string; envId: string }) {
  const canvas = useCanvas(projectId, envId)
  const sets = useChangeSets(projectId, envId)
  const names = new Map((canvas.data?.services ?? []).map((s) => [s.service.id, s.service.name]))
  const items: Item[] = [
    ...(sets.data?.changeSets ?? []).map((set): Item => ({ kind: 'set', at: set.createdAt, set })),
    ...(canvas.data?.services ?? [])
      .filter((s) => s.deployment && !s.deployment.changeSetId)
      .map((s): Item => ({ kind: 'deploy', at: s.deployment!.createdAt, name: s.service.name, d: s.deployment! })),
  ]
    .sort((a, b) => b.at.localeCompare(a.at))
    .slice(0, 20)

  if (items.length === 0) return <p className="px-4 py-8 text-center text-body text-fg-muted">Nothing has happened here yet.</p>
  return (
    <ul className="max-h-[28rem] overflow-y-auto p-1.5">
      {items.map((it) =>
        it.kind === 'set' ? (
          <SetRow key={it.set.id} set={it.set} names={names} />
        ) : (
          <li key={it.d.id} className="flex items-start gap-3 rounded-control px-2.5 py-2">
            <StatusDot info={deploymentStatusInfo(it.d.status)} className="mt-1.5" />
            <div className="min-w-0 flex-1 text-body">
              <p className="truncate">
                <span className="font-medium">{it.name}</span>{' '}
                <span className="text-fg-muted">{deploymentStatusInfo(it.d.status).label.toLowerCase()}</span>
              </p>
              <p className="mt-0.5 text-caption text-fg-subtle">
                <span className="first-letter:uppercase">{triggerName(it.d.trigger)}</span> · {relativeTime(it.d.createdAt)}
              </p>
            </div>
          </li>
        ),
      )}
    </ul>
  )
}

function SetRow({ set, names }: { set: ChangeSet; names: Map<string, string> }) {
  const [open, setOpen] = useState(false)
  const status = set.deployments.map((d) => d.status).sort((a, b) => order.indexOf(a) - order.indexOf(b))[0] ?? 'removed'
  const services = set.summary.length > 0 ? set.summary.map((s) => s.name) : set.deployments.map((d) => names.get(d.serviceId) ?? 'a service')
  const count = set.summary.reduce((n, s) => n + s.settings.length + s.variables.length + s.shared.length, 0)
  const title = set.message || `Changes to ${services.join(', ')}`
  return (
    <li>
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        className="flex w-full items-start gap-3 rounded-control px-2.5 py-2 text-left transition-colors hover:bg-surface-2"
      >
        <StatusDot info={deploymentStatusInfo(status)} className="mt-1.5" />
        <div className="min-w-0 flex-1 text-body">
          <p className={cn('text-fg', open ? 'break-words' : 'truncate', set.message && 'font-medium')}>{title}</p>
          <p className="mt-0.5 truncate text-caption text-fg-subtle">
            {[set.author, set.message ? services.join(', ') : '', count > 0 && pluralize(count, 'change'), relativeTime(set.createdAt)]
              .filter(Boolean)
              .join(' · ')}
          </p>
        </div>
        {count > 0 && <ChevronRight className={cn('mt-1 size-3.5 shrink-0 text-fg-subtle transition-transform', open && 'rotate-90')} />}
      </button>
      {open && count > 0 && (
        <div className="mb-1 ml-[29px] flex flex-col gap-2 pr-2.5 pb-1">
          {set.summary.map((s) => (
            <div key={s.serviceId}>
              {set.summary.length > 1 && <p className="text-caption font-medium text-fg-muted">{s.name}</p>}
              <ul className="divide-y divide-border text-caption">
                {s.settings.map((f) => (
                  <li key={f.path} className="flex justify-between gap-3 py-1">
                    <span className="truncate text-fg">{settingLabel(f.path)}</span>
                    <span className="truncate font-mono text-fg-muted">
                      {settingValue(f.path, f.from) ?? 'not set'} → {settingValue(f.path, f.to) ?? 'not set'}
                    </span>
                  </li>
                ))}
                {[...s.variables, ...s.shared].map((v, i) => (
                  <li key={`${v.key}:${i}`} className="flex justify-between gap-3 py-1">
                    <span className="truncate font-mono text-fg">{v.key}</span>
                    <span className="shrink-0 text-fg-muted">
                      {i >= s.variables.length && 'shared, '}
                      {v.change}
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      )}
    </li>
  )
}
