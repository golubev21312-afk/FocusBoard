import api from './client'

export type TaskStatus = 'backlog' | 'todo' | 'in_progress' | 'done' | 'cancelled'
export type TaskPriority = 'low' | 'medium' | 'high' | 'critical'

export interface Task {
  id: string
  project_id: string
  title: string
  description: string
  status: TaskStatus
  priority: TaskPriority
  estimated_minutes: number | null
  due_date: string | null
  created_at: string
  completed_at: string | null
}

export interface CreateTaskInput {
  project_id: string
  title: string
  description?: string
  status?: TaskStatus
  priority?: TaskPriority
  estimated_minutes?: number
  due_date?: string
}

export interface UpdateTaskInput {
  title?: string
  description?: string
  status?: TaskStatus
  priority?: TaskPriority
  estimated_minutes?: number
  due_date?: string
}

export interface TaskFilter {
  project_id?: string
  status?: TaskStatus
  priority?: TaskPriority
  limit?: number
  offset?: number
}

export const tasksApi = {
  getAll: (params?: TaskFilter) =>
    api.get<Task[]>('/tasks', { params }),

  create: (data: CreateTaskInput) =>
    api.post<Task>('/tasks', data),

  update: (id: string, data: UpdateTaskInput) =>
    api.put<Task>(`/tasks/${id}`, data),

  delete: (id: string) =>
    api.delete(`/tasks/${id}`),
}
