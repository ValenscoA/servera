import { MARK_HALVES } from '@/app/mark'
import { cn } from '@/lib/cn'

const SIZES = {
  xs: 'size-4 rounded',
  sm: 'size-5 rounded-xs',
  md: 'size-6 rounded-xs',
  lg: 'size-8 rounded-control',
  xl: 'size-16 rounded-card',
} as const

/**
 * A project's logo, or, without one, the Servera mark drawn as an outline on a quiet square: the
 * project is Servera's until it has a face of its own. It sits left of the project's name wherever
 * the name appears (the bar, the switcher, Projects, search).
 */
export function ProjectLogo({ logo, size = 'md', className }: { logo?: string; size?: keyof typeof SIZES; className?: string }) {
  if (logo) {
    return <img src={logo} alt="" aria-hidden className={cn('shrink-0 object-cover shadow-[0_0_0_1px_var(--border)]', SIZES[size], className)} />
  }
  return (
    <span aria-hidden className={cn('flex shrink-0 items-center justify-center bg-surface-3 text-fg-subtle', SIZES[size], className)}>
      <svg viewBox="3 3 26 26" className="size-[72%]" fill="none" stroke="currentColor" strokeWidth={size === 'xl' ? 0.9 : 1.6} strokeLinejoin="round">
        {MARK_HALVES.map((d) => (
          <path key={d} d={d} />
        ))}
      </svg>
    </span>
  )
}
