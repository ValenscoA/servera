import { describe, expect, it } from 'vitest'
import { credentialFor, imageRepository } from './registries'

// The same cases as the server's TestCredentialForTakesTheLongestMatch.
describe('credentialFor', () => {
  const creds = [
    { registry: 'ghcr.io', username: 'any' },
    { registry: 'ghcr.io/acme', username: 'acme' },
    { registry: 'docker.io/acme', username: 'hub' },
  ]
  const cases: Array<[string, string | undefined]> = [
    ['ghcr.io/acme/api:1', 'acme'],
    ['ghcr.io/acme/api@sha256:' + 'a'.repeat(64), 'acme'],
    ['ghcr.io/acme-other/api:1', 'any'],
    ['ghcr.io/someone/tool', 'any'],
    ['acme/api:2', 'hub'],
    ['docker.io/acme/api', 'hub'],
    ['redis:8', undefined],
    ['quay.io/acme/api', undefined],
  ]
  it.each(cases)('%s is pulled as %s', (ref, want) => {
    expect(credentialFor(creds, ref)?.username).toBe(want)
  })
})

describe('imageRepository', () => {
  it('reads Docker Hub short names, ports and tags', () => {
    expect(imageRepository('redis')).toBe('docker.io/library/redis')
    expect(imageRepository('registry.example.com:5000/team/app:1.2')).toBe('registry.example.com:5000/team/app')
    expect(imageRepository('index.docker.io/acme/api')).toBe('docker.io/acme/api')
    expect(imageRepository('')).toBeNull()
  })
})
