import { cn } from '@/lib/cn'
import { relativeTime } from '@/lib/format'
import { useFunctionActivity } from '@/lib/functionActivity'

/**
 * A serverless function's requests: how it runs now, its counts since its server's agent started,
 * the reason its last start failed, and its last requests.
 */
export function FunctionRequests({ serviceId, environmentId }: { serviceId: string; environmentId: string }) {
  const activity = useFunctionActivity(serviceId, environmentId, true)
  const a = activity.data
  if (!a?.serverless) return null
  return (
    <section>
      <div className="mb-3 flex items-baseline justify-between gap-3">
        <h3 className="text-subtitle font-semibold">Requests</h3>
        <span className="text-caption text-fg-muted tabular-nums">
          {a.requests} {a.requests === 1 ? 'request' : 'requests'}
          {a.errors > 0 && <span className="text-danger"> · {a.errors} failed</span>} · {a.coldStarts} cold{' '}
          {a.coldStarts === 1 ? 'start' : 'starts'}
        </span>
      </div>
      {a.lastError && <p className="mb-3 text-body text-danger">Its last start failed: {a.lastError}</p>}
      {(a.recent ?? []).length === 0 ? (
        <p className="text-body text-fg-muted">No requests since its server's agent started.</p>
      ) : (
        <ul className="-mx-2.5 text-body">
          {(a.recent ?? []).slice(0, 12).map((r) => (
            <li key={`${r.at}-${r.path}-${r.instance}`} className="flex items-center gap-3 rounded-control px-2.5 py-1.5">
              <span
                className={cn(
                  'w-10 shrink-0 font-medium tabular-nums',
                  r.status === 0 || r.status >= 500 ? 'text-danger' : r.status >= 400 ? 'text-warning' : 'text-success',
                )}
              >
                {r.status || '—'}
              </span>
              <span className="min-w-0 flex-1 truncate font-mono text-caption">
                <span className="text-fg-muted">{r.method}</span> {r.path}
              </span>
              {r.cold && <span className="shrink-0 text-caption text-fg-subtle">cold</span>}
              <span className="w-16 shrink-0 text-right text-caption text-fg-muted tabular-nums">{r.durationMs} ms</span>
              <span className="w-20 shrink-0 text-right text-caption text-fg-subtle">{relativeTime(new Date(r.at).toISOString())}</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
