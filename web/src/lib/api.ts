interface RequestOptions extends Omit<RequestInit, 'body'> {
  body?: unknown
}

export class ApiError extends Error {
  constructor(
    public response: Response,
    public status: number,
    public statusText: string,
  ) {
    super(statusText)
  }
}

async function apiClient(
  endpoint: string,
  options: RequestOptions = {},
): Promise<Response> {
  const { body, headers, ...rest } = options

  const API_BASE = (import.meta.env.VITE_API_URL || '/api').replace(/\/$/, '')
  const response = await fetch(`${API_BASE}${endpoint}`, {
    headers: {
      'Content-Type': 'application/json',
      ...headers,
    },
    credentials: 'include',
    body: body ? JSON.stringify(body) : undefined,
    ...rest,
  })

  if (!response.ok) {
    throw new ApiError(response, response.status, response.statusText)
  }

  return response
}

export const api = {
  get: (route: string, opts?: RequestOptions) =>
    apiClient(route, { ...opts, method: 'GET' }),
  post: (route: string, opts?: RequestOptions) =>
    apiClient(route, { ...opts, method: 'POST' }),
  put: (route: string, opts?: RequestOptions) =>
    apiClient(route, { ...opts, method: 'PUT' }),
  delete: (route: string, opts?: RequestOptions) =>
    apiClient(route, { ...opts, method: 'DELETE' }),
}
