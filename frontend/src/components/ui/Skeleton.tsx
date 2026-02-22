import { cn } from '../../lib/utils'

export function Skeleton({ className }: { className?: string }) {
  return (
    <div className={cn('animate-pulse rounded-lg bg-gray-200', className)} />
  )
}

export function ProjectCardSkeleton() {
  return (
    <div className="bg-white rounded-xl border border-gray-100 p-4 shadow-sm">
      <div className="flex items-center gap-2 mb-3">
        <Skeleton className="w-3 h-3 rounded-full" />
        <Skeleton className="h-4 w-32" />
      </div>
      <Skeleton className="h-3 w-20" />
    </div>
  )
}

export function TaskCardSkeleton() {
  return (
    <div className="bg-white rounded-lg border border-gray-100 p-3 space-y-2">
      <Skeleton className="h-4 w-3/4" />
      <Skeleton className="h-3 w-1/2" />
      <div className="flex gap-2">
        <Skeleton className="h-5 w-14 rounded" />
        <Skeleton className="h-5 w-20 rounded" />
      </div>
    </div>
  )
}

export function KanbanSkeleton() {
  return (
    <div className="flex gap-3 p-4">
      {[1, 2, 3, 4].map(i => (
        <div key={i} className="min-w-[240px] w-[260px] bg-gray-50 rounded-xl border-t-4 border-t-gray-200 p-2 space-y-2">
          <div className="px-1 py-2">
            <Skeleton className="h-4 w-24" />
          </div>
          {[1, 2].map(j => <TaskCardSkeleton key={j} />)}
        </div>
      ))}
    </div>
  )
}
