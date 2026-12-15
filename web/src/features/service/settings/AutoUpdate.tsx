import { Select } from '@/components/ui/Input'
import { cn } from '@/lib/cn'
import type { UpdateWindow } from '@/lib/types'
import { DAYS, DEFAULT_WINDOW, HOURS, hh, localHint } from '@/lib/updateWindow'
import { ToggleSetting } from './primitives'

/**
 * Update automatically (ADR 0053): a newer image of the tag is applied by itself inside a window,
 * once; a database still goes through its checks first. Times are UTC, as servers keep them, with
 * the browser's own time beside them.
 */
export function AutoUpdateSetting({
  value,
  onChange,
  isDatabase,
}: {
  value: UpdateWindow | undefined
  onChange: (w: UpdateWindow | undefined) => void
  isDatabase: boolean
}) {
  const w = value ?? DEFAULT_WINDOW
  const days = w.days ?? []
  const toggleDay = (d: number) => {
    const next = days.includes(d) ? days.filter((x) => x !== d) : [...days, d].sort()
    // Every day picked is the same as none: say it the short way.
    onChange({ ...w, days: next.length === 7 ? [] : next })
  }
  const hint = localHint(w)
  return (
    <ToggleSetting
      title="Update automatically"
      description={
        isDatabase
          ? 'Take a newer image of the tag by itself, in this window. It is checked against the data first, as with Update.'
          : 'Take a newer image of the tag by itself, in this window.'
      }
      keywords="image update automatic maintenance window patch security"
      checked={!!value}
      onChange={(on) => onChange(on ? DEFAULT_WINDOW : undefined)}
    >
      <div className="flex flex-col gap-3">
        <div className="flex flex-wrap gap-1.5" role="group" aria-label="Days">
          {DAYS.map(([d, letter, name]) => {
            const on = days.length === 0 || days.includes(d)
            return (
              <button
                key={d}
                type="button"
                aria-pressed={on}
                aria-label={name}
                title={name}
                onClick={() => toggleDay(d)}
                className={cn(
                  'grid size-8 place-items-center rounded-full text-caption font-medium transition-colors',
                  on ? 'bg-accent text-accent-fg' : 'bg-surface-2 text-fg-muted hover:text-fg',
                )}
              >
                {letter}
              </button>
            )
          })}
        </div>
        <div className="flex flex-wrap items-center gap-2 text-body text-fg-muted">
          From
          {/* Wrapped: the select's own width is full, and the wrapper sets it. */}
          <span className="w-24">
            <Select aria-label="Window starts" value={w.startHour} onChange={(e) => onChange({ ...w, startHour: Number(e.target.value) })}>
              {HOURS.map((h) => (
                <option key={h} value={h}>
                  {hh(h)}
                </option>
              ))}
            </Select>
          </span>
          to
          <span className="w-24">
            <Select aria-label="Window ends" value={w.endHour} onChange={(e) => onChange({ ...w, endHour: Number(e.target.value) })}>
              {HOURS.map((h) => (
                <option key={h} value={h}>
                  {hh(h)}
                </option>
              ))}
            </Select>
          </span>
          UTC
        </div>
        <p className="text-xs text-fg-muted">
          {w.startHour === w.endHour ? 'Any time of the day.' : w.startHour > w.endHour ? 'Runs past midnight.' : ''} {hint && `${hint}.`} The
          update is tried once per new image; a failed one is not retried, and the service keeps its current image.
        </p>
      </div>
    </ToggleSetting>
  )
}
