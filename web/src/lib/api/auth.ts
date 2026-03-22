import { api } from '../api'
import type { LoginFormData, SignupFormData } from '../auth.schema'

export interface AuthResponse {
  user: {
    id: string
    email: string
    name: string
  }
}

export const authApi = {
  signup: (data: SignupFormData) => api.post('/auth', { body: data }),
  login: (data: LoginFormData) => api.post('/auth/login', { body: data }),
  me: () => api.get('/auth/me'),
  logout: () => api.post('/auth/logout'),
}
