import os

from fastapi import FastAPI, Query, HTTPException
from fastapi.responses import RedirectResponse
from dotenv import load_dotenv

import metrics
from schemas import AnalyticsOverviewResponse, ProductivityResponse

load_dotenv()

app = FastAPI(
    title="FocusBoard Analytics",
    description="Аналитический микросервис для FocusBoard",
    version="1.0.0",
)


@app.get("/", include_in_schema=False)
def root():
    return RedirectResponse(url="/docs")


@app.get("/health")
def health():
    return {"status": "ok"}


@app.get("/analytics/overview", response_model=AnalyticsOverviewResponse)
def get_overview(user_id: str = Query(..., description="UUID пользователя")):
    try:
        return metrics.get_overview(user_id)
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@app.get("/analytics/productivity", response_model=ProductivityResponse)
def get_productivity(user_id: str = Query(..., description="UUID пользователя")):
    try:
        return metrics.get_productivity(user_id)
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("ANALYTICS_PORT", "8001"))
    uvicorn.run("main:app", host="0.0.0.0", port=port, reload=False)
