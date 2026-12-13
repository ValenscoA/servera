import { ArrowUpCircle, Box } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'

/**
 * The image a service runs, as one card: its name, a line about it, and under it, in the colour of
 * change, a newer image when there is one, with the action that takes it.
 */
export function ImageCard({ image, about, update }: { image: ReactNode; about?: ReactNode; update?: ReactNode }) {
  return (
    <div className="overflow-hidden rounded-card bg-surface-2/60">
      <div className="flex items-center gap-3.5 px-4 py-3.5">
        <Box className="size-[18px] shrink-0 text-fg-muted" aria-hidden />
        <div className="min-w-0 flex-1">
          <p className="truncate font-mono text-lead">{image}</p>
          {about && <p className="mt-0.5 text-caption leading-snug text-fg-muted">{about}</p>}
        </div>
      </div>
      {update}
    </div>
  )
}

/** A newer image: what it is, and the button that takes it. Alone, or as the foot of an ImageCard. */
export function UpdateStrip({ title, detail, action, alone }: { title: ReactNode; detail?: ReactNode; action?: ReactNode; alone?: boolean }) {
  return (
    <div className={cn('flex items-center gap-3.5 bg-change-soft px-4 py-3', alone && 'rounded-card')}>
      <ArrowUpCircle className="size-[18px] shrink-0 text-change" aria-hidden />
      <p className="min-w-0 flex-1 text-body leading-snug">
        <span className="font-medium text-change">{title}</span>
        {detail && <span className="text-fg-muted"> · {detail}</span>}
      </p>
      {action}
    </div>
  )
}
