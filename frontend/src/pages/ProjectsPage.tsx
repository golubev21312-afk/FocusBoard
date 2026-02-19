import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Plus, Archive, Trash2, Edit2, FolderOpen } from 'lucide-react'
import { projectsApi, type Project, type CreateProjectInput } from '../api/projects'
import { useToast } from '../contexts/ToastContext'
import { Button } from '../components/ui/Button'
import { Modal } from '../components/ui/Modal'
import { Input } from '../components/ui/Input'
import { ProjectCardSkeleton } from '../components/ui/Skeleton'

const COLORS = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#ec4899', '#06b6d4', '#84cc16']

function ProjectForm({
  initial,
  onSave,
  onCancel,
}: {
  initial?: { name: string; color: string }
  onSave: (data: CreateProjectInput) => Promise<void>
  onCancel: () => void
}) {
  const [name, setName] = useState(initial?.name ?? '')
  const [color, setColor] = useState(initial?.color ?? COLORS[0])
  const [loading, setLoading] = useState(false)
  const [nameError, setNameError] = useState('')

  const handleSubmit = async () => {
    if (!name.trim()) { setNameError('Name is required'); return }
    if (name.trim().length < 2) { setNameError('Name must be at least 2 characters'); return }
    setLoading(true)
    try {
      await onSave({ name: name.trim(), color })
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-4">
      <Input
        label="Project name"
        value={name}
        onChange={e => { setName(e.target.value); setNameError('') }}
        autoFocus
        error={nameError}
        placeholder="e.g. My Project"
      />
      <div>
        <p className="text-sm font-medium text-gray-700 mb-2">Color</p>
        <div className="flex gap-2 flex-wrap">
          {COLORS.map(c => (
            <button
              key={c}
              onClick={() => setColor(c)}
              className={`w-7 h-7 rounded-full border-2 transition-transform ${color === c ? 'border-gray-900 scale-110' : 'border-transparent'}`}
              style={{ backgroundColor: c }}
            />
          ))}
        </div>
      </div>
      <div className="flex gap-2 pt-2">
        <Button onClick={handleSubmit} disabled={loading} className="flex-1">
          {loading ? 'Saving…' : 'Save'}
        </Button>
        <Button variant="secondary" onClick={onCancel} className="flex-1">Cancel</Button>
      </div>
    </div>
  )
}

export function ProjectsPage() {
  const navigate = useNavigate()
  const toast = useToast()
  const [projects, setProjects] = useState<Project[]>([])
  const [loading, setLoading] = useState(true)
  const [showCreate, setShowCreate] = useState(false)
  const [editProject, setEditProject] = useState<Project | null>(null)

  const load = async () => {
    try {
      const { data } = await projectsApi.getAll()
      setProjects(data)
    } catch {
      toast.error('Failed to load projects')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { load() }, [])

  const handleCreate = async (data: CreateProjectInput) => {
    try {
      await projectsApi.create(data)
      toast.success('Project created')
      setShowCreate(false)
      await load()
    } catch (e: any) {
      toast.error(e.response?.data?.error ?? 'Failed to create project')
    }
  }

  const handleUpdate = async (data: CreateProjectInput) => {
    if (!editProject) return
    try {
      await projectsApi.update(editProject.id, data)
      toast.success('Project updated')
      setEditProject(null)
      await load()
    } catch (e: any) {
      toast.error(e.response?.data?.error ?? 'Failed to update project')
    }
  }

  const handleArchive = async (p: Project) => {
    try {
      await projectsApi.update(p.id, { is_archived: !p.is_archived })
      toast.info(p.is_archived ? 'Project unarchived' : 'Project archived')
      await load()
    } catch {
      toast.error('Failed to update project')
    }
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Delete this project and all its tasks?')) return
    try {
      await projectsApi.delete(id)
      toast.success('Project deleted')
      await load()
    } catch {
      toast.error('Failed to delete project')
    }
  }

  const active = projects.filter(p => !p.is_archived)
  const archived = projects.filter(p => p.is_archived)

  return (
    <div className="p-4 sm:p-6 max-w-4xl mx-auto">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-xl sm:text-2xl font-bold text-gray-900">Projects</h1>
        <Button onClick={() => setShowCreate(true)}>
          <Plus size={16} /> <span className="hidden sm:inline">New project</span>
        </Button>
      </div>

      {loading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {[1, 2, 3].map(i => <ProjectCardSkeleton key={i} />)}
        </div>
      ) : active.length === 0 && archived.length === 0 ? (
        <div className="text-center py-20">
          <FolderOpen size={52} className="mx-auto text-gray-200 mb-4" />
          <h2 className="text-gray-500 font-medium mb-1">No projects yet</h2>
          <p className="text-sm text-gray-400 mb-4">Create your first project to get started</p>
          <Button onClick={() => setShowCreate(true)}><Plus size={16} /> New project</Button>
        </div>
      ) : (
        <>
          {active.length > 0 && (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 mb-8">
              {active.map(p => (
                <div
                  key={p.id}
                  className="bg-white rounded-xl border border-gray-100 p-4 shadow-sm hover:shadow-md transition-shadow cursor-pointer group"
                  onClick={() => navigate(`/projects/${p.id}`)}
                >
                  <div className="flex items-start justify-between mb-3">
                    <div className="flex items-center gap-2 min-w-0">
                      <div className="w-3 h-3 rounded-full flex-shrink-0" style={{ backgroundColor: p.color }} />
                      <span className="font-semibold text-gray-900 truncate">{p.name}</span>
                    </div>
                    <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity flex-shrink-0 ml-2" onClick={e => e.stopPropagation()}>
                      <button onClick={() => setEditProject(p)} className="p-1.5 rounded hover:bg-gray-100 text-gray-400 hover:text-gray-700" title="Edit">
                        <Edit2 size={14} />
                      </button>
                      <button onClick={() => handleArchive(p)} className="p-1.5 rounded hover:bg-gray-100 text-gray-400 hover:text-gray-700" title="Archive">
                        <Archive size={14} />
                      </button>
                      <button onClick={() => handleDelete(p.id)} className="p-1.5 rounded hover:bg-red-50 text-gray-400 hover:text-red-500" title="Delete">
                        <Trash2 size={14} />
                      </button>
                    </div>
                  </div>
                  <p className="text-xs text-gray-400">Created {new Date(p.created_at).toLocaleDateString()}</p>
                </div>
              ))}
            </div>
          )}

          {archived.length > 0 && (
            <div>
              <h2 className="text-sm font-medium text-gray-400 uppercase tracking-wider mb-3">Archived ({archived.length})</h2>
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                {archived.map(p => (
                  <div key={p.id} className="bg-gray-50 rounded-xl border border-gray-100 p-4 opacity-60">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-2 min-w-0">
                        <div className="w-3 h-3 rounded-full flex-shrink-0" style={{ backgroundColor: p.color }} />
                        <span className="font-medium text-gray-600 truncate">{p.name}</span>
                      </div>
                      <div className="flex gap-1 flex-shrink-0">
                        <button onClick={() => handleArchive(p)} className="p-1.5 rounded hover:bg-gray-200 text-gray-400" title="Unarchive">
                          <Archive size={14} />
                        </button>
                        <button onClick={() => handleDelete(p.id)} className="p-1.5 rounded hover:bg-red-50 text-gray-400 hover:text-red-500" title="Delete">
                          <Trash2 size={14} />
                        </button>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </>
      )}

      <Modal open={showCreate} onClose={() => setShowCreate(false)} title="New project">
        <ProjectForm onSave={handleCreate} onCancel={() => setShowCreate(false)} />
      </Modal>

      <Modal open={!!editProject} onClose={() => setEditProject(null)} title="Edit project">
        {editProject && (
          <ProjectForm
            initial={{ name: editProject.name, color: editProject.color }}
            onSave={handleUpdate}
            onCancel={() => setEditProject(null)}
          />
        )}
      </Modal>
    </div>
  )
}
