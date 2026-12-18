import type { ComposeService } from '@/lib/types'

/** Where a file dropped on a project's canvas waits for the import page. */
export const COMPOSE_HANDOFF = 'servera.compose'

/** How a database template reads in a sentence. */
export const DATABASE_NAMES: Record<string, string> = {
  postgres: 'PostgreSQL',
  mysql: 'MySQL',
  mariadb: 'MariaDB',
  redis: 'Redis',
  valkey: 'Redis (Valkey)',
  mongo: 'MongoDB',
}

/** The kind, template and icon a planned service's card shows. */
export function plannedKind(s: ComposeService): { kind: string; template: string; icon: string } {
  if (s.managed && s.database === 'bucket') return { kind: 'bucket', template: 'bucket', icon: 'bucket' }
  if (s.managed) return { kind: 'database', template: s.database ?? '', icon: s.database ?? '' }
  return { kind: 'app', template: '', icon: '' }
}

/** What a planned service becomes, in a few words: the card's subtitle. */
export function becomes(s: ComposeService): string {
  if (s.managed && s.database === 'bucket') return 'Bucket · managed'
  if (s.managed && s.database) return [DATABASE_NAMES[s.database] ?? s.database, s.version, '· managed'].filter(Boolean).join(' ')
  if (s.build) return `Builds from ${s.build.context}`
  return s.image
}
