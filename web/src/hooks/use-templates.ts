import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  templatesApi,
  type CreateTemplateRequest,
  type UpdateTemplateRequest,
} from '@/lib/api/templates'

export const templateKeys = {
  all: ['templates'] as const,
  lists: () => [...templateKeys.all, 'list'] as const,
  list: () => [...templateKeys.lists()] as const,
  details: () => [...templateKeys.all, 'detail'] as const,
  detail: (id: string) => [...templateKeys.details(), id] as const,
}

export function useTemplates() {
  return useQuery({
    queryKey: templateKeys.list(),
    queryFn: async () => {
      const response = await templatesApi.findAll()
      if (!response.ok) {
        throw new Error('error getting templates')
      }
      const data = await response.json()
      return data ?? []
    },
  })
}

export function useTemplate(id: string) {
  return useQuery({
    queryKey: templateKeys.detail(id),
    queryFn: async () => {
      const response = await templatesApi.findById(id)
      if (!response.ok) {
        throw new Error('error getting template')
      }
      return await response.json()
    },
    enabled: !!id,
  })
}

export function useCreateTemplate() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: CreateTemplateRequest) => {
      const response = await templatesApi.create(data)
      if (!response.ok) {
        throw new Error('error creating template')
      }
      return await response.json()
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: templateKeys.lists() })
    },
  })
}

export function useUpdateTemplate() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async ({
      id,
      data,
    }: {
      id: string
      data: UpdateTemplateRequest
    }) => {
      const response = await templatesApi.update(id, data)
      if (!response.ok) {
        throw new Error('error updating template')
      }
      return await response.json()
    },
    onSuccess: (data) => {
      if (data) {
        queryClient.invalidateQueries({ queryKey: templateKeys.lists() })
        queryClient.setQueryData(templateKeys.detail(data.id), data)
      }
    },
  })
}
