import { Braces, ChevronRight, Ellipsis, Eye, EyeOff, FileText, Globe2, LockKeyhole, Pencil, Plus, Search, Trash2, TriangleAlert, X } from 'lucide-react'
import { useMemo, useRef, useState, type ClipboardEvent, type ReactNode } from 'react'
import { toast } from 'sonner'
import { ServiceIcon } from '@/components/ServiceIcon'
import { Button } from '@/components/ui/Button'
import { ConfirmDialog } from '@/components/ui/ConfirmDialog'
import { CopyButton } from '@/components/ui/CopyButton'
import { IconButton } from '@/components/ui/IconButton'
import { InfoTip } from '@/components/ui/InfoTip'
import { Input } from '@/components/ui/Input'
import { MenuContent, MenuItem, MenuRoot, MenuSeparator, MenuTrigger } from '@/components/ui/Menu'
import { Tooltip } from '@/components/ui/Tooltip'
import { cn } from '@/lib/cn'
import { isValidKey, parseDotenv, toDotenv } from '@/lib/dotenv'
import type { SourceConfig, Variable, VariablesPatch } from '@/lib/types'
import { splitReferences } from '@/lib/references'
import { ReferenceInput, useReferences, type ReferenceContext, type ReferenceInputHandle } from './ReferenceInput'


export interface VariablesEditorProps {
  variables: Variable[]
  /** Final values after reference expansion (service variables only). */
  resolved?: Record<string, string>
  warnings?: string[]
  onPatch: (patch: VariablesPatch) => Promise<unknown>
  saving: boolean
  /** Where the values are written, for reference autocomplete and highlighting. */
  references?: ReferenceContext
  emptyHint: string
  /** Variables changed since the running deployment, marked in blue. */
  changed?: Record<string, 'added' | 'edited' | 'removed'>
  /** The list's heading; empty when the page around it already names it. */
  title?: string
  /** An (i) beside the title, for what this list is. */
  info?: ReactNode
  /** Names of the variables Servera provides the service (values in resolved). */
  provided?: string[]
  /** How another service refers to this one, e.g. "api" in ${{api.NAME}}. */
  slug?: string
  /** Names whose resolved value is not shown: sealed ones, and those that reference one (ADR 0051). */
  sealedNames?: string[]
}

export function VariablesEditor({
  variables,
  resolved,
  warnings,
  onPatch,
  saving,
  references,
  emptyHint,
  changed,
  title,
  info,
  provided,
  slug,
  sealedNames,
}: VariablesEditorProps) {
  const [raw, setRaw] = useState(false)
  const [filter, setFilter] = useState('')
  const [searching, setSearching] = useState(false)
  const sorted = useMemo(() => [...variables].sort((a, b) => a.key.localeCompare(b.key)), [variables])
  const visible = filter ? sorted.filter((v) => v.key.toLowerCase().includes(filter.toLowerCase())) : sorted
  const removed = Object.entries(changed ?? {}).filter(
    ([k, c]) => c === 'removed' && (!filter || k.toLowerCase().includes(filter.toLowerCase())),
  )

  if (raw) {
    return (
      <RawEditor
        variables={variables}
        references={references}
        saving={saving}
        onCancel={() => setRaw(false)}
        onSave={async (patch) => {
          await onPatch(patch)
          setRaw(false)
        }}
      />
    )
  }

  return (
    <div className="flex flex-col gap-6">
      {warnings && warnings.length > 0 && (
        <ul className="flex flex-col gap-1" role="status">
          {warnings.map((w) => (
            <li key={w} className="flex items-start gap-1.5 text-caption text-warning">
              <TriangleAlert className="mt-0.5 size-3.5 shrink-0" />
              {w}
            </li>
          ))}
        </ul>
      )}

      <section className="flex flex-col gap-2">
        <div className="flex h-8 items-center gap-2">
          {searching || filter ? (
            <div className="relative flex-1">
              <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-fg-subtle" aria-hidden />
              <Input
                aria-label="Filter variables"
                placeholder="Filter variables"
                autoFocus
                className="h-8 pl-8"
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
                onBlur={() => !filter && setSearching(false)}
                onKeyDown={(e) => {
                  if (e.key === 'Escape') {
                    e.stopPropagation()
                    setFilter('')
                    setSearching(false)
                  }
                }}
              />
            </div>
          ) : title === '' ? (
            // The page around it names the list already.
            <span className="flex-1" />
          ) : (
            <h3 className="flex min-w-0 flex-1 items-center gap-1.5 text-body font-semibold text-fg-muted">
              {title ?? 'Variables'}
              {variables.length > 0 && <span className="font-normal text-fg-subtle">{variables.length}</span>}
              {info}
            </h3>
          )}
          {variables.length > 8 && !searching && !filter && (
            <IconButton label="Search variables" onClick={() => setSearching(true)}>
              <Search className="size-4" />
            </IconButton>
          )}
          <Button size="sm" variant="ghost" icon={<FileText className="size-3.5" />} onClick={() => setRaw(true)}>
            Edit as Text
          </Button>
        </div>

        {!filter && (
          <AddRow
            existingKeys={variables.map((v) => v.key)}
            references={references}
            saving={saving}
            hint={variables.length === 0 ? emptyHint : undefined}
            onAdd={(set) => onPatch({ set })}
          />
        )}
        <ul className="-mx-2.5">
          {visible.map((v) => (
            <VariableRow
              key={v.id}
              variable={v}
              resolved={resolved?.[v.key]}
              fromSealed={!v.sealed && !!sealedNames?.includes(v.key)}
              change={changed?.[v.key]}
              references={references}
              saving={saving}
              onSave={(value) => onPatch({ set: { [v.key]: value } })}
              onSeal={() => onPatch({ seal: [v.key] })}
              onDelete={() => onPatch({ remove: [v.key] })}
            />
          ))}
          {removed.map(([k]) => (
            <li key={`removed:${k}`} className="flex min-h-10 items-center gap-4 rounded-control px-2.5" title="The running deployment still has it">
              <span className="w-[36%] shrink-0 truncate font-mono text-body text-fg-subtle line-through">{k}</span>
              <span className="flex items-center gap-1.5 text-caption text-change">
                <span className="size-1.5 rounded-full bg-change" aria-hidden />
                removed
              </span>
            </li>
          ))}
          {visible.length === 0 && variables.length > 0 && (
            <li className="px-2.5 py-3 text-body text-fg-muted">No variables match “{filter}”</li>
          )}
        </ul>
      </section>

      {provided && provided.length > 0 && resolved && <ProvidedVariables names={provided} values={resolved} filter={filter} slug={slug} />}
    </div>
  )
}

/** A value that is one reference and nothing else, e.g. ${{Postgres.DATABASE_URL}}. */
const WHOLE_REF = /^\s*\$\{\{\s*(?:([^{}]+?)\.)?([A-Za-z_][A-Za-z0-9_]*)\s*\}\}\s*$/

/** A secret in a resolved value, hidden: a URL's password, or all but the first few characters. */
function masked(v: string): string {
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(v)) return v.replace(/(:\/\/[^:/@]*:)[^@]*@/, '$1•••@')
  return v.length > 6 ? `${v.slice(0, 4)}•••` : '•••'
}

/**
 * A reference as what it points at: the service's icon and name and the variable, or the shared
 * or own variable. Not a secret itself, so never hidden; hovering shows the value it resolves to,
 * with its password hidden.
 */
function ReferenceChip({ value, resolved, references }: { value: string; resolved?: string; references?: ReferenceContext }) {
  const { refs, known } = useReferences(references)
  const m = WHOLE_REF.exec(value)
  if (!m) return null
  const scope = m[1]?.trim()
  const key = m[2]
  const path = (scope ? `${scope}.` : '') + key
  const svc = scope && scope !== 'shared' ? refs?.services.find((x) => x.name === scope || x.slug === scope) : undefined
  const broken = !!refs && !known.has(path.toLowerCase())
  const chip = (
    <span
      className={cn(
        'inline-flex max-w-full items-center gap-1.5 rounded-xs py-0.5 pr-2 pl-1 text-caption',
        broken ? 'bg-warning-soft text-warning' : 'bg-[color-mix(in_srgb,var(--fg)_7%,transparent)] text-fg',
      )}
    >
      <span className="flex size-4 shrink-0 items-center justify-center text-fg-muted">
        {svc ? (
          <ServiceIcon service={{ kind: svc.kind as never, template: svc.template, icon: svc.icon }} source={{ type: svc.sourceType, repo: svc.repo } as SourceConfig} size="xs" />
        ) : scope === 'shared' ? (
          <Globe2 className="size-3.5" />
        ) : (
          <Braces className="size-3.5" />
        )}
      </span>
      <span className="truncate">
        {scope && <span className="text-fg-muted">{svc?.name ?? (scope === 'shared' ? 'Shared' : scope)} › </span>}
        <span className="font-mono text-caption">{key}</span>
      </span>
    </span>
  )
  const tip = broken ? 'Points at no variable in this environment' : resolved ? masked(resolved) : undefined
  return tip ? <Tooltip content={<span className="font-mono text-micro break-all">{tip}</span>}>{chip}</Tooltip> : chip
}

function VariableRow({
  variable,
  resolved,
  fromSealed,
  change,
  references,
  saving,
  onSave,
  onSeal,
  onDelete,
}: {
  variable: Variable
  resolved?: string
  /** It references a sealed variable, so its resolved value is not shown. */
  fromSealed?: boolean
  change?: 'added' | 'edited' | 'removed'
  references?: ReferenceContext
  saving: boolean
  onSave: (value: string) => Promise<unknown>
  onSeal: () => Promise<unknown>
  onDelete: () => Promise<unknown>
}) {
  const [revealed, setRevealed] = useState(false)
  const [editing, setEditing] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [confirmSeal, setConfirmSeal] = useState(false)
  const [sealing, setSealing] = useState(false)
  const sealed = !!variable.sealed
  const whole = !sealed && WHOLE_REF.test(variable.value)
  // Sealing guards a secret written here; a reference's secret lives where it points.
  const canSeal = !sealed && !whole && !!variable.value

  if (editing) {
    return (
      <li className="rounded-control bg-surface-2 px-2.5 py-2">
        <InlineForm
          fixedKey={variable.key}
          // A sealed value cannot be shown, so it is replaced, not edited.
          initialValue={sealed ? '' : variable.value}
          placeholder={sealed ? 'New value (stays sealed)' : undefined}
          references={references}
          saving={saving}
          onCancel={() => setEditing(false)}
          onSave={async (_k, value) => {
            await onSave(value)
            setEditing(false)
          }}
        />
      </li>
    )
  }

  return (
    <li className="group flex min-h-10 items-center gap-4 rounded-control px-2.5 py-1.5 transition-colors hover:bg-surface-2 has-[[data-state=open]]:bg-surface-2">
      <span className="w-[36%] shrink-0 truncate font-mono text-body" title={variable.key}>
        {variable.key}
      </span>
      <button
        type="button"
        className="min-w-0 flex-1 cursor-text text-left"
        title="Click to edit"
        onClick={() => !window.getSelection()?.toString() && setEditing(true)}
      >
        {sealed ? (
          <span className="flex items-center gap-1.5 text-body text-fg-muted">
            <LockKeyhole className="size-3.5 shrink-0" aria-hidden />
            Sealed
          </span>
        ) : whole ? (
          <ReferenceChip value={variable.value} resolved={resolved} references={references} />
        ) : (
          <span className={cn('block font-mono text-body break-all', revealed ? 'text-fg' : 'text-fg-subtle')}>
            {!variable.value ? (
              <span className="italic">empty</span>
            ) : revealed ? (
              <ReferencedValue value={variable.value} references={references} />
            ) : (
              '••••••••'
            )}
          </span>
        )}
      </button>
      {fromSealed && (
        <Tooltip content="It references a sealed variable, so its value is not shown resolved">
          <LockKeyhole className="size-3.5 shrink-0 text-fg-subtle" aria-label="References a sealed variable" />
        </Tooltip>
      )}
      {change && (
        <span className="flex shrink-0 items-center gap-1.5 text-caption text-change" title="Not deployed yet">
          <span className="size-1.5 rounded-full bg-change" aria-hidden />
          {change}
        </span>
      )}
      <div className="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100 group-has-[[data-state=open]]:opacity-100 [@media(hover:none)]:opacity-100">
        {!sealed && !whole && variable.value && (
          <IconButton size="sm" label={revealed ? `Hide ${variable.key}` : `Show ${variable.key}`} onClick={() => setRevealed((r) => !r)}>
            {revealed ? <EyeOff className="size-3.5" /> : <Eye className="size-3.5" />}
          </IconButton>
        )}
        {!sealed && <CopyButton value={resolved ?? variable.value} label={`Copy ${variable.key}`} />}
        <MenuRoot>
          <MenuTrigger asChild>
            <IconButton size="sm" label={`${variable.key} actions`} tooltip={false}>
              <Ellipsis className="size-4" />
            </IconButton>
          </MenuTrigger>
          <MenuContent align="end">
            <MenuItem icon={<Pencil />} onSelect={() => setEditing(true)}>
              {sealed ? 'Replace Value' : 'Edit'}
            </MenuItem>
            {canSeal && (
              <MenuItem icon={<LockKeyhole />} onSelect={() => setConfirmSeal(true)}>
                Seal…
              </MenuItem>
            )}
            <MenuSeparator />
            <MenuItem icon={<Trash2 />} danger onSelect={() => setConfirmDelete(true)}>
              Delete…
            </MenuItem>
          </MenuContent>
        </MenuRoot>
      </div>
      <ConfirmDialog
        open={confirmSeal}
        onOpenChange={setConfirmSeal}
        title={`Seal ${variable.key}?`}
        description="Deployments keep getting it, but nobody can read it again: not here, in the CLI or through the API. Copies of this environment and pull request previews leave it out. Sealing cannot be undone; you can still replace the value."
        confirmLabel="Seal Variable"
        loading={sealing}
        onConfirm={() => {
          setSealing(true)
          void onSeal()
            .then(() => setConfirmSeal(false))
            .catch(() => undefined)
            .finally(() => setSealing(false))
        }}
      />
      <ConfirmDialog
        open={confirmDelete}
        onOpenChange={setConfirmDelete}
        title={`Delete ${variable.key}?`}
        description="It is gone from the next deployment."
        confirmLabel="Delete Variable"
        danger
        loading={deleting}
        onConfirm={() => {
          setDeleting(true)
          void onDelete()
            .then(() => setConfirmDelete(false))
            .catch(() => undefined)
            .finally(() => setDeleting(false))
        }}
      />
    </li>
  )
}

/**
 * The last row: a name and a value to add one variable, Enter to save. Pasting a .env file into
 * either field adds every variable in it.
 */
function AddRow({
  existingKeys,
  references,
  saving,
  hint,
  onAdd,
}: {
  existingKeys: string[]
  references?: ReferenceContext
  saving: boolean
  hint?: string
  onAdd: (set: Record<string, string>) => Promise<unknown>
}) {
  const [n, setN] = useState(0) // a new form after each add
  return (
    <div className="flex flex-col gap-1.5">
      <InlineForm
        key={n}
        existingKeys={existingKeys}
        references={references}
        saving={saving}
        onPasteEnv={async (set) => {
          const keys = Object.keys(set)
          const updated = keys.filter((k) => existingKeys.includes(k)).length
          await onAdd(set)
          toast.success(`${keys.length - updated} added${updated ? `, ${updated} updated` : ''}`)
          setN((x) => x + 1)
        }}
        onSave={async (key, value) => {
          await onAdd({ [key]: value })
          setN((x) => x + 1)
        }}
      />
      {hint && <p className="px-0.5 text-caption text-fg-subtle">{hint} Paste a .env file to add many at once.</p>}
    </div>
  )
}

function InlineForm({
  fixedKey,
  initialValue = '',
  placeholder = 'Value',
  existingKeys = [],
  references,
  saving,
  onCancel,
  onSave,
  onPasteEnv,
}: {
  fixedKey?: string
  initialValue?: string
  placeholder?: string
  existingKeys?: string[]
  references?: ReferenceContext
  saving: boolean
  onCancel?: () => void
  onSave: (key: string, value: string) => Promise<unknown>
  /** A pasted .env file, parsed: adds every variable in it. */
  onPasteEnv?: (set: Record<string, string>) => Promise<unknown>
}) {
  const [key, setKey] = useState(fixedKey ?? '')
  const [value, setValue] = useState(initialValue)
  const [touched, setTouched] = useState(false)
  const field = useRef<ReferenceInputHandle>(null)
  const formRef = useRef<HTMLFormElement>(null)
  const k = (fixedKey ?? key).trim()
  const keyError = !fixedKey
    ? !k
      ? 'Name is required'
      : !isValidKey(k)
        ? 'Letters, digits and underscores, not starting with a digit'
        : existingKeys.includes(k)
          ? 'Exists already: edit it above'
          : null
    : null
  const pasteEnv = (e: ClipboardEvent<HTMLElement>) => {
    const text = e.clipboardData.getData('text')
    if (!onPasteEnv || !text.includes('\n') || !text.includes('=')) return
    const parsed = parseDotenv(text)
    if (Object.keys(parsed.values).length < 2) return
    e.preventDefault()
    void onPasteEnv(parsed.values).catch(() => undefined)
  }

  return (
    <form
      ref={formRef}
      className="flex items-start gap-2"
      onPaste={pasteEnv}
      onSubmit={(e) => {
        e.preventDefault()
        setTouched(true)
        if (keyError || (!fixedKey && !k)) return
        void onSave(k, value).catch(() => undefined)
      }}
      onKeyDown={(e) => {
        if (e.key === 'Escape' && onCancel) {
          e.stopPropagation()
          onCancel()
        }
      }}
    >
      {fixedKey ? (
        <span className="w-[36%] shrink-0 truncate pt-2 font-mono text-body">{fixedKey}</span>
      ) : (
        <div className="w-[36%] shrink-0">
          <Input
            aria-label="New variable's name"
            placeholder="NEW_VARIABLE"
            spellCheck={false}
            className="font-mono"
            aria-invalid={(touched && !!keyError && !!key) || undefined}
            value={key}
            onChange={(e) => setKey(e.target.value.replace(/\s/g, '_'))}
          />
          {touched && keyError && key && <p className="mt-1 text-micro text-danger">{keyError}</p>}
        </div>
      )}
      <ReferenceInput
        ref={field}
        ariaLabel="Value"
        placeholder={placeholder}
        autoFocus={!!fixedKey}
        className="min-w-0 flex-1"
        value={value}
        onChange={setValue}
        context={references}
        onEnter={() => formRef.current?.requestSubmit()}
        trailing={
          references && (
            <Tooltip content="Reference a variable">
              <button
                type="button"
                aria-label="Reference a variable"
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => field.current?.startReference()}
                className="inline-flex size-7 items-center justify-center rounded-xs text-fg-muted transition-colors hover:bg-surface-3 hover:text-fg"
              >
                <Braces className="size-3.5" />
              </button>
            </Tooltip>
          )
        }
      />
      {fixedKey ? (
        <div className="flex shrink-0 items-center gap-1">
          <IconButton label="Cancel" onClick={onCancel}>
            <X className="size-4" />
          </IconButton>
          <Button size="md" type="submit" variant="primary" loading={saving} className="rounded-control">
            Save
          </Button>
        </div>
      ) : (
        <Button size="md" type="submit" variant="primary" loading={saving} disabled={!key.trim()} className="shrink-0 rounded-control" icon={<Plus className="size-3.5" />}>
          Add
        </Button>
      )}
    </form>
  )
}

/**
 * The variables Servera sets on the service at every deploy: its private and public names, ids,
 * Railway's names for imported apps, a bucket's credentials. Read-only, referenced like any other.
 */
function ProvidedVariables({ names, values, filter, slug }: { names: string[]; values: Record<string, string>; filter: string; slug?: string }) {
  const [open, setOpen] = useState(false)
  const shown = filter ? names.filter((n) => n.toLowerCase().includes(filter.toLowerCase())) : names
  const expanded = open || (!!filter && shown.length > 0)
  return (
    <section>
      <div className="flex items-center gap-1">
        <button
          type="button"
          onClick={() => setOpen((o) => !o)}
          aria-expanded={expanded}
          className="flex items-center gap-1.5 rounded-control py-1 text-body font-medium text-fg-muted transition-colors hover:text-fg"
        >
          <ChevronRight className={cn('size-3.5 transition-transform', expanded && 'rotate-90')} />
          Provided by Servera <span className="font-normal text-fg-subtle">{names.length}</span>
        </button>
        <InfoTip>
          Set on every deploy. Reference one as {'${{NAME}}'} here
          {slug ? <>, or as {`\${{${slug}.NAME}}`} from another service</> : null}.
          {names.some((n) => n.startsWith('RAILWAY_')) ? ' The RAILWAY_ names are the same values, for apps imported from Railway.' : null}
        </InfoTip>
      </div>
      {expanded && (
        <ul className="-mx-2.5 mt-1">
          {shown.map((n) => (
            <ProvidedRow key={n} name={n} value={values[n] ?? ''} />
          ))}
        </ul>
      )}
    </section>
  )
}

function ProvidedRow({ name, value }: { name: string; value: string }) {
  const [revealed, setRevealed] = useState(false)
  return (
    <li className="group flex min-h-10 items-center gap-4 rounded-control px-2.5 py-1.5 transition-colors hover:bg-surface-2">
      <span className="w-[36%] shrink-0 truncate font-mono text-body text-fg-muted" title={name}>
        {name}
      </span>
      <span className={cn('min-w-0 flex-1 font-mono text-body break-all', revealed ? 'text-fg' : 'text-fg-subtle')}>
        {revealed ? value || <span className="italic">empty</span> : '••••••••'}
      </span>
      <div className="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100">
        <IconButton size="sm" label={revealed ? `Hide ${name}` : `Show ${name}`} onClick={() => setRevealed((r) => !r)}>
          {revealed ? <EyeOff className="size-3.5" /> : <Eye className="size-3.5" />}
        </IconButton>
        <CopyButton value={value} label={`Copy ${name}`} />
      </div>
    </li>
  )
}

function RawEditor({
  variables,
  references,
  saving,
  onCancel,
  onSave,
}: {
  variables: Variable[]
  references?: ReferenceContext
  saving: boolean
  onCancel: () => void
  onSave: (patch: VariablesPatch) => Promise<void>
}) {
  // Sealed values cannot be shown, so they are not in the text, and leaving them out deletes
  // nothing; a line with a sealed one's name replaces its value (ADR 0051).
  const sealedKeys = useMemo(() => variables.filter((v) => v.sealed).map((v) => v.key), [variables])
  const current = useMemo(() => Object.fromEntries(variables.filter((v) => !v.sealed).map((v) => [v.key, v.value])), [variables])
  const [text, setText] = useState(() => toDotenv(current))
  const parsed = useMemo(() => parseDotenv(text), [text])
  const set: Record<string, string> = {}
  for (const [k, v] of Object.entries(parsed.values)) if (current[k] !== v) set[k] = v
  const remove = Object.keys(current).filter((k) => !(k in parsed.values))
  const changes = Object.keys(set).length + remove.length

  return (
    <div className="flex flex-col gap-3">
      <p className="text-body text-fg-muted">
        Edit all variables as a <span className="font-mono">.env</span> file. Paste one in to bulk import. Lines removed
        here are deleted.
      </p>
      <ReferenceInput
        ariaLabel="Variables in .env format"
        autoFocus
        multiline
        rows={16}
        value={text}
        onChange={setText}
        context={references}
      />
      {sealedKeys.length > 0 && (
        <p className="flex items-start gap-1.5 text-xs text-fg-muted">
          <LockKeyhole className="mt-px size-3.5 shrink-0" aria-hidden />
          <span>
            {sealedKeys.length === 1 ? `${sealedKeys[0]} is sealed: it is not listed and stays as it is.` : `${sealedKeys.length} sealed variables are not listed and stay as they are.`}{' '}
            A line with a sealed name replaces its value.
          </span>
        </p>
      )}
      {parsed.errors.length > 0 && (
        <ul className="flex flex-col gap-0.5 text-xs text-danger" role="alert">
          {parsed.errors.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      )}
      <div className="flex items-center justify-between">
        <span className="text-xs text-fg-muted">
          {changes === 0
            ? 'No changes'
            : `${Object.keys(set).length} to add or update, ${remove.length} to delete`}
        </span>
        <div className="flex gap-2">
          <Button variant="ghost" onClick={onCancel}>
            Cancel
          </Button>
          <Button
            variant="primary"
            loading={saving}
            disabled={changes === 0 || parsed.errors.length > 0}
            onClick={() => void onSave({ set, remove }).catch(() => undefined)}
          >
            Save changes
          </Button>
        </div>
      </div>
    </div>
  )
}

/** A value with its ${{…}} references marked, amber when one points at nothing known. */
function ReferencedValue({ value, references }: { value: string; references?: ReferenceContext }) {
  const { refs, known } = useReferences(references)
  return (
    <>
      {splitReferences(value, refs ? known : undefined).map((p, i) =>
        p.ref ? (
          <span
            key={i}
            title={p.known ? undefined : 'Points at no variable in this environment'}
            className={cn(
              'rounded px-0.5 [box-decoration-break:clone]',
              p.known ? 'bg-[color-mix(in_srgb,var(--fg)_10%,transparent)]' : 'bg-warning-soft text-warning',
            )}
          >
            {p.text}
          </span>
        ) : (
          <span key={i}>{p.text}</span>
        ),
      )}
    </>
  )
}
