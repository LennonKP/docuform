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

  const response = await fetch(`/api${endpoint}`, {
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
