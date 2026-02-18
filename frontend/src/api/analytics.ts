import api from './client'

export interface AnalyticsOverview {
  average_completion_time_hours: number | null
  overdue_ratio: number
  workload_coefficient: number
  recommendations: string[]
}

export interface WeekdayProductivity {
  day: number
  day_name: string
  completed_count: number
}

export interface DailyWorkload {
  date: string
  task_count: number
}

export interface ProductivityData {
  productivity_by_weekday: WeekdayProductivity[]
  daily_workload: DailyWorkload[]
}

export const analyticsApi = {
  overview: () => api.get<AnalyticsOverview>('/analytics/overview'),
  productivity: () => api.get<ProductivityData>('/analytics/productivity'),
}
