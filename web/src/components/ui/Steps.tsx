import type { ReactNode } from 'react'

/** A few numbered steps: where a URL or token comes from. */
export function Steps({ children }: { children: ReactNode[] }) {
  return (
    <ol className="flex flex-col gap-2 text-body text-fg-muted">
      {children.map((c, i) => (
        <li key={i} className="flex items-start gap-3">
          <span aria-hidden className="mt-px grid size-5 shrink-0 place-items-center rounded-full bg-surface-2 text-caption font-medium text-fg">
            {i + 1}
          </span>
          <span className="min-w-0 flex-1">{c}</span>
        </li>
      ))}
    </ol>
  )
}

/** A link out of Servera, in running text: to where a token is made, or a provider's docs. */
export function Ext({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a href={href} target="_blank" rel="noreferrer" className="font-medium text-fg underline decoration-border-strong underline-offset-2 hover:decoration-fg">
      {children}
    </a>
  )
}
