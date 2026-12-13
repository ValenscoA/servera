import * as RD from '@radix-ui/react-dialog'
import { TriangleAlert } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Button } from './Button'
import { Input } from './Input'

/**
 * A question before something important: what will happen, then Cancel and the action, the
 * action on the right in its colour. With `confirmText`, the name must be typed first. No symbol
 * over the title: the action's colour says it is destructive, and `warning` puts a small warning
 * sign beside the title only when something has gone wrong.
 */
export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  description,
  warning,
  children,
  confirmLabel,
  confirmText,
  danger,
  loading,
  onConfirm,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: ReactNode
  description?: ReactNode
  /** Something went wrong and the question is about going on anyway. */
  warning?: boolean
  children?: ReactNode
  confirmLabel: string
  confirmText?: string
  danger?: boolean
  loading?: boolean
  onConfirm: () => void
}) {
  const [typed, setTyped] = useState('')
  const ok = !confirmText || typed === confirmText
  function change(o: boolean) {
    if (!o) setTyped('') // Cancel too: a dialog opened again asks for the name again
    onOpenChange(o)
  }
  return (
    <RD.Root open={open} onOpenChange={change}>
      <RD.Portal>
        <RD.Overlay className="fixed inset-0 z-50 bg-overlay backdrop-blur-[6px] animate-fade-in" />
        <RD.Content
          className="fixed top-[22vh] left-1/2 z-50 w-[calc(100vw-2rem)] max-w-[440px] -translate-x-1/2 rounded-[20px] bg-surface p-6 shadow-pop animate-scale-in focus:outline-none"
          onOpenAutoFocus={(e) => {
            const field = (e.currentTarget as HTMLElement | null)?.querySelector<HTMLElement>('input')
            if (field) {
              e.preventDefault()
              field.focus()
            }
          }}
        >
          <RD.Title className="flex items-center gap-2 text-[17px] leading-snug font-semibold">
            {warning && <TriangleAlert className="size-[18px] shrink-0 text-danger" aria-hidden />}
            {title}
          </RD.Title>
          {description ? (
            <RD.Description className="mt-1.5 text-[13.5px] leading-relaxed text-fg-muted">{description}</RD.Description>
          ) : (
            <RD.Description className="sr-only">{typeof title === 'string' ? title : 'Confirm'}</RD.Description>
          )}
          <form
            className="mt-5 space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              if (ok) onConfirm()
            }}
          >
            {children}
            {confirmText && (
              <label className="block">
                <span className="mb-1.5 block text-[12.5px] text-fg-muted">
                  Type <span className="font-mono font-medium text-fg">{confirmText}</span> to confirm
                </span>
                <Input autoComplete="off" spellCheck={false} value={typed} onChange={(e) => setTyped(e.target.value)} />
              </label>
            )}
            <div className="flex justify-end gap-2 pt-1">
              <Button onClick={() => change(false)}>Cancel</Button>
              <Button type="submit" variant={danger ? 'danger' : 'primary'} disabled={!ok} loading={loading}>
                {confirmLabel}
              </Button>
            </div>
          </form>
        </RD.Content>
      </RD.Portal>
    </RD.Root>
  )
}
