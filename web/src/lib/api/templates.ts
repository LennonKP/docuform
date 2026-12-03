import { api } from '../api'

export interface Template {
  id: string
  userId: string
  name: string
  html: string
  json: string
  createdAt: string
  updatedAt: string
}

export interface CreateTemplateRequest {
  name: string
  html: string
  json: string
}

export interface UpdateTemplateRequest {
  name: string
  html: string
  json: string
}

export const templatesApi = {
  findAll: () => api.get('/templates'),
  findById: (id: string) => api.get(`/templates/${id}`),
  create: (data: CreateTemplateRequest) =>
    api.post('/templates', { body: data }),
  update: (id: string, data: UpdateTemplateRequest) =>
    api.put(`/templates/${id}`, { body: data }),
}

export interface GeneratePdfRequest {
  html: string
  title: string
}

export const documentsApi = {
  // Generate PDF using headless Chrome (chromedp)
  generatePdfChromedp: async (data: GeneratePdfRequest): Promise<Blob> => {
    const response = await api.post('/documents/generate/chromedp', {
      body: data,
      headers: { 'Idempotency-Key': crypto.randomUUID() },
    })

    if (!response.ok) {
      const text = await response.text()
      throw new Error(text || 'Failed to generate PDF')
    }
    return response.blob()
  },

  // Generate PDF using Gotenberg service
  generatePdfGotenberg: async (data: GeneratePdfRequest): Promise<Blob> => {
    const response = await api.post('/documents/generate/gotenberg', {
      body: data,
      headers: { 'Idempotency-Key': crypto.randomUUID() },
    })

    if (!response.ok) {
      const text = await response.text()
      throw new Error(text || 'Failed to generate PDF')
    }
    return response.blob() as Promise<Blob>
  },
}
