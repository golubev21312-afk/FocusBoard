import { useEffect, useState } from 'react'
import {
  BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer,
  AreaChart, Area, CartesianGrid,
} from 'recharts'
import { analyticsApi, type AnalyticsOverview, type ProductivityData } from '../api/analytics'
import { Clock, AlertTriangle, Zap, TrendingUp } from 'lucide-react'

function MetricCard({ icon: Icon, label, value, color }: { icon: any; label: string; value: string; color: string }) {
  return (
    <div className="bg-white rounded-xl border border-gray-100 p-4 shadow-sm">
      <div className={`inline-flex p-2 rounded-lg mb-3 ${color}`}>
        <Icon size={18} />
      </div>
      <p className="text-2xl font-bold text-gray-900">{value}</p>
      <p className="text-sm text-gray-400 mt-0.5">{label}</p>
    </div>
  )
}

export function AnalyticsPage() {
  const [overview, setOverview] = useState<AnalyticsOverview | null>(null)
  const [productivity, setProductivity] = useState<ProductivityData | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    Promise.all([analyticsApi.overview(), analyticsApi.productivity()])
      .then(([o, p]) => { setOverview(o.data); setProductivity(p.data) })
      .catch(() => setError('Analytics service unavailable'))
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <div className="p-8 text-gray-400">Loading analytics…</div>
  if (error) return (
    <div className="p-8 text-center">
      <AlertTriangle size={40} className="mx-auto text-yellow-400 mb-3" />
      <p className="text-gray-500">{error}</p>
    </div>
  )
  if (!overview || !productivity) return null

  return (
    <div className="p-6 max-w-5xl mx-auto space-y-6">
      <h1 className="text-2xl font-bold text-gray-900">Analytics</h1>

      {/* Metrics */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <MetricCard
          icon={Clock}
          label="Avg completion time"
          value={overview.average_completion_time_hours != null
            ? `${overview.average_completion_time_hours.toFixed(1)}h`
            : '—'}
          color="bg-blue-50 text-blue-600"
        />
        <MetricCard
          icon={AlertTriangle}
          label="Overdue ratio"
          value={`${(overview.overdue_ratio * 100).toFixed(0)}%`}
          color="bg-red-50 text-red-500"
        />
        <MetricCard
          icon={Zap}
          label="Workload coefficient"
          value={overview.workload_coefficient.toFixed(1)}
          color="bg-purple-50 text-purple-600"
        />
        <MetricCard
          icon={TrendingUp}
          label="Recommendations"
          value={`${overview.recommendations.length}`}
          color="bg-green-50 text-green-600"
        />
      </div>

      {/* Recommendations */}
      {overview.recommendations.length > 0 && (
        <div className="bg-white rounded-xl border border-gray-100 p-5 shadow-sm">
          <h2 className="font-semibold text-gray-900 mb-3">Recommendations</h2>
          <ul className="space-y-2">
            {overview.recommendations.map((tip, i) => (
              <li key={i} className="text-sm text-gray-600 flex gap-2">
                <span className="flex-shrink-0">{tip.startsWith('✅') || tip.startsWith('⚠️') || tip.startsWith('🔥') || tip.startsWith('📈') || tip.startsWith('⏱️') ? '' : '•'}</span>
                <span>{tip}</span>
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* Productivity by weekday */}
      <div className="bg-white rounded-xl border border-gray-100 p-5 shadow-sm">
        <h2 className="font-semibold text-gray-900 mb-4">Productivity by weekday</h2>
        <ResponsiveContainer width="100%" height={200}>
          <BarChart data={productivity.productivity_by_weekday} margin={{ top: 0, right: 0, left: -20, bottom: 0 }}>
            <XAxis dataKey="day_name" tick={{ fontSize: 12 }} tickFormatter={d => d.slice(0, 3)} />
            <YAxis tick={{ fontSize: 12 }} allowDecimals={false} />
            <Tooltip formatter={(v) => [v, 'Tasks completed']} />
            <Bar dataKey="completed_count" fill="#3b82f6" radius={[4, 4, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>

      {/* Daily workload */}
      <div className="bg-white rounded-xl border border-gray-100 p-5 shadow-sm">
        <h2 className="font-semibold text-gray-900 mb-4">Daily workload (last 30 days)</h2>
        {productivity.daily_workload.length === 0 ? (
          <p className="text-sm text-gray-400 text-center py-8">No tasks created in the last 30 days</p>
        ) : (
          <ResponsiveContainer width="100%" height={200}>
            <AreaChart data={productivity.daily_workload} margin={{ top: 0, right: 0, left: -20, bottom: 0 }}>
              <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
              <XAxis dataKey="date" tick={{ fontSize: 11 }} tickFormatter={d => d.slice(5)} />
              <YAxis tick={{ fontSize: 12 }} allowDecimals={false} />
              <Tooltip formatter={(v) => [v, 'Tasks created']} />
              <Area type="monotone" dataKey="task_count" stroke="#8b5cf6" fill="#ede9fe" strokeWidth={2} />
            </AreaChart>
          </ResponsiveContainer>
        )}
      </div>
    </div>
  )
}
