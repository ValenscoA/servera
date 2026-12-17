import { useState, type KeyboardEvent } from 'react'

/** How many suggestions a list shows at most. */
export const SHOWN = 200

/**
 * Choices under a field, filtered by what is typed: arrows move, Enter picks, Escape closes. The
 * field stays focused; the list only follows it.
 */
export function useSuggest(matches: string[], onPick: (s: string) => void) {
  const [focused, setFocused] = useState(false)
  const [dismissed, setDismissed] = useState(false)
  const [active, setActive] = useState(0)
  const [moved, setMoved] = useState(false)
  const open = focused && !dismissed && matches.length > 0
  const index = Math.min(active, Math.max(0, matches.length - 1))
  // A pick closes the list until the field changes again.
  const pick = (s: string) => {
    onPick(s)
    setActive(0)
    setMoved(false)
    setDismissed(true)
  }
  return {
    open,
    pick,
    active: index,
    moved,
    setActive,
    reset: () => {
      setActive(0)
      setMoved(false)
      setDismissed(false)
    },
    fieldProps: {
      onFocus: () => setFocused(true),
      onBlur: () => setFocused(false),
    },
    /** Handles the list's keys; answers true when it took the key. */
    onKeyDown: (e: KeyboardEvent): boolean => {
      if (!open) {
        if (e.key === 'ArrowDown' && matches.length > 0) {
          e.preventDefault()
          setDismissed(false)
          return true
        }
        return false
      }
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault()
        setMoved(true)
        const n = Math.min(matches.length, SHOWN)
        setActive((i) => (Math.min(i, n - 1) + (e.key === 'ArrowDown' ? 1 : n - 1)) % n)
        return true
      }
      if (e.key === 'Escape') {
        e.preventDefault()
        e.stopPropagation()
        setDismissed(true)
        return true
      }
      if (e.key === 'Enter' && matches[index] !== undefined) {
        e.preventDefault()
        pick(matches[index])
        return true
      }
      return false
    },
  }
}
