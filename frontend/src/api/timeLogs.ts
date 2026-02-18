import api from './client'

export interface TimeLog {
  id: string
  task_id: string
  start_time: string
  end_time: string | null
  duration_minutes: number | null
}

export const timeLogsApi = {
  start: (taskId: string) =>
    api.post<TimeLog>(`/tasks/${taskId}/start`),

  stop: (taskId: string) =>
    api.post<TimeLog>(`/tasks/${taskId}/stop`),

  getLogs: (taskId: string) =>
    api.get<TimeLog[]>(`/tasks/${taskId}/logs`),
}
