import { useEffect } from 'react'
import { toast } from 'sonner'

/**
 * The workspaces a provider sign-in just joined, from the note the server leaves (ADR 0065): said
 * once, then forgotten.
 */
export function useJoinedNote() {
  useEffect(() => {
    const m = document.cookie.match(/(?:^|;\s*)servera_joined=([^;]*)/)
    if (!m) return
    document.cookie = 'servera_joined=; Max-Age=0; Path=/'
    try {
      const names = JSON.parse(decodeURIComponent(m[1])) as string[]
      if (names.length > 0) toast.success(`You joined ${names.length === 1 ? names[0] : names.slice(0, -1).join(', ') + ' and ' + names[names.length - 1]}`)
    } catch {
      // a note this release did not write
    }
  }, [])
}
