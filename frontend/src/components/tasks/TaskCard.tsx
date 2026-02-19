import { useState } from 'react'
import { useSortable } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { Clock, Calendar, Edit2, Trash2, ChevronDown, ChevronUp } from 'lucide-react'
import { type Task } from '../../api/tasks'
import { type TimeLog } from '../../api/timeLogs'
import { PriorityBadge } from '../ui/Badge'
import { TimeTracker } from './TimeTracker'
import { cn } from '../../lib/utils'

interface TaskCardProps {
  task: Task
  logs: TimeLog[]
  onEdit: (task: Task) => void
  onDelete: (id: string) => void
}

export function TaskCard({ task, logs, onEdit, onDelete }: TaskCardProps) {
  const [expanded, setExpanded] = useState(false)
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: task.id })

  const style = { transform: CSS.Transform.toString(transform), transition }
  const totalMinutes = logs.reduce((sum, l) => sum + (l.duration_minutes ?? 0), 0)
  const isOverdue = task.due_date && new Date(task.due_date) < new Date() && task.status !== 'done' && task.status !== 'cancelled'

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={cn(
        'bg-white rounded-lg border border-gray-100 shadow-sm p-3 space-y-2 group',
        isDragging && 'opacity-50 shadow-lg ring-2 ring-blue-300'
      )}
    >
      {/* Drag handle + title row */}
      <div className="flex items-start gap-2">
        <div
          {...attributes}
          {...listeners}
          className="mt-0.5 w-4 h-4 flex-shrink-0 cursor-grab text-gray-300 hover:text-gray-500 select-none text-xs"
        >
          ⣿
        </div>
        <div className="flex-1 min-w-0">
          <p className={cn('text-sm font-medium text-gray-900 truncate', task.status === 'done' && 'line-through text-gray-400')}>
            {task.title}
          </p>
          {task.description && (
            <p className="text-xs text-gray-400 truncate mt-0.5">{task.description}</p>
          )}
        </div>
        <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity flex-shrink-0">
          <button onClick={() => onEdit(task)} className="p-1 rounded hover:bg-gray-100 text-gray-400 hover:text-gray-700">
            <Edit2 size={12} />
          </button>
          <button onClick={() => onDelete(task.id)} className="p-1 rounded hover:bg-red-50 text-gray-400 hover:text-red-500">
            <Trash2 size={12} />
          </button>
        </div>
      </div>

      {/* Meta row */}
      <div className="flex items-center gap-2 flex-wrap">
        <PriorityBadge priority={task.priority} />
        {task.due_date && (
          <span className={cn('flex items-center gap-1 text-xs', isOverdue ? 'text-red-500' : 'text-gray-400')}>
            <Calendar size={10} />
            {new Date(task.due_date).toLocaleDateString()}
          </span>
        )}
        {task.estimated_minutes && (
          <span className="flex items-center gap-1 text-xs text-gray-400">
            <Clock size={10} /> {task.estimated_minutes}m
          </span>
        )}
      </div>

      {/* Expand toggle */}
      <button
        onClick={() => setExpanded(e => !e)}
        className="w-full flex items-center gap-1 text-xs text-gray-400 hover:text-gray-600"
      >
        {expanded ? <ChevronUp size={12} /> : <ChevronDown size={12} />}
        Time tracking
      </button>

      {expanded && (
        <div className="pt-1 border-t border-gray-50">
          <TimeTracker taskId={task.id} totalMinutes={totalMinutes} />
          {logs.length > 0 && (
            <div className="mt-2 space-y-1">
              {logs.slice(-3).map(l => (
                <div key={l.id} className="text-xs text-gray-400 flex justify-between">
                  <span>{new Date(l.start_time).toLocaleDateString()}</span>
                  <span>{l.duration_minutes != null ? `${l.duration_minutes}m` : 'active'}</span>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
