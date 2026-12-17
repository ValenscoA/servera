import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Smartphone } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/Button'
import { ConfirmDialog } from '@/components/ui/ConfirmDialog'
import { DialogContent, DialogRoot } from '@/components/ui/Dialog'
import { ErrorState } from '@/components/ui/EmptyState'
import { Skeleton, SkeletonRows } from '@/components/ui/Skeleton'
import { api, errorMessage } from '@/lib/api'
import { relativeTime } from '@/lib/format'
import { keys } from '@/lib/queries'
import type { Device, DevicePairing } from '@/lib/types'
import { Section, listClass } from '@/components/Pane'

/** Phones paired with the account (ADR 0075): each has a sign-in of its own, ended here. */
export function DevicesCard() {
  const qc = useQueryClient()
  const [connecting, setConnecting] = useState(false)
  const [unpairing, setUnpairing] = useState<Device | null>(null)
  // While the QR code shows, the list is read every two seconds: the dialog closes when the phone appears.
  const devices = useQuery({ queryKey: keys.devices, queryFn: api.devices, refetchInterval: connecting ? 2000 : false })
  const unpair = useMutation({
    mutationFn: (d: Device) => api.revokeDevice(d.id),
    onSuccess: (_r, d) => {
      toast.success(`${d.name} unpaired`)
      setUnpairing(null)
      void qc.invalidateQueries({ queryKey: keys.devices })
    },
  })
  const list = devices.data ?? []
  return (
    <Section
      title="Phones"
      count={list.length || undefined}
      info="The Servera app on your iPhone. Each phone signs in on its own, and stops the moment you unpair it."
      action={<Button size="sm" onClick={() => setConnecting(true)}>Connect a Phone</Button>}
    >
      {devices.isPending ? (
        <SkeletonRows rows={1} />
      ) : devices.isError ? (
        <ErrorState message={errorMessage(devices.error)} onRetry={() => void devices.refetch()} />
      ) : list.length === 0 ? (
        <p className="px-1 text-body text-fg-muted">No phone yet.</p>
      ) : (
        <ul className={listClass}>
          {list.map((d) => (
            <li key={d.id} className="flex items-center gap-3.5 px-3 py-3 transition-colors hover:bg-surface-2/60">
              <Smartphone className="size-[18px] shrink-0 text-fg-muted" aria-hidden />
              <div className="min-w-0 flex-1">
                <p className="truncate text-body font-medium">{d.name}</p>
                <p className="truncate text-caption text-fg-muted">
                  {[d.model, `paired ${relativeTime(d.createdAt)}`, d.notifications && 'notifications on'].filter(Boolean).join(' · ')}
                </p>
              </div>
              <span className="w-44 shrink-0 text-right text-caption text-fg-muted">
                {d.lastUsedAt ? `Active ${relativeTime(d.lastUsedAt)}` : 'Not used yet'}
              </span>
              <span className="flex w-20 shrink-0 justify-end">
                <Button size="sm" variant="ghost" onClick={() => setUnpairing(d)}>
                  Unpair
                </Button>
              </span>
            </li>
          ))}
        </ul>
      )}
      <ConnectDialog
        open={connecting}
        known={list}
        onOpenChange={setConnecting}
        onConnected={(d) => {
          setConnecting(false)
          toast.success(`${d.name} connected`)
        }}
      />
      <ConfirmDialog
        open={unpairing !== null}
        onOpenChange={(o) => !o && setUnpairing(null)}
        title={`Unpair ${unpairing?.name ?? 'this phone'}?`}
        description="The app on it signs out at once. You can connect it again with a new code."
        confirmLabel="Unpair"
        loading={unpair.isPending}
        onConfirm={() => unpairing && unpair.mutate(unpairing)}
      />
    </Section>
  )
}

/** A QR code that pairs one phone, for two minutes; a new one when it runs out. */
function ConnectDialog({
  open,
  known,
  onOpenChange,
  onConnected,
}: {
  open: boolean
  known: Device[]
  onOpenChange: (open: boolean) => void
  onConnected: (d: Device) => void
}) {
  const [now, setNow] = useState(() => Date.now())
  const pairing = useMutation({
    mutationFn: api.createDevicePairing,
    // The dialog shows a failure itself.
    meta: { silent: true },
    // The countdown starts from the code's arrival, not from when the page was opened.
    onSuccess: () => setNow(Date.now()),
  })
  const { mutate } = pairing
  // The phones listed when the code was made: one beyond them is the phone that just paired.
  const before = useRef<Set<string>>(new Set())
  useTicking(open, setNow)
  useEffect(() => {
    if (!open) return
    before.current = new Set(known.map((d) => d.id))
    mutate()
    // A new code each time the dialog opens; `known` changing while it shows is how a phone arrives.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, mutate])
  useEffect(() => {
    if (!open) return
    const fresh = known.find((d) => !before.current.has(d.id))
    if (fresh) onConnected(fresh)
  }, [open, known, onConnected])

  const p: DevicePairing | undefined = pairing.data
  const left = p ? Math.max(0, Math.round((new Date(p.expiresAt).getTime() - now) / 1000)) : 0
  const expired = !!p && left === 0
  return (
    <DialogRoot open={open} onOpenChange={onOpenChange}>
      <DialogContent title="Connect a phone">
        <div className="flex flex-col items-center gap-4 pt-1 pb-2 text-center">
          {pairing.isError ? (
            <ErrorState message={errorMessage(pairing.error)} onRetry={() => mutate()} />
          ) : !p || pairing.isPending ? (
            <Skeleton className="size-[208px] rounded-card" />
          ) : (
            <div
              className={expired ? 'size-[208px] overflow-hidden rounded-card bg-white p-2 opacity-20' : 'size-[208px] overflow-hidden rounded-card bg-white p-2'}
              role="img"
              aria-label="QR code that pairs a phone"
              dangerouslySetInnerHTML={{ __html: p.qr }}
            />
          )}
          <p className="text-body text-fg-muted">Scan it with your iPhone&rsquo;s camera, or from the Servera app.</p>
          {expired ? (
            <Button size="sm" onClick={() => mutate()}>
              New Code
            </Button>
          ) : (
            <p className="h-8 text-caption text-fg-subtle tabular-nums">
              {p && !pairing.isPending ? `Works for ${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}` : ''}
            </p>
          )}
        </div>
      </DialogContent>
    </DialogRoot>
  )
}

/** Sets the time every second while `on`. */
function useTicking(on: boolean, set: (now: number) => void) {
  useEffect(() => {
    if (!on) return
    const t = setInterval(() => set(Date.now()), 1000)
    return () => clearInterval(t)
  }, [on, set])
}
