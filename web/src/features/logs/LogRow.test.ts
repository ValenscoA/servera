import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import type { LogRecord } from '@/lib/types'
import { LogRow } from './LogsPage'

const sampleLog: LogRecord = {
  id: 42,
  ts: '2026-12-18T10:00:00.000Z',
  serviceId: 'svc-1',
  service: 'api-gateway',
  deploymentId: 'dep-1',
  replica: 'replica-0',
  stream: 'stdout',
  level: 'info',
  message: 'Handled request #42',
  attributes: { status: 200 },
}

describe('LogRow', () => {
  it('is memoized so appending log batches skips unchanged rows', () => {
    expect((LogRow as unknown as { $$typeof: symbol }).$$typeof).toBe(Symbol.for('react.memo'))
  })

  it('applies content-visibility and intrinsic block sizing to keep off-screen rows cheap', () => {
    const html = renderToStaticMarkup(
      createElement(LogRow, {
        log: sampleLog,
        compact: false,
        selected: false,
        focus: false,
        onSelect: () => {},
      }),
    )
    expect(html).toContain('[content-visibility:auto]')
    expect(html).toContain('[contain-intrinsic-block-size:auto_18px]')
    expect(html).toContain('id="log-42"')
    expect(html).toContain('Handled request #42')
  })
})
