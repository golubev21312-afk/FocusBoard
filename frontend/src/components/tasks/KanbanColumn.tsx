import { useDroppable } from '@dnd-kit/core'
import { SortableContext, verticalListSortingStrategy } from '@dnd-kit/sortable'
import { Plus } from 'lucide-react'
import { type Task, type TaskStatus } from '../../api/tasks'
import { type TimeLog } from '../../api/timeLogs'
import { TaskCard } from './TaskCard'
import { cn } from '../../lib/utils'

const columnColors: Record<TaskStatus, string> = {
  backlog: 'border-t-gray-400',
  todo: 'border-t-blue-400',
  in_progress: 'border-t-purple-400',
  done: 'border-t-green-400',
  cancelled: 'border-t-gray-300',
}

interface KanbanColumnProps {
  status: TaskStatus
  tasks: Task[]
  logsMap: Record<string, TimeLog[]>
  onAddTask: (status: TaskStatus) => void
  onEditTask: (task: Task) => void
  onDeleteTask: (id: string) => void
}

export function KanbanColumn({ status, tasks, logsMap, onAddTask, onEditTask, onDeleteTask }: KanbanColumnProps) {
  const { setNodeRef, isOver } = useDroppable({ id: status })
  const label = status.replace('_', ' ').replace(/\b\w/g, c => c.toUpperCase())

  return (
    <div className={cn('flex flex-col bg-gray-50 rounded-xl border-t-4 min-w-[240px] w-[260px] flex-shrink-0', columnColors[status])}>
      {/* Header */}
      <div className="flex items-center justify-between px-3 py-2.5">
        <div className="flex items-center gap-2">
          <span className="font-semibold text-sm text-gray-700">{label}</span>
          <span className="text-xs bg-gray-200 text-gray-500 rounded-full px-1.5 py-0.5">{tasks.length}</span>
        </div>
        <button
          onClick={() => onAddTask(status)}
          className="text-gray-400 hover:text-gray-700 hover:bg-white rounded p-1 transition-colors"
        >
          <Plus size={14} />
        </button>
      </div>

      {/* Cards */}
      <div
        ref={setNodeRef}
        className={cn(
          'flex-1 p-2 space-y-2 min-h-[100px] rounded-b-xl transition-colors',
          isOver && 'bg-blue-50'
        )}
      >
        <SortableContext items={tasks.map(t => t.id)} strategy={verticalListSortingStrategy}>
          {tasks.map(task => (
            <TaskCard
              key={task.id}
              task={task}
              logs={logsMap[task.id] ?? []}
              onEdit={onEditTask}
              onDelete={onDeleteTask}
            />
          ))}
        </SortableContext>
        {tasks.length === 0 && (
          <div className="text-center py-6 text-xs text-gray-300">Drop tasks here</div>
        )}
      </div>
    </div>
  )
}
