import { useState } from 'react'
import { type Task, type TaskStatus, type TaskPriority, type CreateTaskInput, type UpdateTaskInput } from '../../api/tasks'
import { Button } from '../ui/Button'
import { Input } from '../ui/Input'

const STATUSES: TaskStatus[] = ['backlog', 'todo', 'in_progress', 'done', 'cancelled']
const PRIORITIES: TaskPriority[] = ['low', 'medium', 'high', 'critical']

interface TaskFormProps {
  projectId: string
  initial?: Task
  defaultStatus?: TaskStatus
  onSave: (data: CreateTaskInput | UpdateTaskInput) => Promise<void>
  onCancel: () => void
}

export function TaskForm({ projectId, initial, defaultStatus, onSave, onCancel }: TaskFormProps) {
  const [title, setTitle] = useState(initial?.title ?? '')
  const [description, setDescription] = useState(initial?.description ?? '')
  const [status, setStatus] = useState<TaskStatus>(initial?.status ?? defaultStatus ?? 'todo')
  const [priority, setPriority] = useState<TaskPriority>(initial?.priority ?? 'medium')
  const [dueDate, setDueDate] = useState(initial?.due_date ? initial.due_date.substring(0, 10) : '')
  const [estimated, setEstimated] = useState(initial?.estimated_minutes?.toString() ?? '')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async () => {
    if (!title.trim()) { setError('Title is required'); return }
    setLoading(true)
    try {
      const payload: CreateTaskInput = {
        project_id: projectId,
        title: title.trim(),
        description: description.trim(),
        status,
        priority,
        ...(dueDate && { due_date: new Date(dueDate).toISOString() }),
        ...(estimated && { estimated_minutes: parseInt(estimated) }),
      }
      await onSave(payload)
    } catch (e: any) {
      setError(e.response?.data?.error ?? 'Error saving task')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-3">
      <Input label="Title" value={title} onChange={e => setTitle(e.target.value)} autoFocus error={error} />
      <div>
        <label className="text-sm font-medium text-gray-700">Description</label>
        <textarea
          value={description}
          onChange={e => setDescription(e.target.value)}
          rows={2}
          className="w-full mt-1 px-3 py-2 rounded-lg border border-gray-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
        />
      </div>
      <div className="grid grid-cols-2 gap-3">
        <div>
          <label className="text-sm font-medium text-gray-700">Status</label>
          <select
            value={status}
            onChange={e => setStatus(e.target.value as TaskStatus)}
            className="w-full mt-1 px-3 py-2 rounded-lg border border-gray-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            {STATUSES.map(s => <option key={s} value={s}>{s.replace('_', ' ')}</option>)}
          </select>
        </div>
        <div>
          <label className="text-sm font-medium text-gray-700">Priority</label>
          <select
            value={priority}
            onChange={e => setPriority(e.target.value as TaskPriority)}
            className="w-full mt-1 px-3 py-2 rounded-lg border border-gray-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            {PRIORITIES.map(p => <option key={p} value={p}>{p}</option>)}
          </select>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-3">
        <Input label="Due date" type="date" value={dueDate} onChange={e => setDueDate(e.target.value)} />
        <Input label="Estimate (min)" type="number" min="1" value={estimated} onChange={e => setEstimated(e.target.value)} />
      </div>
      <div className="flex gap-2 pt-2">
        <Button onClick={handleSubmit} disabled={loading} className="flex-1">Save</Button>
        <Button variant="secondary" onClick={onCancel} className="flex-1">Cancel</Button>
      </div>
    </div>
  )
}
