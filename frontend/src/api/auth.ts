import api from './client'

export interface AuthResponse {
  user: { id: string; email: string }
  access_token: string
  refresh_token: string
}

export const authApi = {
  register: (email: string, password: string) =>
    api.post<AuthResponse>('/auth/register', { email, password }),

  login: (email: string, password: string) =>
    api.post<AuthResponse>('/auth/login', { email, password }),

  logout: (refresh_token: string) =>
    api.post('/auth/logout', { refresh_token }),
}
