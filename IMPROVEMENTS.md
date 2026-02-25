# FocusBoard — Предложения по улучшению

> Аудит проведён после завершения всех 8 этапов разработки.
> Находки ранжированы по приоритету: 🔴 Критично → 🟠 Высокий → 🟡 Средний → 🟢 Низкий

---

## 🔴 Критичные (исправить в первую очередь)

### 1. Пустой JWT_SECRET не блокирует запуск сервера
**Файл:** `config/config.go`
**Проблема:** `getEnv("JWT_SECRET", "")` возвращает пустую строку по умолчанию. Сервер запустится и будет подписывать токены пустым ключом — любой желающий сможет сфабриковать валидный токен.
**Решение:**
```go
// config/config.go
secret := os.Getenv("JWT_SECRET")
if secret == "" {
    log.Fatal("JWT_SECRET is required and must be at least 32 characters")
}
```

---

### 2. Нет валидации переменных окружения при старте
**Файл:** `cmd/server/main.go`
**Проблема:** Сервер стартует даже при отсутствии `DATABASE_URL` или `JWT_SECRET`, падая только при первом запросе к БД.
**Решение:** Добавить `config.Validate()` в `main()` перед инициализацией пула:
```go
func (c *Config) Validate() error {
    if c.DatabaseURL == "" { return errors.New("DATABASE_URL is required") }
    if c.JWTSecret == "" || len(c.JWTSecret) < 32 { return errors.New("JWT_SECRET must be at least 32 chars") }
    return nil
}
```

---

### 3. Access token не отзывается при logout
**Файл:** `internal/service/auth_service.go`
**Проблема:** Logout удаляет только refresh token из БД. Access token остаётся валидным ещё до 15 минут — украденный токен продолжает работать после выхода пользователя.
**Решение:** Добавить таблицу `token_blacklist` и проверять её в middleware:
```sql
-- migrations/0006_create_token_blacklist.up.sql
CREATE TABLE token_blacklist (
    jti       TEXT PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX idx_token_blacklist_expires ON token_blacklist(expires_at);
```
```go
// В AuthService.Logout() — добавить jti в blacklist
// В AuthMiddleware — проверять blacklist после валидации подписи
// Чистить устаревшие записи: DELETE FROM token_blacklist WHERE expires_at < NOW()
```

---

### 4. N+1 запросов на Kanban-доске
**Файл:** `frontend/src/pages/KanbanPage.tsx`, строка 46
**Проблема:** После загрузки N задач фронтенд делает ещё N запросов `GET /tasks/:id/logs` — по одному на каждую задачу. При 100 задачах — 101 HTTP-запрос.
**Решение A (быстрое):** Загружать логи лениво — только при раскрытии карточки, а не сразу для всех.
**Решение B (правильное):** Добавить в `GET /api/tasks` необязательный параметр `?include_logs=true`, который возвращает логи вместе с задачами через JOIN.

---

### 5. CORS захардкожен под localhost
**Файл:** `cmd/server/main.go`, строка 81
**Проблема:** `AllowOrigins: []string{"http://localhost:5173", "http://localhost:3000"}` — в продакшне фронтенд будет на другом домене, API станет недоступен.
**Решение:** Вынести в переменную окружения:
```go
allowedOrigins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
// .env: ALLOWED_ORIGINS=https://focusboard.app,http://localhost:5173
```

---

## 🟠 Высокий приоритет

### 6. Access token хранится в localStorage
**Файл:** `frontend/src/contexts/AuthContext.tsx`, `frontend/src/api/client.ts`
**Проблема:** localStorage доступен любому JS-коду на странице. XSS-уязвимость в любой зависимости позволяет украсть токены.
**Решение:** Хранить access token в памяти (`useRef`/closure), refresh token — в httpOnly cookie (недоступен JS). Требует поддержки `Set-Cookie` на бэкенде:
```go
// При логине: c.SetCookie("refresh_token", token, maxAge, "/", domain, secure, true)
// При refresh: читать из cookie, не из body
```

---

### 7. Нет ограничений на длину строк
**Файл:** handlers, frontend-формы
**Проблема:** Название проекта, заголовок задачи и описание не ограничены по длине. Строка в 10 МБ сломает UI и перегрузит БД.
**Решение:**

| Поле | Лимит |
|---|---|
| Название проекта | 100 символов |
| Заголовок задачи | 200 символов |
| Описание задачи | 2 000 символов |
| Email | 254 символа (RFC 5321) |

На бэкенде — через gin binding: `binding:"max=200"`. На фронтенде — `maxLength` на `<input>`.

---

### 8. Нет rate limiting на auth-эндпоинтах
**Файл:** `cmd/server/main.go`
**Проблема:** Можно делать неограниченное количество запросов к `/api/auth/login`, перебирая пароли.
**Решение:** Добавить middleware на auth-группу:
```go
import "github.com/ulule/limiter/v3/drivers/middleware/gin"
// 10 запросов в минуту на IP
auth.Use(limiter.NewMiddleware(store))
```

---

### 9. Python-сервис возвращает внутренние ошибки клиенту
**Файл:** `analytics/main.py`, строки 31–34
**Проблема:** `raise HTTPException(status_code=500, detail=str(e))` отдаёт трассировку стека клиенту — раскрывает структуру БД и пути файлов.
**Решение:**
```python
import logging
logger = logging.getLogger(__name__)

except Exception as e:
    logger.error("Analytics error: %s", e, exc_info=True)
    raise HTTPException(status_code=500, detail="Internal analytics error")
```

---

### 10. Нет React Error Boundary
**Файл:** `frontend/src/App.tsx`
**Проблема:** Если любой компонент бросит необработанное исключение, всё приложение «белый экран».
**Решение:** Обернуть роуты в Error Boundary:
```tsx
class ErrorBoundary extends React.Component {
    state = { hasError: false }
    static getDerivedStateFromError() { return { hasError: true } }
    render() {
        if (this.state.hasError) return <ErrorPage onRetry={() => location.reload()} />
        return this.props.children
    }
}
```

---

### 11. Нет loading state на деструктивных операциях
**Файлы:** `ProjectsPage.tsx`, `KanbanPage.tsx`
**Проблема:** Кнопки Delete/Archive не блокируются во время запроса — можно кликнуть несколько раз и отправить дублирующие запросы.
**Решение:** Добавить `const [deleting, setDeleting] = useState<string | null>(null)` и `disabled={deleting === item.id}` на кнопки.

---

### 12. Устаревшие refresh token накапливаются в БД
**Файл:** `internal/service/auth_service.go`
**Проблема:** Просроченные токены не удаляются, таблица `refresh_tokens` растёт бесконечно.
**Решение:** Периодическая очистка при старте и по расписанию:
```go
// В main.go после подключения к БД:
go func() {
    ticker := time.NewTicker(24 * time.Hour)
    for range ticker.C {
        pool.Exec(ctx, "DELETE FROM refresh_tokens WHERE expires_at < NOW()")
    }
}()
```

---

### 13. Нет индексов на внешних ключах
**Файл:** `migrations/`
**Проблема:** PostgreSQL автоматически создаёт индекс только на `PRIMARY KEY`. Запросы `WHERE project_id = ?` и `WHERE task_id = ?` работают через seq scan.
**Решение:** Добавить миграцию:
```sql
-- 0006_add_indexes.up.sql
CREATE INDEX idx_tasks_project_id   ON tasks(project_id);
CREATE INDEX idx_tasks_status       ON tasks(status);
CREATE INDEX idx_time_logs_task_id  ON time_logs(task_id);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_tasks_due_date     ON tasks(due_date) WHERE due_date IS NOT NULL;
```

---

## 🟡 Средний приоритет

### 14. Смена пароля и управление аккаунтом
**Проблема:** Нет эндпоинтов для смены пароля, просмотра профиля и удаления аккаунта.
**Нужно добавить:**
```http
GET    /api/auth/profile
PUT    /api/auth/change-password  { "old_password", "new_password" }
DELETE /api/auth/account
```

---

### 15. Timestamps без временной зоны
**Файлы:** `migrations/*.sql`
**Проблема:** Все поля `TIMESTAMP` хранят время без зоны. Если часовой пояс сервера изменится, исторические данные будут интерпретированы неверно.
**Решение:** Использовать `TIMESTAMPTZ` (с временной зоной, UTC):
```sql
-- В новых миграциях добавлять WITH TIME ZONE:
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
```

---

### 16. Нет пагинации в ProjectsPage
**Файл:** `frontend/src/pages/ProjectsPage.tsx`, строка 81
**Проблема:** `getAll()` вызывается без параметров, бэкенд отдаёт первые 20 проектов — остальные скрыты без предупреждения.
**Решение:** Добавить кнопку «Загрузить ещё» или бесконечную прокрутку с `offset`.

---

### 17. Skeleton для страницы аналитики
**Файл:** `frontend/src/pages/AnalyticsPage.tsx`, строка 34
**Проблема:** Показывается текст `Loading analytics…` вместо placeholder-скелета.
**Решение:** Добавить `AnalyticsSkeleton` компонент аналогично `KanbanSkeleton`.

---

### 18. Нет API-версионирования
**Файл:** `cmd/server/main.go`
**Проблема:** Все роуты под `/api/` без версии. При изменении контракта ломаются все старые клиенты.
**Решение:** Сразу ввести `/api/v1/`:
```go
v1 := api.Group("/v1")
// и перенести все роуты под v1
```

---

### 19. Дублирующиеся mock-репозитории в тестах
**Файлы:** `*_handler_test.go`, `*_service_test.go`
**Проблема:** Одни и те же mock-структуры определены в разных тестовых файлах.
**Решение:** Вынести в `internal/testutil/mocks.go` и использовать из всех тестов.

---

### 20. Кэш для аналитических запросов
**Файл:** `analytics/metrics.py`
**Проблема:** Каждый запрос к `/analytics/overview` пересчитывает все метрики заново. При частых обновлениях страницы — лишняя нагрузка на БД.
**Решение:** Кэшировать результат на 5 минут в памяти:
```python
from functools import lru_cache
from datetime import datetime, timedelta

_cache: dict = {}

def get_cached(key: str, ttl_seconds: int, fn):
    if key in _cache and _cache[key]["expires"] > datetime.utcnow():
        return _cache[key]["data"]
    result = fn()
    _cache[key] = {"data": result, "expires": datetime.utcnow() + timedelta(seconds=ttl_seconds)}
    return result
```

---

### 21. Оптимистичный rollback при drag-and-drop
**Файл:** `frontend/src/pages/KanbanPage.tsx`, строки 70–96
**Проблема:** При ошибке API после drag-and-drop UI перезагружает все задачи из-за `loadTasks()`, что вызывает мерцание.
**Решение:** Сохранять предыдущее состояние задач и восстанавливать его при ошибке без перезагрузки:
```ts
const prevTasks = tasks
setTasks(optimisticUpdate)
try {
    await api.update(...)
} catch {
    setTasks(prevTasks) // точный rollback без лишнего запроса
    toast.error(...)
}
```

---

### 22. Отрицательная длительность в тайм-трекинге
**Файл:** `internal/service/time_tracking_service.go`
**Проблема:** Если `end_time < start_time` (из-за drift системных часов или ручного сброса), `duration_minutes` окажется отрицательным. При конвертации в `int` результат неопределён.
**Решение:**
```go
duration := endTime.Sub(log.StartTime).Minutes()
if duration < 0 {
    return nil, errors.New("clock skew detected: end time is before start time")
}
```

---

## 🟢 Низкий приоритет / улучшения UX

### 23. Accessibility (доступность)
**Файлы:** компоненты кнопок и иконок
- Добавить `aria-label` на кнопки без текста (Archive, Delete, Edit)
- Добавить `role="status"` на toast-уведомления
- Добавить `aria-live="polite"` на области с динамическим контентом

---

### 24. Нет подтверждения на удаление задачи при активном таймере
**Проблема:** Можно удалить задачу пока работает таймер — лог «зависает» незакрытым.
**Решение:** При удалении задачи с активным `time_log`:
- Автоматически остановить таймер (stop) перед удалением
- Или вернуть ошибку 409 с сообщением «Остановите таймер перед удалением»

---

### 25. Мягкое удаление (soft delete)
**Файлы:** репозитории, миграции
**Проблема:** Каскадное `DELETE` уничтожает всю вложенность без возможности восстановления. Пользователь удалил проект со 100 задачами — данные потеряны.
**Решение:** Добавить `deleted_at TIMESTAMPTZ NULL` и фильтровать `WHERE deleted_at IS NULL`. Даёт возможность «корзины» в будущем.

---

### 26. Changelog для API
**Проблема:** Нет документа, отслеживающего изменения контракта API.
**Решение:** Завести `CHANGELOG.md` с форматом:
```markdown
## [1.1.0] - 2026-03-01
### Added
- POST /api/auth/change-password
- DELETE /api/auth/account
### Fixed
- Token blacklist on logout
```

---

### 27. Неполные Swagger-аннотации
**Файлы:** `internal/handler/*.go`
**Проблема:** Часть эндпоинтов не имеет `@Success`/`@Failure` примеров с телом ответа, только статус-коды.
**Решение:** Добавить `@Success 200 {object} models.Project` и `@Failure 422 {object} handler.ErrorResponse` к каждому хендлеру.

---

### 28. Сортировка проектов и задач
**Проблема:** Нет возможности явно задать порядок проектов на доске.
**Решение:** Добавить поле `sort_order INTEGER DEFAULT 0` и `GET /api/projects?sort=name|created_at|sort_order`.

---

## Сводная таблица

| # | Улучшение | Приоритет | Трудоёмкость |
|---|---|---|---|
| 1 | Валидация JWT_SECRET при старте | 🔴 Критично | 30 мин |
| 2 | Валидация env при старте | 🔴 Критично | 1 час |
| 3 | Отзыв access token (blacklist) | 🔴 Критично | 3 часа |
| 4 | Исправить N+1 (lazy load logs) | 🔴 Критично | 2 часа |
| 5 | CORS из env переменной | 🔴 Критично | 30 мин |
| 6 | Токены в httpOnly cookie | 🟠 Высокий | 4 часа |
| 7 | Ограничения длины строк | 🟠 Высокий | 2 часа |
| 8 | Rate limiting на auth | 🟠 Высокий | 1 час |
| 9 | Скрыть ошибки Python от клиента | 🟠 Высокий | 30 мин |
| 10 | React Error Boundary | 🟠 Высокий | 1 час |
| 11 | Loading state на кнопках delete | 🟠 Высокий | 1 час |
| 12 | Очистка устаревших refresh token | 🟠 Высокий | 1 час |
| 13 | Индексы на foreign keys | 🟠 Высокий | 30 мин |
| 14 | Смена пароля / профиль | 🟡 Средний | 3 часа |
| 15 | TIMESTAMPTZ в миграциях | 🟡 Средний | 1 час |
| 16 | Пагинация на ProjectsPage | 🟡 Средний | 2 часа |
| 17 | Skeleton для Analytics | 🟡 Средний | 1 час |
| 18 | API versioning (/v1/) | 🟡 Средний | 1 час |
| 19 | Общие тестовые моки | 🟡 Средний | 2 часа |
| 20 | Кэш аналитики (5 мин) | 🟡 Средний | 1 час |
| 21 | Точный rollback при DnD | 🟡 Средний | 1 час |
| 22 | Защита от отрицат. длительности | 🟡 Средний | 30 мин |
| 23 | Accessibility (aria) | 🟢 Низкий | 3 часа |
| 24 | Стоп таймера перед удалением | 🟢 Низкий | 1 час |
| 25 | Soft delete | 🟢 Низкий | 4 часа |
| 26 | CHANGELOG | 🟢 Низкий | 30 мин |
| 27 | Полные Swagger-аннотации | 🟢 Низкий | 2 часа |
| 28 | Сортировка проектов | 🟢 Низкий | 2 часа |

---

## Что внедрить первым (минимальный необходимый набор)

Если нужно выбрать 5 улучшений с наибольшим impact/effort:

1. **#1 + #2** — валидация конфига при старте (1.5 часа, закрывает критические дыры безопасности)
2. **#13** — индексы (30 минут, моментальный прирост производительности под нагрузкой)
3. **#4** — ленивая загрузка logs (2 часа, убирает O(n) запросов)
4. **#9** — скрыть Python ошибки (30 минут, минимальная безопасность аналитики)
5. **#22** — защита от отрицательной длительности (30 минут, потенциальный баг с данными)
