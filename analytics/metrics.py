from typing import Optional
import pandas as pd

from database import query_one, query_all
from schemas import (
    AnalyticsOverviewResponse,
    ProductivityResponse,
    WeekdayProductivity,
    DailyWorkload,
)

DAY_NAMES = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]


# ── helpers ───────────────────────────────────────────────────────────────

def _avg_completion_time(user_id: str) -> Optional[float]:
    """Среднее время выполнения задач (часы) от created_at до completed_at."""
    row = query_one(
        """
        SELECT AVG(EXTRACT(EPOCH FROM (t.completed_at - t.created_at)) / 3600)
               AS avg_hours
        FROM tasks t
        JOIN projects p ON p.id = t.project_id
        WHERE p.user_id = %s
          AND t.status = 'done'
          AND t.completed_at IS NOT NULL
        """,
        (user_id,),
    )
    if row and row["avg_hours"] is not None:
        return round(float(row["avg_hours"]), 2)
    return None


def _overdue_ratio(user_id: str) -> float:
    """Доля просроченных задач (due_date < NOW(), статус не done/cancelled)."""
    row = query_one(
        """
        SELECT
            COUNT(*) FILTER (
                WHERE t.due_date < NOW()
                  AND t.status NOT IN ('done', 'cancelled')
            ) AS overdue,
            COUNT(*) FILTER (
                WHERE t.status NOT IN ('cancelled')
            ) AS total
        FROM tasks t
        JOIN projects p ON p.id = t.project_id
        WHERE p.user_id = %s
        """,
        (user_id,),
    )
    if not row or not row["total"]:
        return 0.0
    return round(row["overdue"] / row["total"], 4)


def _workload_coefficient(user_id: str) -> float:
    """
    Коэффициент перегрузки = (in_progress + todo) / max(1, выполнено за 7 дней).
    > 3 — перегруженность, < 1 — спокойная нагрузка.
    """
    active = query_one(
        """
        SELECT COUNT(*) AS cnt
        FROM tasks t
        JOIN projects p ON p.id = t.project_id
        WHERE p.user_id = %s AND t.status IN ('in_progress', 'todo')
        """,
        (user_id,),
    )
    done_7d = query_one(
        """
        SELECT COUNT(*) AS cnt
        FROM tasks t
        JOIN projects p ON p.id = t.project_id
        WHERE p.user_id = %s
          AND t.status = 'done'
          AND t.completed_at >= NOW() - INTERVAL '7 days'
        """,
        (user_id,),
    )
    active_cnt = int(active["cnt"]) if active else 0
    done_cnt = int(done_7d["cnt"]) if done_7d else 0
    return round(active_cnt / max(1, done_cnt), 2)


def _recommendations(
    avg_hours: Optional[float],
    overdue_ratio: float,
    workload_coeff: float,
) -> list[str]:
    tips = []
    if overdue_ratio > 0.3:
        tips.append(
            f"⚠️ {round(overdue_ratio * 100)}% of your tasks are overdue. "
            "Consider revising deadlines or reprioritising."
        )
    if workload_coeff > 3:
        tips.append(
            f"🔥 Workload coefficient is {workload_coeff:.1f} — you have significantly "
            "more active tasks than you complete per week. Try to close open tasks before starting new ones."
        )
    elif workload_coeff > 1.5:
        tips.append(
            "📈 Your workload is moderately high. "
            "Make sure to leave time for in-progress tasks."
        )
    if avg_hours is not None and avg_hours > 48:
        tips.append(
            f"⏱️ Tasks take {avg_hours:.1f} hours on average to complete. "
            "Consider breaking large tasks into smaller ones."
        )
    if not tips:
        tips.append("✅ Everything looks great! Keep up the good work.")
    return tips


# ── productivity metrics via Pandas ───────────────────────────────────────

def _productivity_by_weekday(user_id: str) -> list[WeekdayProductivity]:
    """Количество выполненных задач по дням недели (Pandas)."""
    rows = query_all(
        """
        SELECT t.completed_at
        FROM tasks t
        JOIN projects p ON p.id = t.project_id
        WHERE p.user_id = %s
          AND t.status = 'done'
          AND t.completed_at IS NOT NULL
        """,
        (user_id,),
    )
    if not rows:
        return [
            WeekdayProductivity(day=d, day_name=DAY_NAMES[d], completed_count=0)
            for d in range(7)
        ]

    df = pd.DataFrame(rows)
    df["completed_at"] = pd.to_datetime(df["completed_at"])
    df["weekday"] = df["completed_at"].dt.dayofweek   # 0=Monday, 6=Sunday

    counts = df.groupby("weekday").size().reindex(range(7), fill_value=0)
    return [
        WeekdayProductivity(day=d, day_name=DAY_NAMES[d], completed_count=int(counts[d]))
        for d in range(7)
    ]


def _daily_workload(user_id: str) -> list[DailyWorkload]:
    """Количество созданных задач по дням за последние 30 дней."""
    rows = query_all(
        """
        SELECT DATE(t.created_at) AS date, COUNT(*) AS task_count
        FROM tasks t
        JOIN projects p ON p.id = t.project_id
        WHERE p.user_id = %s
          AND t.created_at >= NOW() - INTERVAL '30 days'
        GROUP BY DATE(t.created_at)
        ORDER BY DATE(t.created_at)
        """,
        (user_id,),
    )
    return [
        DailyWorkload(date=str(r["date"]), task_count=int(r["task_count"]))
        for r in rows
    ]


# ── public API ────────────────────────────────────────────────────────────

def get_overview(user_id: str) -> AnalyticsOverviewResponse:
    avg = _avg_completion_time(user_id)
    overdue = _overdue_ratio(user_id)
    workload = _workload_coefficient(user_id)
    tips = _recommendations(avg, overdue, workload)
    return AnalyticsOverviewResponse(
        average_completion_time_hours=avg,
        overdue_ratio=overdue,
        workload_coefficient=workload,
        recommendations=tips,
    )


def get_productivity(user_id: str) -> ProductivityResponse:
    return ProductivityResponse(
        productivity_by_weekday=_productivity_by_weekday(user_id),
        daily_workload=_daily_workload(user_id),
    )
