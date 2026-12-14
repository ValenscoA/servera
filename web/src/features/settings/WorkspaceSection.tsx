import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ImagePlus } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { LogoPicker } from '@/components/LogoPicker'
import { Button } from '@/components/ui/Button'
import { ConfirmDialog } from '@/components/ui/ConfirmDialog'
import { DoneButton } from '@/components/ui/DoneButton'
import { Field, Input } from '@/components/ui/Input'
import { api, errorMessage } from '@/lib/api'
import { useFlash } from '@/lib/motion'
import { keys, useProjects } from '@/lib/queries'
import type { Workspace } from '@/lib/types'
import { setCurrentWorkspace, useWorkspace } from '@/lib/workspace'
import { Section } from './Pane'

/**
 * Settings → Workspace → General (ADR 0042): the current workspace's logo and name, and deleting it.
 * Owners and admins see it; the bar's menu leads here.
 */
export function WorkspaceSection({ workspace }: { workspace: Workspace }) {
  return (
    <div className="flex flex-col gap-10">
      <Section
        title="Workspace"
        info="The logo is shown next to the name in the bar and the workspace menu. Any image is cropped to a square from its centre."
      >
        <Identity key={workspace.id} workspace={workspace} />
      </Section>
      {workspace.role === 'owner' && <Delete workspace={workspace} />}
    </div>
  )
}

const refreshMe = (qc: ReturnType<typeof useQueryClient>) => qc.invalidateQueries({ queryKey: keys.me })

/** The logo (a square to click) and the name, saved together on one line. */
function Identity({ workspace }: { workspace: Workspace }) {
  const qc = useQueryClient()
  const [name, setName] = useState(workspace.name)
  const [saved, flashSaved] = useFlash()
  const save = useMutation({
    mutationFn: () => api.renameWorkspace(workspace.id, name.trim()),
    onSuccess: async () => {
      await refreshMe(qc)
      flashSaved()
    },
    onError: (e) => toast.error(errorMessage(e)),
  })
  const dirty = name.trim() !== workspace.name && name.trim() !== ''
  return (
    <div className="flex items-start gap-5">
      <LogoPicker
        logo={workspace.logo}
        label={workspace.name}
        placeholder={
          <span className="flex size-full items-center justify-center rounded-card text-fg-subtle shadow-[inset_0_0_0_1.5px_var(--border-strong)]">
            <ImagePlus className="size-5" />
          </span>
        }
        upload={(png) => api.setWorkspaceLogo(workspace.id, png).then(() => refreshMe(qc))}
        remove={() => api.deleteWorkspaceLogo(workspace.id).then(() => refreshMe(qc))}
      />
      <form
        className="flex min-w-0 flex-1 items-end gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (dirty) save.mutate()
        }}
      >
        <Field label="Name" htmlFor="ws-name" className="min-w-0 flex-1">
          <Input id="ws-name" maxLength={60} value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <DoneButton type="submit" variant="primary" disabled={!saved && !dirty} loading={save.isPending} done={saved} doneLabel="Saved">
          Save
        </DoneButton>
      </form>
    </div>
  )
}

/** Deleting the workspace: what stands in the way, if anything, and the name typed to confirm. */
function Delete({ workspace }: { workspace: Workspace }) {
  const { workspaces } = useWorkspace()
  const projects = useProjects()
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [confirm, setConfirm] = useState(false)
  const n = (projects.data ?? []).filter((p) => p.workspaceId === workspace.id).length
  const last = workspaces.length <= 1
  const remove = useMutation({
    mutationFn: () => api.deleteWorkspace(workspace.id),
    onSuccess: async () => {
      const next = workspaces.find((w) => w.id !== workspace.id)
      if (next) setCurrentWorkspace(next.id)
      await refreshMe(qc)
      setConfirm(false)
      toast.success(`${workspace.name} deleted`)
      void navigate({ to: '/' })
    },
    onError: (e) => toast.error(errorMessage(e)),
  })
  // Why it cannot be deleted yet, if it cannot.
  const blocked = last
    ? 'It is your only workspace. Create another before deleting this one.'
    : n > 0
      ? `It has ${n} ${n === 1 ? 'project' : 'projects'}. Move ${n === 1 ? 'it' : 'them'} to another workspace (the project's Settings → General) or delete ${n === 1 ? 'it' : 'them'} first.`
      : undefined
  return (
    <Section title="Delete workspace" info="Its members lose it from their lists. It cannot be undone.">
      <div className="flex items-center gap-4">
        <p className="min-w-0 flex-1 text-body text-fg-muted">{blocked ?? 'It has no projects, so it can be deleted.'}</p>
        <Button variant="destructive" disabled={!!blocked || !projects.isSuccess} onClick={() => setConfirm(true)}>
          Delete Workspace…
        </Button>
      </div>
      <ConfirmDialog
        open={confirm}
        onOpenChange={setConfirm}
        title={`Delete ${workspace.name}?`}
        description="Its members lose it from their lists. It cannot be undone."
        confirmLabel="Delete Workspace"
        confirmText={workspace.name}
        danger
        loading={remove.isPending}
        onConfirm={() => remove.mutate()}
      />
    </Section>
  )
}
