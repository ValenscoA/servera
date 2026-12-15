import { useQuery } from '@tanstack/react-query'
import { api } from './api'
import { keys } from './queries'

/** What a serverless function is doing, from its gateway (ADR 0067); refreshed every few seconds. */
export function useFunctionActivity(serviceId: string, environmentId: string, enabled: boolean) {
  return useQuery({
    queryKey: keys.functionActivity(serviceId, environmentId),
    queryFn: () => api.functionActivity(serviceId, environmentId),
    enabled,
    refetchInterval: 5_000,
  })
}

/** "Idle", "1 instance", "2 instances · 3 in flight": a serverless function's state in a few words. */
export function activitySummary(a: { running: number; paused: number; starting: number; inFlight: number }) {
  if (a.starting > 0 && a.running === 0) return 'Starting'
  if (a.running === 0 && a.paused > 0) return 'Paused'
  if (a.running === 0) return 'Idle'
  const n = `${a.running} ${a.running === 1 ? 'instance' : 'instances'}`
  return a.inFlight > 0 ? `${n} · ${a.inFlight} in flight` : n
}
