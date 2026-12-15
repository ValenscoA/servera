import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { KeyRound, Pencil, Trash2 } from 'lucide-react'
import { type FormEvent, useState } from 'react'
import { toast } from 'sonner'
import { Dot, Section, listClass } from '@/components/Pane'
import { GitHubMark } from '@/components/ServiceIcon'
import { Button } from '@/components/ui/Button'
import { CheckboxMark } from '@/components/ui/Checkbox'
import { ConfirmDialog } from '@/components/ui/ConfirmDialog'
import { CopyField } from '@/components/ui/CopyField'
import { DialogContent, DialogFooter, DialogRoot } from '@/components/ui/Dialog'
import { ErrorState } from '@/components/ui/EmptyState'
import { IconButton } from '@/components/ui/IconButton'
import { Field, Input, Select, Switch } from '@/components/ui/Input'
import { SkeletonRows } from '@/components/ui/Skeleton'
import { api, errorMessage } from '@/lib/api'
import { keys } from '@/lib/queries'
import type { SaveSignInProviderRequest, SignInProvider } from '@/lib/types'
import { useWorkspace } from '@/lib/workspace'

type Provider = SignInProvider

/**
 * Sign-in through identity providers (ADR 0065): OpenID Connect providers and GitHub, what the
 * sign-in page offers, and whether passwords stay for everyone or only the administrators.
 */
export function SignInSection() {
  const qc = useQueryClient()
  const settings = useQuery({ queryKey: keys.signInSettings, queryFn: api.signInSettings })
  const [editing, setEditing] = useState<Provider | 'new'>()
  const [removing, setRemoving] = useState<Provider>()
  const { workspaces } = useWorkspace()
  const refresh = () => Promise.all([qc.invalidateQueries({ queryKey: keys.signInSettings }), qc.invalidateQueries({ queryKey: keys.signInOptions })])
  const policy = useMutation({
    mutationFn: api.putSignInPolicy,
    onSuccess: (p) => {
      void refresh()
      toast.success(p.providersOnly ? 'Passwords are for administrators only' : 'Everyone can sign in with a password')
    },
    onError: (e) => toast.error(errorMessage(e)),
  })
  const remove = useMutation({
    mutationFn: (p: Provider) => api.deleteSignInProvider(p.id),
    onSuccess: (_, p) => {
      setRemoving(undefined)
      void refresh()
      toast.success(`${p.name} removed`)
    },
    onError: (e) => toast.error(errorMessage(e)),
  })
  const s = settings.data
  return (
    <div className="flex flex-col gap-10">
      <Section
        title="Identity providers"
        info="People sign in with an account they already have: Google, Microsoft, Okta, Keycloak or any OpenID Connect provider, or GitHub through this installation's GitHub App. A new person still needs an invitation, unless a provider lets an e-mail domain join a workspace."
        action={
          <Button size="sm" onClick={() => setEditing('new')}>
            Add Provider
          </Button>
        }
      >
        {settings.isPending ? (
          <SkeletonRows rows={2} />
        ) : settings.isError ? (
          <ErrorState message={errorMessage(settings.error)} onRetry={() => void settings.refetch()} />
        ) : s!.providers.length === 0 ? (
          <p className="text-body text-fg-muted">None yet: everyone signs in with a password.</p>
        ) : (
          <ul className={listClass}>
            {s!.providers.map((p) => (
              <li key={p.id} className="flex items-center gap-3.5 px-3 py-3">
                <span className="flex size-8 shrink-0 items-center justify-center rounded-control bg-surface-2">
                  {p.kind === 'github' ? <GitHubMark className="size-4" /> : <KeyRound className="size-4" />}
                </span>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-body font-medium">{p.name}</p>
                  <p className="truncate text-caption text-fg-muted">
                    {p.kind === 'github' ? "GitHub, through the installation's app" : hostOf(p.issuer)}
                    {p.allowedDomains.length > 0 && ` · ${p.allowedDomains.map((d) => '@' + d).join(', ')}`}
                    {p.joinWorkspaceId &&
                      ` · joins ${workspaces.find((w) => w.id === p.joinWorkspaceId)?.name ?? 'a workspace'} as ${p.joinRole}`}
                  </p>
                </div>
                <IconButton size="sm" label={`Edit ${p.name}`} onClick={() => setEditing(p)}>
                  <Pencil className="size-3.5" />
                </IconButton>
                <IconButton size="sm" label={`Remove ${p.name}`} onClick={() => setRemoving(p)}>
                  <Trash2 className="size-3.5" />
                </IconButton>
              </li>
            ))}
          </ul>
        )}
        {s && (
          <Field label="Redirect URI" htmlFor="sso-redirect" hint="Give this to the provider when you register Servera there.">
            <CopyField id="sso-redirect" value={s.redirectUri} label="Copy the redirect URI" />
          </Field>
        )}
      </Section>

      {s && s.providers.length > 0 && (
        <Section title="Passwords">
          <div className="flex items-center gap-4">
            <div className="min-w-0 flex-1">
              <p className="flex items-center gap-2 text-body font-medium">
                <Dot tone={s.policy.providersOnly ? 'success' : 'neutral'} />
                Only through identity providers
              </p>
              <p className="mt-0.5 text-body text-fg-muted">The installation's administrators keep their password, in case a provider is down.</p>
            </div>
            <Switch
              label="Only through identity providers"
              checked={s.policy.providersOnly}
              disabled={policy.isPending}
              onChange={(on) => policy.mutate(on)}
            />
          </div>
        </Section>
      )}

      <DialogRoot open={editing !== undefined} onOpenChange={(o) => !o && setEditing(undefined)}>
        {editing !== undefined && (
          <DialogContent
            size="lg"
            title={editing === 'new' ? 'Add an identity provider' : `Edit ${editing.name}`}
            description="Register Servera with the provider first, with the redirect URI, to get its client ID and secret."
          >
            <ProviderForm
              provider={editing === 'new' ? undefined : editing}
              onCancel={() => setEditing(undefined)}
              onSaved={(p) => {
                setEditing(undefined)
                void refresh()
                toast.success(`${p.name} saved`)
              }}
            />
          </DialogContent>
        )}
      </DialogRoot>
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(o) => !o && setRemoving(undefined)}
        title={`Remove ${removing?.name}?`}
        description="People who signed in with it sign in another way from now on. Their accounts stay."
        confirmLabel="Remove"
        loading={remove.isPending}
        onConfirm={() => removing && remove.mutate(removing)}
      />
    </div>
  )
}

function hostOf(issuer?: string) {
  try {
    return issuer ? new URL(issuer).host : ''
  } catch {
    return issuer ?? ''
  }
}

function ProviderForm({ provider, onCancel, onSaved }: { provider?: Provider; onCancel: () => void; onSaved: (p: Provider) => void }) {
  const { workspaces } = useWorkspace()
  const [kind, setKind] = useState<'oidc' | 'github'>(provider?.kind ?? 'oidc')
  const [name, setName] = useState(provider?.name ?? '')
  const [issuer, setIssuer] = useState(provider?.issuer ?? '')
  const [clientId, setClientId] = useState(provider?.clientId ?? '')
  const [secret, setSecret] = useState('')
  const [domains, setDomains] = useState((provider?.allowedDomains ?? []).join(', '))
  const [trust, setTrust] = useState(provider?.trustEmail ?? false)
  const [join, setJoin] = useState(provider?.joinWorkspaceId ?? '')
  const [role, setRole] = useState<'viewer' | 'member' | 'admin'>(provider?.joinRole ?? 'member')
  const save = useMutation({
    mutationFn: () => {
      const input: SaveSignInProviderRequest = {
        kind,
        name: name.trim(),
        issuer: kind === 'oidc' ? issuer.trim() : undefined,
        clientId: kind === 'oidc' ? clientId.trim() : undefined,
        clientSecret: kind === 'oidc' && secret ? secret : undefined,
        allowedDomains: domains
          .split(/[\s,]+/)
          .map((d) => d.trim())
          .filter(Boolean),
        trustEmail: kind === 'oidc' && trust,
        joinWorkspaceId: join || undefined,
        joinRole: role,
      }
      return provider ? api.updateSignInProvider(provider.id, input) : api.createSignInProvider(input)
    },
    onSuccess: onSaved,
  })
  const go = (e: FormEvent) => {
    e.preventDefault()
    save.mutate()
  }
  return (
    <form onSubmit={go} className="flex flex-col gap-5">
      {!provider && (
        <Field label="Provider" htmlFor="sso-kind">
          <Select
            id="sso-kind"
            value={kind}
            onChange={(e) => {
              const k = e.target.value === 'github' ? 'github' : 'oidc'
              setKind(k)
              if (k === 'github' && !name) setName('GitHub')
            }}
          >
            <option value="oidc">OpenID Connect (Google, Microsoft, Okta, Keycloak…)</option>
            <option value="github">GitHub, through the installation's GitHub App</option>
          </Select>
        </Field>
      )}
      <Field label="Name on the button" htmlFor="sso-name" hint={`Continue with ${name || '…'}`}>
        <Input id="sso-name" autoFocus required maxLength={40} value={name} onChange={(e) => setName(e.target.value)} placeholder="Google" />
      </Field>
      {kind === 'oidc' && (
        <>
          <Field label="Issuer" htmlFor="sso-issuer" hint="The provider's address, e.g. https://accounts.google.com">
            <Input id="sso-issuer" required value={issuer} onChange={(e) => setIssuer(e.target.value)} placeholder="https://" />
          </Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Client ID" htmlFor="sso-client">
              <Input id="sso-client" required value={clientId} onChange={(e) => setClientId(e.target.value)} />
            </Field>
            <Field label="Client secret" htmlFor="sso-secret">
              <Input
                id="sso-secret"
                type="password"
                autoComplete="off"
                required={!provider}
                value={secret}
                onChange={(e) => setSecret(e.target.value)}
                placeholder={provider?.hasSecret ? 'Keep the saved secret' : ''}
              />
            </Field>
          </div>
        </>
      )}
      <Field label="E-mail domains" htmlFor="sso-domains" hint="Only these may sign in this way. Empty: any address with an account or invitation.">
        <Input id="sso-domains" value={domains} onChange={(e) => setDomains(e.target.value)} placeholder="example.com" />
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Without an invitation, join" htmlFor="sso-join">
          <Select id="sso-join" value={join} onChange={(e) => setJoin(e.target.value)}>
            <option value="">No workspace: invitations only</option>
            {workspaces.map((w) => (
              <option key={w.id} value={w.id}>
                {w.name}
              </option>
            ))}
          </Select>
        </Field>
        {join && (
          <Field label="As" htmlFor="sso-role">
            <Select id="sso-role" value={role} onChange={(e) => setRole(e.target.value === 'admin' ? 'admin' : e.target.value === 'viewer' ? 'viewer' : 'member')}>
              <option value="viewer">Viewer</option>
              <option value="member">Member</option>
              <option value="admin">Admin</option>
            </Select>
          </Field>
        )}
      </div>
      {kind === 'oidc' && (
        <button type="button" role="checkbox" aria-checked={trust} onClick={() => setTrust((v) => !v)} className="flex items-start gap-2.5 text-left">
          <span className="mt-0.5">
            <CheckboxMark checked={trust} />
          </span>
          <span>
            <span className="block text-body font-medium">Trust its e-mail addresses</span>
            <span className="block text-caption text-fg-muted">
              For a provider that does not say an address was checked (Microsoft Entra). Only if you control who has an account there.
            </span>
          </span>
        </button>
      )}
      {save.error && <ErrorState message={errorMessage(save.error)} />}
      <DialogFooter>
        <Button variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" variant="primary" loading={save.isPending}>
          {provider ? 'Save' : 'Add Provider'}
        </Button>
      </DialogFooter>
    </form>
  )
}
