import { describe, expect, it } from 'vitest'
import { orderDomains, primaryDomain } from './domainState'
import type { Domain, DomainDNS, DomainDNSState } from './types'

type D = Pick<Domain, 'hostname' | 'kind' | 'dns'>
// Only the DNS state matters here; the rest of the check is left out.
const d = (hostname: string, kind: D['kind'], state: DomainDNSState): D => ({
  hostname,
  kind,
  dns: { state } as DomainDNS,
})

describe('which domain a service shows', () => {
  it('shows a working custom domain before the generated one it was given first', () => {
    const domains = [d('www-site.example.work', 'generated', 'live'), d('servera.build', 'custom', 'live')]
    expect(primaryDomain(domains)?.hostname).toBe('servera.build')
    expect(orderDomains(domains).map((x) => x.hostname)).toEqual(['servera.build', 'www-site.example.work'])
  })

  it('keeps the generated domain first while the custom one does not reach the service yet', () => {
    const domains = [d('www-site.example.work', 'generated', 'live'), d('servera.build', 'custom', 'missing')]
    expect(primaryDomain(domains)?.hostname).toBe('www-site.example.work')
  })

  it('counts a Cloudflare-proxied custom domain as working', () => {
    expect(primaryDomain([d('gen.example.work', 'generated', 'live'), d('shop.example.com', 'custom', 'proxied')])?.hostname).toBe('shop.example.com')
  })

  it('never offers a wildcard as the address, and keeps the order they were added otherwise', () => {
    const domains = [d('*.apps.example.com', 'custom', 'live'), d('a.example.com', 'custom', 'live'), d('b.example.com', 'custom', 'live')]
    expect(primaryDomain(domains)?.hostname).toBe('a.example.com')
    expect(primaryDomain([d('*.apps.example.com', 'custom', 'live')])).toBeUndefined()
  })
})
