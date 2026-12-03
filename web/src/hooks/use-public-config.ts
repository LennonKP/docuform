import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'

export function usePublicConfig() {
  return useQuery({
    queryKey: ['public-config'],
    queryFn: async (): Promise<{ signupEnabled: boolean }> => {
      const response = await api.get('/public/config')
      return response.json()
    },
    staleTime: 0,
    refetchOnWindowFocus: true,
  })
}
