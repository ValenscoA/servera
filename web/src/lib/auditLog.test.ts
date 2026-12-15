import { describe, expect, it } from 'vitest'
import { auditActor, auditSentence } from './auditLog'
import type { AuditEntry } from './types'

const entry = (action: string, targetName = '', actor: Partial<AuditEntry['actor']> = {}): AuditEntry =>
  ({ id: 'x', at: '', action, targetKind: '', targetName, data: {}, actor: { kind: 'user', name: 'Ada', ...actor } }) as AuditEntry

describe('auditSentence', () => {
  it('reads common actions by rule', () => {
    expect(auditSentence(entry('service.create', 'api'))).toBe('created service api')
    expect(auditSentence(entry('domain.delete', 'shop.example.com'))).toBe('deleted domain shop.example.com')
    expect(auditSentence(entry('node.update', 'node2'))).toBe('changed server node2')
  })
  it('has whole sentences where the rule would read badly', () => {
    expect(auditSentence(entry('variables.update', 'api'))).toBe('changed the variables of api')
    expect(auditSentence(entry('database.standby.add', 'Postgres'))).toBe('added a standby to Postgres')
    expect(auditSentence(entry('settings.smtp'))).toBe('changed the email server')
  })
  it('still says something for an action it does not know', () => {
    expect(auditSentence(entry('widget.frobnicate', 'w1'))).toBe('frobnicate widget w1')
  })
})

describe('auditActor', () => {
  it('names who did it, and how', () => {
    expect(auditActor(entry('x', '', { kind: 'token' }))).toBe('Ada (API token)')
    expect(auditActor(entry('x', '', { kind: 'system', name: '' }))).toBe('Servera')
  })
})
