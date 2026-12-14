import * as RD from '@radix-ui/react-dialog'
import { X } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'

export const DialogRoot = RD.Root
export const DialogTrigger = RD.Trigger
export const DialogClose = RD.Close

export function DialogContent({
  title,
  description,
  children,
  className,
  hideClose,
  size = 'md',
}: {
  title: ReactNode
  description?: ReactNode
  children: ReactNode
  className?: string
  hideClose?: boolean
  size?: 'md' | 'lg' | 'xl'
}) {
  return (
    <RD.Portal>
      <RD.Overlay className="fixed inset-0 z-50 bg-overlay backdrop-blur-[6px] animate-fade-in" />
      <RD.Content
        onOpenAutoFocus={(e) => {
          // Focus the first form field rather than the close button in the header.
          const field = (e.currentTarget as HTMLElement | null)?.querySelector<HTMLElement>(
            'input:not([type=hidden]):not([disabled]):not([readonly]), textarea:not([disabled]), select:not([disabled])',
          )
          e.preventDefault()
          // Without a field, the dialog itself takes focus: no ring on Cancel or the close button
          // the moment it opens, and Tab still reaches them.
          ;(field ?? (e.currentTarget as HTMLElement | null))?.focus()
        }}
        tabIndex={-1}
        className={cn(
          // One dialog for the whole app: a hairline and a deep shadow lift it off the dimmed page;
          // a header (title, a line of what it is for), the body, and a footer bar for the actions.
          'fixed top-[12vh] left-1/2 z-50 flex max-h-[80vh] w-[calc(100vw-2rem)] -translate-x-1/2 flex-col overflow-hidden rounded-panel',
          { md: 'max-w-[480px]', lg: 'max-w-[600px]', xl: 'max-w-[720px]' }[size],
          'bg-surface shadow-float animate-scale-in focus:outline-none',
          className,
        )}
      >
        <div className="flex items-start justify-between gap-4 px-6 pt-6 pb-5">
          <div className="min-w-0">
            <RD.Title className="text-title leading-snug font-semibold tracking-[-0.01em] text-fg">{title}</RD.Title>
            {description ? (
              <RD.Description className="mt-1.5 text-body leading-relaxed text-fg-muted">{description}</RD.Description>
            ) : (
              <RD.Description className="sr-only">{typeof title === 'string' ? title : 'Dialog'}</RD.Description>
            )}
          </div>
          {!hideClose && (
            <RD.Close
              aria-label="Close"
              className="-mt-1 -mr-2 inline-flex size-8 shrink-0 items-center justify-center rounded-control text-fg-muted transition-colors hover:bg-surface-2 hover:text-fg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
            >
              <X className="size-[18px] stroke-[1.75]" />
            </RD.Close>
          )}
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto px-6 pb-6">{children}</div>
      </RD.Content>
    </RD.Portal>
  )
}

/** The dialog's actions: a bar across its foot, a hairline above, the main action on the right. */
export function DialogFooter({ children }: { children: ReactNode }) {
  return (
    <div className="sticky -bottom-6 z-10 -mx-6 mt-6 -mb-6 flex items-center justify-end gap-2 border-t border-border bg-surface-2 px-6 py-4 [&_button]:h-9 [&_button]:px-4">
      {children}
    </div>
  )
}
