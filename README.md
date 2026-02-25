# FocusBoard

> **[English](#english) | [Русский](#русский)**

---

<a name="english"></a>
# 🇬🇧 English

**FocusBoard** is a full-stack task management application with a Kanban board, built-in time tracker, and productivity analytics dashboard.

## 🎯 Demo Account

A pre-loaded demo account is available with 3 projects and 23 tasks across all statuses, time logs and analytics data:

| Field | Value |
|---|---|
| **URL** | http://localhost:5173 |
| **Email** | `demo_1772199125@focusboard.app` |
| **Password** | `demo1234` |

**What's pre-loaded:**

| Project | Color | Tasks | Details |
|---|---|---|---|
| 🚀 Mobile App | Blue | 9 | Auth, offline mode, push notifications, App Store |
| 🌐 Website Redesign | Green | 7 | Wireframes done, hero animation in progress, cancelled task |
| 🔧 Backend API | Amber | 7 | Rate limiting done, Redis in progress, overdue load test |

**Analytics snapshot:**
- `avg completion time` — **2.03 hours**
- `overdue ratio` — **9%** (2 tasks past due date)
- `workload coefficient` — **1.57** (moderately high)
- `productivity` — **7 tasks** completed on Friday
- `daily workload` — **23 tasks** created today

---

## ✨ Features

| Feature | Description |
|---|---|
| **Kanban board** | 5 columns: Backlog → Todo → In Progress → Done → Cancelled |
| **Drag & Drop** | Move tasks between columns with mouse |
| **Time tracking** | Start/stop timer per task, auto-saves duration |
| **Analytics** | Overdue ratio, workload coefficient, productivity by weekday, recommendations |
| **Auth** | JWT access token (15 min) + refresh token rotation (30 days) |
| **Projects** | Multiple projects, color-coded, archiving support |
| **Filters** | Filter tasks by status, priority, project |
| **API explorer** | Interactive API page at `localhost:8080` |
| **Swagger UI** | Full docs at `localhost:8080/swagger/index.html` |

## 🛠 Tech Stack

| Layer | Technologies |
|---|---|
| **Backend API** | Go 1.22, Gin, pgx/v5, golang-jwt |
| **Auth** | JWT HS256 + Refresh tokens (stored in DB) |
| **Database** | PostgreSQL 14+, golang-migrate |
| **Analytics** | Python 3, FastAPI, Pandas, psycopg2 |
| **Frontend** | React 18, TypeScript, Vite, Tailwind CSS v3 |
| **Drag & Drop** | @dnd-kit/core + @dnd-kit/sortable |
| **Charts** | Recharts (BarChart + AreaChart) |
| **API Docs** | Swagger (swaggo) + FastAPI auto-docs |

## 🏗 How It Works

### Architecture Overview

FocusBoard is three independent services communicating over HTTP:

```
┌──────────────────────────────────────────────────────────────┐
│                      User's Browser                          │
│                 React SPA  (port 5173)                       │
└────────────────────────┬─────────────────────────────────────┘
                         │  REST/JSON  ·  Bearer token
                         ▼
┌──────────────────────────────────────────────────────────────┐
│              Go API Server  (port 8080)                      │
│        Gin router  ·  JWT middleware  ·  Repository layer    │
└──────────┬───────────────────────────────┬───────────────────┘
           │  pgx/v5 connection pool        │  HTTP proxy
           │                               │  user_id from JWT
           ▼                               ▼
┌──────────────────────┐     ┌─────────────────────────────────┐
│  PostgreSQL Database │     │  Python Analytics  (port 8001)  │
│  5 tables, ACID,     │◄────│  FastAPI · Pandas · psycopg2    │
│  indexed queries     │     │  reads DB directly              │
└──────────────────────┘     └─────────────────────────────────┘
```

### Authentication Flow

1. `POST /api/auth/login` → Go validates credentials, compares bcrypt hash
2. Issues **JWT access token** (15 min, HS256) + **refresh token** (UUID, stored in DB)
3. Frontend saves both to `localStorage`; every request sends `Authorization: Bearer <access_token>`
4. When the access token expires (401 response), Axios interceptor automatically calls `POST /api/auth/refresh`
5. Old refresh token is **deleted from DB** (rotation), a new token pair is issued
6. Token rotation detects theft: if an attacker reuses a stolen refresh token after the legitimate user already rotated it, the server detects reuse and can revoke the session

### Protected Request Flow

1. `AuthMiddleware` extracts the token from the header, verifies HS256 signature and expiry
2. Parses `user_id` from JWT claims, stores it in `gin.Context`
3. Every handler reads `user_id` from context — all DB queries are automatically scoped to the current user

### Analytics Proxy Flow

1. Frontend calls `GET /api/analytics/overview` (Go API)
2. Go `AnalyticsHandler` extracts `user_id` from the JWT context
3. Forwards the request to `http://localhost:8001/analytics/overview?user_id=<id>`
4. Python queries PostgreSQL directly with that `user_id`, Pandas aggregates the data
5. The JSON response is streamed back to the frontend unchanged

### Repository Pattern & Tests

Each entity (`User`, `Project`, `Task`, `TimeLog`) has an **interface** defining the contract and a **concrete pgx implementation**. Services depend only on the interfaces, so unit tests inject in-memory mocks — no real database required. All 86 Go tests use this approach.

### Migrations

On every Go startup, `golang-migrate` compares the current DB schema version against numbered SQL files in `/migrations/` and applies only what is missing. Rolling back is possible with the corresponding `*.down.sql` files.

### Time Tracking

`POST /tasks/:id/start` creates a `TimeLog` row with `start_time = NOW()` and `end_time = NULL`. The service first checks for an existing active log and returns 409 if one is found. `POST /tasks/:id/stop` finds the active log, sets `end_time = NOW()`, and computes `duration_minutes = ceil((end − start) / 60)` with a floor of 1 minute.

### Status Transitions

When a task is updated to `status: "done"`, `TaskService` compares the old and new status values and automatically writes `completed_at = NOW()`. This field drives the `avg_completion_time` metric in the analytics service.

---

## 💡 Technology Choices

### Go + Gin — API server

**Go** was chosen for the main API because it compiles to a single binary with no runtime dependency, handles high concurrency natively through goroutines, and performs well for I/O-bound workloads. **Gin** is the most popular Go HTTP framework — it provides fast routing (radix-tree), middleware chaining, and request binding while staying close to the standard `net/http` interface, which keeps the codebase readable and easy to test.

### pgx/v5 — no ORM

Raw SQL via the native PostgreSQL driver was preferred over ORM solutions (GORM, sqlx) for several reasons:
- SQL is explicit — no hidden N+1 queries or ORM-generated JOINs
- `pgx` supports connection pooling, prepared statements, and PostgreSQL-specific types natively
- Analytics-grade queries (aggregations, window functions, date truncation) are cleaner in SQL than in ORM query builders

### JWT + Refresh Token Rotation

Short-lived **access tokens** (15 min) limit the damage if a token is intercepted. **Refresh tokens** are stored in the database, enabling server-side revocation on logout. Rotation on every refresh means a stolen token becomes invalid the moment the legitimate user refreshes — the server detects duplicate use and can invalidate the entire session.

### Python + FastAPI — analytics microservice

Analytics was extracted into a separate Python service because:
- **Pandas** provides concise time-series aggregation (`groupby`, `resample`, rolling windows) that would require verbose SQL CTEs or custom Go code
- Python is the standard tool for data analysis — the logic stays readable and easy to extend with new metrics
- **FastAPI** auto-generates interactive OpenAPI docs, supports async I/O natively, and Pydantic enforces response schema correctness at the boundary
- The service can be developed, scaled, and deployed independently of the main API

### PostgreSQL

PostgreSQL provides ACID transactions, row-level locking (prevents double-start of the time tracker), rich indexing, and complex analytical queries in one system. Sharing the same database between Go (writes) and Python (reads) keeps the architecture simple — no message queue, no data replication, no eventual consistency to reason about.

### React + TypeScript + Vite

TypeScript catches API contract mismatches at compile time rather than runtime — when the Go API response shape changes, the frontend shows a type error immediately. **Vite** provides near-instant hot module replacement during development and optimised production bundles via Rollup.

### Tailwind CSS

Utility-first CSS means styles live co-located with markup — no context switching between component files and separate `.css` files. Tailwind's purge step ensures the production bundle includes only the classes actually used in the code.

### @dnd-kit — Drag & Drop

dnd-kit was chosen over react-beautiful-dnd (officially deprecated) and the native HTML5 drag API (no touch support, limited styling control) because it is accessibility-first, headless (no forced styles), and reliable on both desktop and touch devices.

### Recharts — Charts

Recharts is built on SVG and React, making it naturally composable with existing components. It covers the `BarChart` (weekday productivity) and `AreaChart` (daily workload) types needed for the analytics dashboard without adding a heavy charting library.

---

## 📁 Project Structure

```
focusboard/
├── cmd/server/main.go          # Go entry point — wires all dependencies
├── config/config.go            # Env-based configuration
├── internal/
│   ├── handler/                # HTTP handlers (Gin) + Swagger annotations
│   ├── middleware/             # JWT auth middleware
│   ├── models/                 # Domain structs (User, Task, Project, TimeLog...)
│   ├── repository/             # DB layer — pgx implementations + interfaces
│   └── service/                # Business logic (auth, tasks, time tracking)
├── migrations/                 # SQL up/down migration files
├── pkg/
│   ├── migrate/                # Migration runner (golang-migrate)
│   └── postgres/               # PG connection pool
├── docs/                       # Auto-generated Swagger JSON/YAML
├── analytics/                  # Python FastAPI microservice
│   ├── main.py                 # FastAPI app + endpoints
│   ├── metrics.py              # SQL queries + Pandas analytics
│   ├── schemas.py              # Pydantic response models
│   ├── database.py             # psycopg2 connection helpers
│   └── requirements.txt
└── frontend/                   # React + TypeScript SPA
    └── src/
        ├── api/                # Axios clients (auth, projects, tasks, analytics)
        ├── components/         # Reusable UI (Button, Input, Modal, Skeleton...)
        │   ├── auth/           # ProtectedRoute
        │   ├── tasks/          # TaskCard, TaskForm, KanbanColumn, TimeTracker
        │   └── ui/             # Layout, Badge, Toast, Skeleton
        ├── contexts/           # AuthContext, ToastContext
        └── pages/              # LoginPage, RegisterPage, ProjectsPage, KanbanPage, AnalyticsPage
```

## ⚙️ Prerequisites

- **Go** 1.22+
- **Python** 3.10+
- **Node.js** 18+
- **PostgreSQL** 14+

## 🚀 Setup & Running

### Step 1 — Database

```sql
-- Connect to PostgreSQL and create the database
CREATE DATABASE focusboard;
```

### Step 2 — Go API

```bash
# Copy and edit config
cp .env.example .env
# Open .env and set DATABASE_URL and JWT_SECRET

# Download dependencies
go mod download

# Run server (migrations apply automatically on startup)
go run ./cmd/server/
```

Server starts at **http://localhost:8080**

### Step 3 — Analytics (Python)

```bash
cd analytics

# Copy and edit config
cp .env.example .env
# Open .env and set DATABASE_URL (same PostgreSQL DB)

# Install dependencies
pip install -r requirements.txt

# Start the microservice
python main.py
```

Analytics service starts at **http://localhost:8001**

### Step 4 — Frontend

```bash
cd frontend

npm install
npm run dev
```

Frontend starts at **http://localhost:5173**

## 🌐 Service URLs

| Service | URL | What you'll see |
|---|---|---|
| **Frontend app** | http://localhost:5173 | React application |
| **API explorer** | http://localhost:8080 | Interactive endpoint tester |
| **Swagger UI** | http://localhost:8080/swagger/index.html | Full Swagger documentation |
| **Analytics docs** | http://localhost:8001/docs | FastAPI auto-generated docs |
| **Health checks** | http://localhost:8080/health / http://localhost:8001/health | `{"status":"ok"}` |

## 📖 How to Use

### 1. Register / Login

Open http://localhost:5173 → click **Register** → enter email and password (min 6 chars).
After registration you are redirected to the projects list automatically.

### 2. Create a Project

Click **New project** → enter a name → pick a color → **Save**.
Click on a project card to open its Kanban board.

### 3. Manage Tasks on the Kanban Board

- Click **+ Add task** or the **+** button on any column header to create a task
- Fill in: title, description (optional), status, priority, due date, estimated time
- **Drag cards** between columns to change status
- Use the **priority filter** (top-right) to show only certain priorities
- Hover a card to see **edit** and **delete** buttons

**Task statuses:**
```
backlog → todo → in_progress → done → cancelled
```
Moving a task to **done** automatically records `completed_at`.

**Task priorities:** `low` | `medium` | `high` | `critical`

### 4. Time Tracking

On any task card, click the arrow to expand → click **Start** to begin tracking time.
Click **Stop** to save the session. Minimum recorded duration is 1 minute.
The card shows total logged time and the last 3 sessions.

### 5. Analytics Dashboard

Navigate to **Analytics** in the sidebar.

| Metric | Description |
|---|---|
| **Avg completion time** | Average hours from task creation to completion |
| **Overdue ratio** | % of non-cancelled tasks past their due date |
| **Workload coefficient** | Active tasks ÷ tasks completed in last 7 days. >3 = overloaded |
| **Recommendations** | Auto-generated tips based on your metrics |
| **Productivity chart** | Completed tasks grouped by day of week |
| **Daily workload** | Tasks created per day over the last 30 days |

### 6. Project Archiving

On the projects page, hover a card → click the **archive icon** to archive.
Archived projects appear in a separate section. Click the icon again to restore.

## 🔌 API Reference

All protected endpoints require the header:
```
Authorization: Bearer <access_token>
```

### Auth (public)
```http
POST /api/auth/register   Body: { "email": "...", "password": "..." }
POST /api/auth/login      Body: { "email": "...", "password": "..." }
POST /api/auth/refresh    Body: { "refresh_token": "..." }
POST /api/auth/logout     Body: { "refresh_token": "..." }
```

### Projects 🔒
```http
GET    /api/projects              Query: ?limit=20&offset=0
POST   /api/projects              Body: { "name": "...", "color": "#3b82f6" }
PUT    /api/projects/:id          Body: { "name"?, "color"?, "is_archived"? }
DELETE /api/projects/:id
```

### Tasks 🔒
```http
GET    /api/tasks                 Query: ?project_id=&status=&priority=&limit=&offset=
POST   /api/tasks                 Body: { "project_id", "title", "status"?, "priority"?, "due_date"?, "estimated_minutes"? }
PUT    /api/tasks/:id             Body: { "title"?, "status"?, "priority"?, "due_date"?, "estimated_minutes"? }
DELETE /api/tasks/:id
```

### Time Tracking 🔒
```http
POST /api/tasks/:id/start         Start timer (409 if already running)
POST /api/tasks/:id/stop          Stop timer → saves duration_minutes (min 1)
GET  /api/tasks/:id/logs          Returns all time log entries for the task
```

### Analytics 🔒
```http
GET /api/analytics/overview       Returns: avg_completion_time, overdue_ratio, workload_coefficient, recommendations[]
GET /api/analytics/productivity   Returns: productivity_by_weekday[], daily_workload[]
```

> Analytics requests are proxied from Go → Python with `user_id` injected from JWT context.

## 🧪 Tests

```bash
# Run all Go unit + integration tests (86 tests)
go test ./internal/... -v

# Run with short output
go test ./internal/... -count=1

# Check frontend compiles without errors
cd frontend && npm run build
```

## 🔧 Environment Variables

### Go (`.env` in project root)

| Variable | Default | Required | Description |
|---|---|---|---|
| `DATABASE_URL` | — | ✅ | `postgresql://user:pass@host:5432/dbname` |
| `JWT_SECRET` | — | ✅ | Secret key, min 32 chars |
| `JWT_ACCESS_TTL_MINUTES` | `15` | | Access token lifetime in minutes |
| `JWT_REFRESH_TTL_DAYS` | `30` | | Refresh token lifetime in days |
| `SERVER_PORT` | `8080` | | HTTP port |
| `ANALYTICS_SERVICE_URL` | `http://localhost:8001` | | Python service base URL |

### Python (`analytics/.env`)

| Variable | Default | Required | Description |
|---|---|---|---|
| `DATABASE_URL` | — | ✅ | Same PostgreSQL DB as Go service |
| `ANALYTICS_PORT` | `8001` | | FastAPI port |

---
---

<a name="русский"></a>
# 🇷🇺 Русский

**FocusBoard** — полноценное приложение для управления задачами с Kanban-доской, встроенным тайм-трекером и дашбордом аналитики продуктивности.

## 🎯 Демо-аккаунт

Готовый аккаунт с 3 проектами, 23 задачами во всех статусах, временны́ми логами и данными аналитики:

| Поле | Значение |
|---|---|
| **URL** | http://localhost:5173 |
| **Email** | `demo_1772199125@focusboard.app` |
| **Пароль** | `demo1234` |

**Что уже загружено:**

| Проект | Цвет | Задач | Содержание |
|---|---|---|---|
| 🚀 Mobile App | Синий | 9 | Авторизация, офлайн-режим, пуш-уведомления, App Store |
| 🌐 Website Redesign | Зелёный | 7 | Вайрфреймы готовы, анимация в работе, отменённая задача |
| 🔧 Backend API | Жёлтый | 7 | Rate limiting готов, Redis в работе, просроченный нагрузочный тест |

**Снимок аналитики:**
- `среднее время выполнения` — **2.03 часа**
- `доля просроченных` — **9%** (2 задачи с истёкшим дедлайном)
- `коэффициент нагрузки` — **1.57** (умеренно высокий)
- `продуктивность` — **7 задач** выполнено в пятницу
- `дневная нагрузка` — **23 задачи** создано сегодня

---

## ✨ Возможности

| Функция | Описание |
|---|---|
| **Kanban-доска** | 5 колонок: Backlog → Todo → In Progress → Done → Cancelled |
| **Drag & Drop** | Перетаскивание задач между колонками мышью |
| **Тайм-трекинг** | Старт/стоп таймера по каждой задаче, авто-сохранение времени |
| **Аналитика** | Доля просроченных, коэффициент нагрузки, продуктивность по дням, рекомендации |
| **Авторизация** | JWT access token (15 мин) + ротация refresh token (30 дней) |
| **Проекты** | Несколько проектов, цветовая маркировка, архивация |
| **Фильтры** | Фильтрация задач по статусу, приоритету, проекту |
| **API explorer** | Интерактивный тестер на `localhost:8080` |
| **Swagger UI** | Полная документация на `localhost:8080/swagger/index.html` |

## 🛠 Стек технологий

| Слой | Технологии |
|---|---|
| **Backend API** | Go 1.22, Gin, pgx/v5, golang-jwt |
| **Авторизация** | JWT HS256 + Refresh tokens (хранятся в БД) |
| **База данных** | PostgreSQL 14+, golang-migrate |
| **Аналитика** | Python 3, FastAPI, Pandas, psycopg2 |
| **Frontend** | React 18, TypeScript, Vite, Tailwind CSS v3 |
| **Drag & Drop** | @dnd-kit/core + @dnd-kit/sortable |
| **Графики** | Recharts (BarChart + AreaChart) |
| **Документация API** | Swagger (swaggo) + FastAPI auto-docs |

## 🏗 Как устроено приложение

### Общая архитектура

FocusBoard — три независимых сервиса, взаимодействующих по HTTP:

```
┌──────────────────────────────────────────────────────────────┐
│                      Браузер пользователя                    │
│                 React SPA  (порт 5173)                       │
└────────────────────────┬─────────────────────────────────────┘
                         │  REST/JSON  ·  Bearer token
                         ▼
┌──────────────────────────────────────────────────────────────┐
│              Go API Server  (порт 8080)                      │
│        Gin router  ·  JWT middleware  ·  Repository layer    │
└──────────┬───────────────────────────────┬───────────────────┘
           │  пул соединений pgx/v5         │  HTTP прокси
           │                               │  user_id из JWT
           ▼                               ▼
┌──────────────────────┐     ┌─────────────────────────────────┐
│  PostgreSQL Database │     │  Python Analytics  (порт 8001)  │
│  5 таблиц, ACID,     │◄────│  FastAPI · Pandas · psycopg2    │
│  индексированные     │     │  читает БД напрямую             │
└──────────────────────┘     └─────────────────────────────────┘
```

### Поток авторизации

1. `POST /api/auth/login` → Go проверяет credentials, сравнивает bcrypt-хеш
2. Выдаёт **JWT access token** (15 мин, HS256) + **refresh token** (UUID, хранится в БД)
3. Frontend сохраняет оба токена в `localStorage`; каждый запрос отправляет `Authorization: Bearer <access_token>`
4. При истечении access token (ответ 401) Axios interceptor автоматически вызывает `POST /api/auth/refresh`
5. Старый refresh token **удаляется из БД** (ротация), выдаётся новая пара токенов
6. Ротация обнаруживает кражу: если атакующий использует украденный refresh token после того как легитимный пользователь уже его ротировал — сервер детектирует повторное использование и может отозвать всю сессию

### Поток защищённого запроса

1. `AuthMiddleware` извлекает токен из заголовка, проверяет подпись HS256 и срок действия
2. Парсит `user_id` из claims JWT, сохраняет в `gin.Context`
3. Каждый обработчик читает `user_id` из контекста — все запросы к БД автоматически отфильтрованы по текущему пользователю

### Поток запроса аналитики

1. Frontend вызывает `GET /api/analytics/overview` (Go API)
2. Go `AnalyticsHandler` извлекает `user_id` из JWT-контекста
3. Проксирует запрос на `http://localhost:8001/analytics/overview?user_id=<id>`
4. Python запрашивает PostgreSQL напрямую с этим `user_id`, Pandas агрегирует данные
5. JSON-ответ возвращается фронтенду без изменений

### Repository pattern и тесты

Каждая сущность (`User`, `Project`, `Task`, `TimeLog`) имеет **интерфейс**, определяющий контракт, и **конкретную реализацию на pgx**. Сервисы зависят только от интерфейсов, поэтому unit-тесты подставляют in-memory моки — реальная БД не нужна. Все 86 Go-тестов построены на этом подходе.

### Миграции

При каждом запуске Go, `golang-migrate` сравнивает текущую версию схемы БД с пронумерованными SQL-файлами в `/migrations/` и применяет только недостающие. Откат возможен через соответствующие `*.down.sql` файлы.

### Тайм-трекинг

`POST /tasks/:id/start` создаёт запись `TimeLog` с `start_time = NOW()` и `end_time = NULL`. Сервис сначала проверяет наличие активного лога и возвращает 409 если он найден. `POST /tasks/:id/stop` находит активный лог, устанавливает `end_time = NOW()` и вычисляет `duration_minutes = ceil((end − start) / 60)` с минимумом 1 минута.

### Переходы статусов

При обновлении задачи в `status: "done"` `TaskService` сравнивает старый и новый статус и автоматически записывает `completed_at = NOW()`. Это поле используется для расчёта метрики `avg_completion_time` в аналитическом сервисе.

---

## 💡 Почему именно этот стек

### Go + Gin — API сервер

**Go** выбран для основного API потому что компилируется в единственный бинарник без runtime-зависимостей, нативно обрабатывает высокую конкурентность через горутины и хорошо работает на I/O-bound нагрузках. **Gin** — самый популярный HTTP-фреймворк для Go: быстрый роутинг (radix-tree), цепочки middleware, биндинг запросов, при этом не скрывает стандартный `net/http` — код остаётся прозрачным и легко тестируемым.

### pgx/v5 — без ORM

Чистый SQL через нативный PostgreSQL-драйвер предпочтён ORM-решениям (GORM, sqlx) по нескольким причинам:
- SQL явный — нет скрытых N+1 запросов и «магии» ORM
- `pgx` поддерживает пул соединений, prepared statements и PostgreSQL-специфичные типы нативно
- Аналитические запросы (агрегации, оконные функции, усечение дат) чище выражаются на SQL, чем в query builder'ах

### JWT + ротация refresh token

Короткоживущие **access токены** (15 мин) ограничивают ущерб при перехвате. **Refresh токены** хранятся в БД, что позволяет серверу отзывать их при logout. Ротация при каждом refresh означает: украденный токен становится недействительным в момент, когда легитимный пользователь сделает следующий refresh — сервер обнаруживает повторное использование и может обнулить сессию полностью.

### Python + FastAPI — микросервис аналитики

Аналитику вынесли в отдельный Python-сервис по нескольким причинам:
- **Pandas** предоставляет лаконичную агрегацию временных рядов (`groupby`, `resample`, скользящие окна) — то, что на SQL или Go потребовало бы громоздких CTE или кастомного кода
- Python — стандартный инструмент для анализа данных, логика остаётся читаемой и легко расширяется новыми метриками
- **FastAPI** автогенерирует интерактивную OpenAPI-документацию, поддерживает async нативно, Pydantic контролирует корректность схемы ответа на границе сервиса
- Сервис можно разрабатывать, масштабировать и деплоить независимо от основного API

### PostgreSQL

PostgreSQL обеспечивает ACID-транзакции, блокировки на уровне строк (исключает двойной старт таймера), богатое индексирование и сложные аналитические запросы в одной системе. Разделяемая БД между Go (запись) и Python (чтение) делает архитектуру простой — без брокера сообщений, репликации данных и eventual consistency.

### React + TypeScript + Vite

TypeScript ловит несоответствия API-контракта на этапе компиляции, а не в runtime — если форма ответа Go API меняется, фронтенд сразу показывает ошибку типа. **Vite** обеспечивает мгновенную горячую замену модулей при разработке и оптимизированные production-бандлы через Rollup.

### Tailwind CSS

Utility-first CSS — стили живут рядом с разметкой, нет переключения между файлами компонентов и отдельными `.css` файлами. Purge-шаг Tailwind гарантирует, что production-бандл содержит только классы, реально используемые в коде.

### @dnd-kit — Drag & Drop

dnd-kit выбран вместо react-beautiful-dnd (официально устарел) и нативного HTML5 drag API (нет поддержки touch, ограниченный контроль стилей) потому что он accessibility-first, headless (никаких принудительных стилей) и надёжно работает как на desktop, так и на touch-устройствах.

### Recharts — Графики

Recharts построен на SVG и React, что делает его естественно компонуемым с существующими компонентами. Он покрывает нужные типы — `BarChart` (продуктивность по дням недели) и `AreaChart` (дневная нагрузка) — без добавления тяжёлой библиотеки чартов.

---

## ⚙️ Требования

- **Go** 1.22+
- **Python** 3.10+
- **Node.js** 18+
- **PostgreSQL** 14+

## 🚀 Установка и запуск

### Шаг 1 — База данных

```sql
-- Подключитесь к PostgreSQL и создайте БД
CREATE DATABASE focusboard;
```

### Шаг 2 — Go API

```bash
# Скопируйте и заполните конфиг
cp .env.example .env
# Откройте .env и укажите DATABASE_URL и JWT_SECRET

# Загрузите зависимости
go mod download

# Запустите сервер (миграции применяются автоматически при старте)
go run ./cmd/server/
```

Сервер запустится на **http://localhost:8080**

### Шаг 3 — Аналитика (Python)

```bash
cd analytics

# Скопируйте и заполните конфиг
cp .env.example .env
# Укажите DATABASE_URL (та же база PostgreSQL)

# Установите зависимости
pip install -r requirements.txt

# Запустите микросервис
python main.py
```

Сервис аналитики запустится на **http://localhost:8001**

### Шаг 4 — Frontend

```bash
cd frontend

npm install
npm run dev
```

Frontend запустится на **http://localhost:5173**

## 🌐 Адреса сервисов

| Сервис | URL | Что открывается |
|---|---|---|
| **Приложение** | http://localhost:5173 | React приложение |
| **API explorer** | http://localhost:8080 | Интерактивный тестер эндпоинтов |
| **Swagger UI** | http://localhost:8080/swagger/index.html | Полная Swagger-документация |
| **Docs аналитики** | http://localhost:8001/docs | Авто-документация FastAPI |
| **Health check** | http://localhost:8080/health / http://localhost:8001/health | `{"status":"ok"}` |

## 📖 Как пользоваться

### 1. Регистрация и вход

Откройте http://localhost:5173 → нажмите **Register** → введите email и пароль (минимум 6 символов).
После регистрации вы автоматически попадёте на список проектов.

### 2. Создание проекта

Нажмите **New project** → введите название → выберите цвет → **Save**.
Нажмите на карточку проекта чтобы открыть его Kanban-доску.

### 3. Работа с задачами на Kanban-доске

- Нажмите **+ Add task** или **+** на заголовке любой колонки чтобы создать задачу
- Заполните: название, описание (опционально), статус, приоритет, дедлайн, оценку времени
- **Перетаскивайте карточки** между колонками для смены статуса
- Используйте **фильтр по приоритету** (верхний правый угол) для фокусировки
- Наведите на карточку чтобы увидеть кнопки **редактирования** и **удаления**

**Статусы задач:**
```
backlog → todo → in_progress → done → cancelled
```
При переводе задачи в **done** автоматически фиксируется `completed_at`.

**Приоритеты:** `low` | `medium` | `high` | `critical`

### 4. Тайм-трекинг

На карточке задачи нажмите стрелку вниз чтобы раскрыть панель → нажмите **Start** для начала отсчёта.
Нажмите **Stop** чтобы сохранить сессию. Минимальная фиксируемая длительность — 1 минута.
На карточке отображается суммарное залогированное время и последние 3 сессии.

### 5. Дашборд аналитики

Перейдите в раздел **Analytics** в боковом меню.

| Метрика | Описание |
|---|---|
| **Среднее время выполнения** | Среднее кол-во часов от создания до завершения задачи |
| **Доля просроченных** | % не отменённых задач с истёкшим дедлайном |
| **Коэффициент нагрузки** | Активные задачи ÷ завершённые за последние 7 дней. >3 = перегрузка |
| **Рекомендации** | Автоматические советы на основе ваших метрик |
| **График продуктивности** | Выполненные задачи по дням недели |
| **Ежедневная нагрузка** | Созданные задачи по дням за последние 30 дней |

### 6. Архивация проектов

На странице проектов наведите на карточку → нажмите иконку **архива**.
Архивированные проекты отображаются в отдельном разделе. Нажмите иконку повторно чтобы восстановить.

## 🔌 API

Все защищённые эндпоинты требуют заголовок:
```
Authorization: Bearer <access_token>
```

### Авторизация (публичные)
```http
POST /api/auth/register   Body: { "email": "...", "password": "..." }
POST /api/auth/login      Body: { "email": "...", "password": "..." }
POST /api/auth/refresh    Body: { "refresh_token": "..." }
POST /api/auth/logout     Body: { "refresh_token": "..." }
```

### Проекты 🔒
```http
GET    /api/projects              Query: ?limit=20&offset=0
POST   /api/projects              Body: { "name": "...", "color": "#3b82f6" }
PUT    /api/projects/:id          Body: { "name"?, "color"?, "is_archived"? }
DELETE /api/projects/:id
```

### Задачи 🔒
```http
GET    /api/tasks                 Query: ?project_id=&status=&priority=&limit=&offset=
POST   /api/tasks                 Body: { "project_id", "title", "status"?, "priority"?, "due_date"?, "estimated_minutes"? }
PUT    /api/tasks/:id             Body: { "title"?, "status"?, "priority"?, "due_date"?, "estimated_minutes"? }
DELETE /api/tasks/:id
```

### Тайм-трекинг 🔒
```http
POST /api/tasks/:id/start         Старт таймера (409 если уже запущен)
POST /api/tasks/:id/stop          Стоп таймера → сохраняет duration_minutes (мин. 1)
GET  /api/tasks/:id/logs          История всех временны́х записей задачи
```

### Аналитика 🔒
```http
GET /api/analytics/overview       avg_completion_time, overdue_ratio, workload_coefficient, recommendations[]
GET /api/analytics/productivity   productivity_by_weekday[], daily_workload[]
```

> Запросы аналитики проксируются Go → Python с автоматической подстановкой `user_id` из JWT.

## 🧪 Тесты

```bash
# Все Go unit + integration тесты (86 тестов)
go test ./internal/... -v

# Краткий вывод
go test ./internal/... -count=1

# Проверка сборки фронтенда
cd frontend && npm run build
```

## 🔧 Переменные окружения

### Go (`.env` в корне проекта)

| Переменная | Значение по умолч. | Обязательна | Описание |
|---|---|---|---|
| `DATABASE_URL` | — | ✅ | `postgresql://user:pass@host:5432/dbname` |
| `JWT_SECRET` | — | ✅ | Секретный ключ, минимум 32 символа |
| `JWT_ACCESS_TTL_MINUTES` | `15` | | Время жизни access token в минутах |
| `JWT_REFRESH_TTL_DAYS` | `30` | | Время жизни refresh token в днях |
| `SERVER_PORT` | `8080` | | HTTP порт сервера |
| `ANALYTICS_SERVICE_URL` | `http://localhost:8001` | | Базовый URL Python сервиса |

### Python (`analytics/.env`)

| Переменная | Значение по умолч. | Обязательна | Описание |
|---|---|---|---|
| `DATABASE_URL` | — | ✅ | Та же БД PostgreSQL что и у Go сервиса |
| `ANALYTICS_PORT` | `8001` | | Порт FastAPI сервиса |
