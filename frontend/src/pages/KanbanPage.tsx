import { useEffect, useState, useCallback } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import {
  DndContext,
  type DragEndEvent,
  type DragOverEvent,
  PointerSensor,
  useSensor,
  useSensors,
  closestCorners,
} from '@dnd-kit/core'
import { ArrowLeft, Plus, Filter, ClipboardList } from 'lucide-react'
import { tasksApi, type Task, type TaskStatus, type TaskPriority } from '../api/tasks'
import { projectsApi, type Project } from '../api/projects'
import { timeLogsApi, type TimeLog } from '../api/timeLogs'
import { useToast } from '../contexts/ToastContext'
import { KanbanColumn } from '../components/tasks/KanbanColumn'
import { TaskForm } from '../components/tasks/TaskForm'
import { Modal } from '../components/ui/Modal'
import { Button } from '../components/ui/Button'
import { KanbanSkeleton } from '../components/ui/Skeleton'

const COLUMNS: TaskStatus[] = ['backlog', 'todo', 'in_progress', 'done', 'cancelled']
const PRIORITIES: TaskPriority[] = ['low', 'medium', 'high', 'critical']

export function KanbanPage() {
  const { id: projectId } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const toast = useToast()
  const [project, setProject] = useState<Project | null>(null)
  const [tasks, setTasks] = useState<Task[]>([])
  const [logsMap, setLogsMap] = useState<Record<string, TimeLog[]>>({})
  const [loading, setLoading] = useState(true)
  const [showCreate, setShowCreate] = useState(false)
  const [editTask, setEditTask] = useState<Task | null>(null)
  const [defaultStatus, setDefaultStatus] = useState<TaskStatus>('todo')
  const [priorityFilter, setPriorityFilter] = useState<TaskPriority | ''>('')

  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 5 } }))

  const loadTasks = useCallback(async () => {
    if (!projectId) return
    const params = { project_id: projectId, ...(priorityFilter && { priority: priorityFilter }), limit: 200 }
    const { data } = await tasksApi.getAll(params)
    setTasks(data)
    const entries = await Promise.all(
      data.map(async (t) => {
        try {
          const { data: logs } = await timeLogsApi.getLogs(t.id)
          return [t.id, logs] as [string, TimeLog[]]
        } catch {
          return [t.id, []] as [string, TimeLog[]]
        }
      })
    )
    setLogsMap(Object.fromEntries(entries))
  }, [projectId, priorityFilter])

  useEffect(() => {
    if (!projectId) return
    Promise.all([
      projectsApi.getAll().then(r => setProject(r.data.find(p => p.id === projectId) ?? null)),
      loadTasks(),
    ]).finally(() => setLoading(false))
  }, [projectId, loadTasks])

  const tasksByStatus = (status: TaskStatus) => tasks.filter(t => t.status === status)
  const totalTasks = tasks.length

  const handleDragOver = (event: DragOverEvent) => {
    const { active, over } = event
    if (!over) return
    const activeTask = tasks.find(t => t.id === active.id)
    if (!activeTask) return
    const overStatus = COLUMNS.find(s => s === over.id)
    if (overStatus && activeTask.status !== overStatus) {
      setTasks(prev => prev.map(t => t.id === activeTask.id ? { ...t, status: overStatus } : t))
    }
  }

  const handleDragEnd = async (event: DragEndEvent) => {
    const { active, over } = event
    if (!over) return
    const activeTask = tasks.find(t => t.id === active.id)
    if (!activeTask) return
    const overStatus = COLUMNS.find(s => s === over.id)
    const newStatus = overStatus ?? tasks.find(t => t.id === over.id)?.status ?? activeTask.status
    if (newStatus !== activeTask.status) {
      try {
        await tasksApi.update(activeTask.id, { status: newStatus })
      } catch {
        toast.error('Failed to move task')
        await loadTasks()
      }
    }
  }

  const handleCreate = async (data: any) => {
    try {
      await tasksApi.create(data)
      toast.success('Task created')
      setShowCreate(false)
      await loadTasks()
    } catch (e: any) {
      toast.error(e.response?.data?.error ?? 'Failed to create task')
    }
  }

  const handleUpdate = async (data: any) => {
    if (!editTask) return
    try {
      await tasksApi.update(editTask.id, data)
      toast.success('Task updated')
      setEditTask(null)
      await loadTasks()
    } catch (e: any) {
      toast.error(e.response?.data?.error ?? 'Failed to update task')
    }
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Delete this task?')) return
    try {
      await tasksApi.delete(id)
      toast.success('Task deleted')
      await loadTasks()
    } catch {
      toast.error('Failed to delete task')
    }
  }

  const handleAddTask = (status: TaskStatus) => {
    setDefaultStatus(status)
    setShowCreate(true)
  }

  return (
    <div className="flex flex-col h-full">
      {/* Top bar */}
      <div className="bg-white border-b border-gray-100 px-4 sm:px-6 py-3 flex items-center justify-between gap-4 flex-shrink-0">
        <div className="flex items-center gap-3 min-w-0">
          <button onClick={() => navigate('/projects')} className="text-gray-400 hover:text-gray-700 transition-colors flex-shrink-0">
            <ArrowLeft size={18} />
          </button>
          {project && (
            <div className="flex items-center gap-2 min-w-0">
              <div className="w-3 h-3 rounded-full flex-shrink-0" style={{ backgroundColor: project.color }} />
              <h1 className="font-semibold text-gray-900 truncate">{project.name}</h1>
              {!loading && (
                <span className="text-xs text-gray-400 flex-shrink-0 hidden sm:inline">
                  {totalTasks} task{totalTasks !== 1 ? 's' : ''}
                </span>
              )}
            </div>
          )}
        </div>
        <div className="flex items-center gap-2 flex-shrink-0">
          <div className="hidden sm:flex items-center gap-1.5">
            <Filter size={14} className="text-gray-400" />
            <select
              value={priorityFilter}
              onChange={e => setPriorityFilter(e.target.value as TaskPriority | '')}
              className="text-sm border border-gray-200 rounded-lg px-2 py-1 text-gray-600 focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">All priorities</option>
              {PRIORITIES.map(p => <option key={p} value={p}>{p}</option>)}
            </select>
          </div>
          <Button size="sm" onClick={() => { setDefaultStatus('todo'); setShowCreate(true) }}>
            <Plus size={14} /> <span className="hidden sm:inline">Add task</span>
          </Button>
        </div>
      </div>

      {/* Board */}
      {loading ? (
        <KanbanSkeleton />
      ) : totalTasks === 0 && !priorityFilter ? (
        <div className="flex-1 flex items-center justify-center">
          <div className="text-center py-16">
            <ClipboardList size={52} className="mx-auto text-gray-200 mb-4" />
            <h2 className="text-gray-500 font-medium mb-1">No tasks yet</h2>
            <p className="text-sm text-gray-400 mb-4">Add your first task to get started</p>
            <Button onClick={() => { setDefaultStatus('todo'); setShowCreate(true) }}>
              <Plus size={16} /> Add task
            </Button>
          </div>
        </div>
      ) : (
        <div className="flex-1 overflow-x-auto p-3 sm:p-4">
          <DndContext sensors={sensors} collisionDetection={closestCorners} onDragOver={handleDragOver} onDragEnd={handleDragEnd}>
            <div className="flex gap-3 h-full min-h-[400px]">
              {COLUMNS.map(status => (
                <KanbanColumn
                  key={status}
                  status={status}
                  tasks={tasksByStatus(status)}
                  logsMap={logsMap}
                  onAddTask={handleAddTask}
                  onEditTask={setEditTask}
                  onDeleteTask={handleDelete}
                />
              ))}
            </div>
          </DndContext>
        </div>
      )}

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title="New task" className="max-w-lg">
        {projectId && (
          <TaskForm projectId={projectId} defaultStatus={defaultStatus} onSave={handleCreate} onCancel={() => setShowCreate(false)} />
        )}
      </Modal>

      <Modal open={!!editTask} onClose={() => setEditTask(null)} title="Edit task" className="max-w-lg">
        {editTask && projectId && (
          <TaskForm projectId={projectId} initial={editTask} onSave={handleUpdate} onCancel={() => setEditTask(null)} />
        )}
      </Modal>
    </div>
  )
}
