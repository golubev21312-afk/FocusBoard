import { useState, useEffect, useRef } from 'react'
import { Play, Square } from 'lucide-react'
import { timeLogsApi } from '../../api/timeLogs'
import { Button } from '../ui/Button'

interface TimeTrackerProps {
  taskId: string
  totalMinutes: number
}

function formatTime(seconds: number) {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  if (h > 0) return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

export function TimeTracker({ taskId, totalMinutes }: TimeTrackerProps) {
  const [running, setRunning] = useState(false)
  const [elapsed, setElapsed] = useState(0)
  const [loading, setLoading] = useState(false)
  const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null)

  useEffect(() => {
    return () => { if (intervalRef.current) clearInterval(intervalRef.current) }
  }, [])

  const startTimer = () => {
    intervalRef.current = setInterval(() => setElapsed(e => e + 1), 1000)
  }

  const stopTimer = () => {
    if (intervalRef.current) { clearInterval(intervalRef.current); intervalRef.current = null }
  }

  const handleStart = async () => {
    setLoading(true)
    try {
      await timeLogsApi.start(taskId)
      setRunning(true)
      setElapsed(0)
      startTimer()
    } catch { /* already tracking */ }
    finally { setLoading(false) }
  }

  const handleStop = async () => {
    setLoading(true)
    try {
      await timeLogsApi.stop(taskId)
      setRunning(false)
      stopTimer()
      setElapsed(0)
    } catch { /* no active tracking */ }
    finally { setLoading(false) }
  }

  return (
    <div className="flex items-center gap-3">
      <span className="text-xs text-gray-500 font-mono">
        Total: {Math.floor(totalMinutes / 60)}h {totalMinutes % 60}m
      </span>
      {running && (
        <span className="text-xs font-mono text-green-600 animate-pulse">{formatTime(elapsed)}</span>
      )}
      {running ? (
        <Button size="sm" variant="danger" onClick={handleStop} disabled={loading}>
          <Square size={12} /> Stop
        </Button>
      ) : (
        <Button size="sm" variant="secondary" onClick={handleStart} disabled={loading}>
          <Play size={12} /> Start
        </Button>
      )}
    </div>
  )
}
