import api from './client'

export interface Project {
  id: string
  user_id: string
  name: string
  color: string
  is_archived: boolean
  created_at: string
}

export interface CreateProjectInput {
  name: string
  color: string
}

export interface UpdateProjectInput {
  name?: string
  color?: string
  is_archived?: boolean
}

export const projectsApi = {
  getAll: (params?: { limit?: number; offset?: number }) =>
    api.get<Project[]>('/projects', { params }),

  create: (data: CreateProjectInput) =>
    api.post<Project>('/projects', data),

  update: (id: string, data: UpdateProjectInput) =>
    api.put<Project>(`/projects/${id}`, data),

  delete: (id: string) =>
    api.delete(`/projects/${id}`),
}
