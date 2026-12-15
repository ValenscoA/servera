import { useQuery } from '@tanstack/react-query'
import { api } from './api'
import { keys } from './queries'

/** The provider someone last signed in with, to send them back there when their day is over (ADR 0065). */
export const LAST_PROVIDER = 'servera.sso'
/** Set once a page has sent the browser there on its own: never twice in a row. */
export const TRIED_PROVIDER = 'servera.sso-tried'

/** Signing out forgets the provider: the next sign-in is a choice, not a redirect. */
export function forgetSignInProvider() {
  localStorage.removeItem(LAST_PROVIDER)
}

export function useSignInOptions() {
  return useQuery({ queryKey: keys.signInOptions, queryFn: api.signInOptions, staleTime: 60_000 })
}

export function signInStartURL(id: string, redirect: string) {
  return `/api/v1/auth/sso/${id}/start?redirect=${encodeURIComponent(redirect)}`
}
