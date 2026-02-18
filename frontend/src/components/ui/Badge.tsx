import { cn } from '../../lib/utils'
import { type TaskPriority, type TaskStatus } from '../../api/tasks'

const priorityColors: Record<TaskPriority, string> = {
  low: 'bg-gray-100 text-gray-600',
  medium: 'bg-yellow-100 text-yellow-700',
  high: 'bg-orange-100 text-orange-700',
  critical: 'bg-red-100 text-red-700',
}

const statusColors: Record<TaskStatus, string> = {
  backlog: 'bg-gray-100 text-gray-600',
  todo: 'bg-blue-100 text-blue-700',
  in_progress: 'bg-purple-100 text-purple-700',
  done: 'bg-green-100 text-green-700',
  cancelled: 'bg-gray-100 text-gray-400 line-through',
}

export function PriorityBadge({ priority }: { priority: TaskPriority }) {
  return (
    <span className={cn('px-2 py-0.5 rounded text-xs font-medium', priorityColors[priority])}>
      {priority}
    </span>
  )
}

export function StatusBadge({ status }: { status: TaskStatus }) {
  const label = status.replace('_', ' ')
  return (
    <span className={cn('px-2 py-0.5 rounded text-xs font-medium', statusColors[status])}>
      {label}
    </span>
  )
}
