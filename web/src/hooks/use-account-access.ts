import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'

export interface AccountAccess {
  active: boolean
  activeUntil: string | null
  kind?: string
  plan: string
  permissions: Record<string, boolean>
  quotas: Record<string, number>
  usage: Record<string, number>
}
export function useAccountAccess() {
  return useQuery({
    queryKey: ['account-access'],
    queryFn: async (): Promise<AccountAccess> => (await api.get('/account/access')).json(),
    staleTime: 0,
  })
}
