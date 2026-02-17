from typing import List, Optional
from pydantic import BaseModel


class WeekdayProductivity(BaseModel):
    day: int        # 0=Monday … 6=Sunday (pandas convention)
    day_name: str
    completed_count: int


class DailyWorkload(BaseModel):
    date: str       # ISO date string YYYY-MM-DD
    task_count: int


class AnalyticsOverviewResponse(BaseModel):
    average_completion_time_hours: Optional[float]
    overdue_ratio: float
    workload_coefficient: float
    recommendations: List[str]


class ProductivityResponse(BaseModel):
    productivity_by_weekday: List[WeekdayProductivity]
    daily_workload: List[DailyWorkload]
