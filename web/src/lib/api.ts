const messages: Record<string, string> = { mail_unavailable: 'Recuperação por e-mail temporariamente indisponível. Use seu convite de acesso ou fale com o administrador.', signup_closed: 'Novos cadastros temporariamente indisponíveis.', plan_required: 'Seu acesso está em modo de leitura. Um plano ativo é necessário.', quota_exceeded: 'Limite de uso do período atingido.', rate_limited: 'Muitas tentativas. Aguarde e tente novamente.', conversion_in_progress: 'Aguarde a conversão atual terminar.', request_already_processed: 'Esta solicitação já foi processada.', invalid_link_or_password: 'Link inválido ou expirado. A senha deve ter pelo menos 12 caracteres.', invalid_document: 'O documento contém conteúdo inválido ou excede os limites.', conversion_failed: 'Não foi possível converter o documento. Tente novamente.', invalid_origin: 'Não foi possível validar a origem da solicitação.', temporarily_unavailable: 'Serviço temporariamente indisponível.' }
interface RequestOptions extends Omit<RequestInit, 'body'> {
  body?: unknown
}

export class ApiError extends Error {
  constructor(
    public response: Response,
    public status: number,
    public statusText: string,
    public code?: string,
  ) {
    super(messages[code || ""] || statusText)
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
    const data = await response.clone().json().catch(() => null)
    throw new ApiError(response, response.status, response.statusText, data?.code)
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
