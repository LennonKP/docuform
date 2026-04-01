interface Env {
  API_URL?: string
}

export const onRequest = async (context: any) => {
  const request = context.request as Request
  const env = context.env as Env
  const url = new URL(request.url)

  if (!env.API_URL) {
    throw new Error('API_URL environment variable is not configured')
  }

  const backendBase = env.API_URL
  const backendPath = url.pathname.replace(/^\/api/, '')
  const targetUrl = new URL(backendPath + url.search, backendBase)
  const proxyRequest = new Request(targetUrl, request)
  proxyRequest.headers.set('X-Forwarded-Host', url.hostname)

  return fetch(proxyRequest)
}
