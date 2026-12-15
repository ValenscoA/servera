// Which saved registry credentials pull an image (ADR 0050), as the server decides it: the set whose
// registry is the longest prefix of the image's repository, at a slash. The dashboard uses it to say
// on a service what its image is pulled with; the server is what pulls.

/** The full name of an image's repository: "redis:8" is docker.io/library/redis. */
export function imageRepository(ref: string): string | null {
  let name = ref.trim().toLowerCase()
  if (!name) return null
  name = name.split('@')[0]
  const slash = name.lastIndexOf('/')
  const colon = name.lastIndexOf(':')
  if (colon > slash) name = name.slice(0, colon) // a tag, not a port
  const parts = name.split('/')
  const first = parts[0]
  let domain = 'docker.io'
  let path = name
  if (parts.length > 1 && (first.includes('.') || first.includes(':') || first === 'localhost')) {
    domain = first
    path = parts.slice(1).join('/')
  }
  if (['index.docker.io', 'registry-1.docker.io', 'registry.hub.docker.com'].includes(domain)) domain = 'docker.io'
  if (domain === 'docker.io' && !path.includes('/')) path = 'library/' + path
  return path ? `${domain}/${path}` : null
}

/** The set of credentials that pulls ref, or undefined for an anonymous pull. */
export function credentialFor<T extends { registry: string }>(creds: T[], ref: string): T | undefined {
  const repo = imageRepository(ref)
  if (!repo) return undefined
  let best: T | undefined
  for (const c of creds) {
    if ((repo === c.registry || repo.startsWith(c.registry + '/')) && (!best || c.registry.length > best.registry.length)) best = c
  }
  return best
}
