package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>FocusBoard API</title>
<style>
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:system-ui,sans-serif;background:#f8fafc;color:#1e293b;min-height:100vh}
header{background:#2563eb;color:#fff;padding:20px 32px;display:flex;align-items:center;gap:12px}
header h1{font-size:1.4rem;font-weight:700}
header span{font-size:.8rem;background:rgba(255,255,255,.2);padding:2px 8px;border-radius:20px}
.container{max-width:860px;margin:0 auto;padding:24px 16px}
.status-bar{display:flex;gap:12px;margin-bottom:24px;flex-wrap:wrap}
.status-card{background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px 18px;display:flex;align-items:center;gap:10px;font-size:.9rem}
.dot{width:10px;height:10px;border-radius:50%;background:#d1d5db}
.dot.green{background:#22c55e}
.dot.red{background:#ef4444}
.section{background:#fff;border:1px solid #e2e8f0;border-radius:12px;margin-bottom:16px;overflow:hidden}
.section-header{padding:12px 18px;background:#f1f5f9;border-bottom:1px solid #e2e8f0;font-weight:600;font-size:.85rem;color:#475569;text-transform:uppercase;letter-spacing:.05em}
.endpoint{border-bottom:1px solid #f1f5f9;padding:12px 18px;cursor:pointer;transition:background .15s}
.endpoint:last-child{border-bottom:none}
.endpoint:hover{background:#f8fafc}
.ep-row{display:flex;align-items:center;gap:10px}
.method{font-size:.75rem;font-weight:700;padding:2px 8px;border-radius:4px;min-width:52px;text-align:center}
.GET{background:#dbeafe;color:#1d4ed8}
.POST{background:#dcfce7;color:#15803d}
.PUT{background:#fef9c3;color:#a16207}
.DELETE{background:#fee2e2;color:#b91c1c}
.path{font-family:monospace;font-size:.9rem;color:#1e293b}
.ep-desc{font-size:.8rem;color:#94a3b8;margin-left:62px;margin-top:2px}
.auth-badge{font-size:.7rem;background:#ede9fe;color:#7c3aed;padding:1px 6px;border-radius:4px;margin-left:auto;flex-shrink:0}
.tester{display:none;padding:14px 18px;background:#f8fafc;border-top:1px solid #e2e8f0}
.tester.open{display:block}
.tester label{font-size:.8rem;font-weight:500;color:#475569;display:block;margin-bottom:4px;margin-top:10px}
.tester label:first-child{margin-top:0}
.tester input,.tester textarea,.tester select{width:100%;padding:7px 10px;border:1px solid #cbd5e1;border-radius:6px;font-size:.85rem;font-family:monospace;background:#fff;outline:none}
.tester input:focus,.tester textarea:focus{border-color:#3b82f6}
.tester textarea{min-height:80px;resize:vertical}
.send-btn{margin-top:10px;padding:7px 18px;background:#2563eb;color:#fff;border:none;border-radius:7px;cursor:pointer;font-size:.85rem;font-weight:600}
.send-btn:hover{background:#1d4ed8}
.response{margin-top:10px;background:#0f172a;color:#e2e8f0;border-radius:8px;padding:12px;font-size:.82rem;font-family:monospace;white-space:pre-wrap;max-height:300px;overflow-y:auto;display:none}
.response.show{display:block}
.res-status{font-size:.78rem;margin-bottom:6px;font-weight:600}
.res-status.ok{color:#4ade80}
.res-status.err{color:#f87171}
</style>
</head>
<body>
<header>
  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/></svg>
  <h1>FocusBoard API</h1>
  <span>v1.0</span>
</header>

<div class="container">
  <div class="status-bar">
    <div class="status-card"><div class="dot" id="dot-go"></div><span id="label-go">Go API :8080</span></div>
    <div class="status-card"><div class="dot" id="dot-py"></div><span id="label-py">Analytics :8001</span></div>
    <div class="status-card" style="margin-left:auto;font-size:.8rem;color:#64748b">
      🔑 Token: <input id="global-token" placeholder="Paste access_token here" style="border:none;background:transparent;outline:none;width:280px;font-family:monospace;font-size:.78rem;color:#1e293b">
    </div>
  </div>

  <!-- AUTH -->
  <div class="section">
    <div class="section-header">Auth (public)</div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/auth/register</span></div>
      <div class="ep-desc">Register a new account</div>
      <div class="tester" data-method="POST" data-path="/api/auth/register">
        <label>Body (JSON)</label>
        <textarea data-body>{"email":"user@example.com","password":"secret123"}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/auth/login</span></div>
      <div class="ep-desc">Login and get tokens</div>
      <div class="tester" data-method="POST" data-path="/api/auth/login">
        <label>Body (JSON)</label>
        <textarea data-body>{"email":"user@example.com","password":"secret123"}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send → auto-fill token</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/auth/refresh</span></div>
      <div class="ep-desc">Refresh access token</div>
      <div class="tester" data-method="POST" data-path="/api/auth/refresh">
        <label>Body (JSON)</label>
        <textarea data-body>{"refresh_token":"<paste refresh token>"}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/auth/logout</span></div>
      <div class="ep-desc">Revoke refresh token</div>
      <div class="tester" data-method="POST" data-path="/api/auth/logout">
        <label>Body (JSON)</label>
        <textarea data-body>{"refresh_token":"<paste refresh token>"}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
  </div>

  <!-- PROJECTS -->
  <div class="section">
    <div class="section-header">Projects 🔒</div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method GET">GET</span><span class="path">/api/projects</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">List all projects (limit, offset)</div>
      <div class="tester" data-method="GET" data-path="/api/projects">
        <label>Query params</label>
        <input data-query placeholder="limit=20&offset=0">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/projects</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Create a project</div>
      <div class="tester" data-method="POST" data-path="/api/projects">
        <label>Body (JSON)</label>
        <textarea data-body>{"name":"My Project","color":"#3b82f6"}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method PUT">PUT</span><span class="path">/api/projects/:id</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Update or archive a project</div>
      <div class="tester" data-method="PUT" data-path="/api/projects/{id}">
        <label>Project ID</label>
        <input data-param="id" placeholder="uuid">
        <label>Body (JSON)</label>
        <textarea data-body>{"name":"Renamed","is_archived":false}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method DELETE">DELETE</span><span class="path">/api/projects/:id</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Delete a project</div>
      <div class="tester" data-method="DELETE" data-path="/api/projects/{id}">
        <label>Project ID</label>
        <input data-param="id" placeholder="uuid">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
  </div>

  <!-- TASKS -->
  <div class="section">
    <div class="section-header">Tasks 🔒</div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method GET">GET</span><span class="path">/api/tasks</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">List tasks with filters (project_id, status, priority, limit, offset)</div>
      <div class="tester" data-method="GET" data-path="/api/tasks">
        <label>Query params</label>
        <input data-query placeholder="project_id=&status=todo&priority=high&limit=50">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/tasks</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Create a task (status: backlog/todo/in_progress/done/cancelled; priority: low/medium/high/critical)</div>
      <div class="tester" data-method="POST" data-path="/api/tasks">
        <label>Body (JSON)</label>
        <textarea data-body>{"project_id":"<uuid>","title":"New task","status":"todo","priority":"medium"}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method PUT">PUT</span><span class="path">/api/tasks/:id</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Update task (moving to done sets completed_at automatically)</div>
      <div class="tester" data-method="PUT" data-path="/api/tasks/{id}">
        <label>Task ID</label>
        <input data-param="id" placeholder="uuid">
        <label>Body (JSON)</label>
        <textarea data-body>{"status":"done"}</textarea>
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method DELETE">DELETE</span><span class="path">/api/tasks/:id</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Delete a task</div>
      <div class="tester" data-method="DELETE" data-path="/api/tasks/{id}">
        <label>Task ID</label>
        <input data-param="id" placeholder="uuid">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
  </div>

  <!-- TIME TRACKING -->
  <div class="section">
    <div class="section-header">Time Tracking 🔒</div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/tasks/:id/start</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Start timer for a task (409 if already running)</div>
      <div class="tester" data-method="POST" data-path="/api/tasks/{id}/start">
        <label>Task ID</label>
        <input data-param="id" placeholder="uuid">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method POST">POST</span><span class="path">/api/tasks/:id/stop</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Stop timer — saves duration_minutes (min 1)</div>
      <div class="tester" data-method="POST" data-path="/api/tasks/{id}/stop">
        <label>Task ID</label>
        <input data-param="id" placeholder="uuid">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method GET">GET</span><span class="path">/api/tasks/:id/logs</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Get all time logs for a task</div>
      <div class="tester" data-method="GET" data-path="/api/tasks/{id}/logs">
        <label>Task ID</label>
        <input data-param="id" placeholder="uuid">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
  </div>

  <!-- ANALYTICS -->
  <div class="section">
    <div class="section-header">Analytics 🔒 → proxy to :8001</div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method GET">GET</span><span class="path">/api/analytics/overview</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Avg completion time, overdue ratio, workload coefficient, recommendations</div>
      <div class="tester" data-method="GET" data-path="/api/analytics/overview">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
    <div class="endpoint" onclick="toggle(this)">
      <div class="ep-row"><span class="method GET">GET</span><span class="path">/api/analytics/productivity</span><span class="auth-badge">auth</span></div>
      <div class="ep-desc">Tasks by weekday (Pandas) + daily workload for last 30 days</div>
      <div class="tester" data-method="GET" data-path="/api/analytics/productivity">
        <button class="send-btn" onclick="send(this,event)">Send</button>
        <div class="res-status"></div><pre class="response"></pre>
      </div>
    </div>
  </div>

  <p style="text-align:center;font-size:.78rem;color:#94a3b8;margin-top:16px">
    FocusBoard API · Frontend: <a href="http://localhost:5173" style="color:#3b82f6">localhost:5173</a> · Analytics Swagger: <a href="http://localhost:8001/docs" style="color:#3b82f6">localhost:8001/docs</a>
  </p>
</div>

<script>
function toggle(ep) {
  const t = ep.querySelector('.tester')
  if (!t) return
  t.classList.toggle('open')
}

async function checkHealth(url, dotId, labelId) {
  const dot = document.getElementById(dotId)
  const lbl = document.getElementById(labelId)
  try {
    const r = await fetch(url, {signal: AbortSignal.timeout(2000)})
    if (r.ok) { dot.classList.add('green'); lbl.textContent += ' ✓' }
    else { dot.classList.add('red'); lbl.textContent += ' ✗' }
  } catch { dot.classList.add('red'); lbl.textContent += ' ✗' }
}
checkHealth('/health', 'dot-go', 'label-go')
checkHealth('http://localhost:8001/health', 'dot-py', 'label-py')

async function send(btn, e) {
  e.stopPropagation()
  const tester = btn.closest('.tester')
  const method = tester.dataset.method
  let path = tester.dataset.path

  // Replace path params
  tester.querySelectorAll('[data-param]').forEach(inp => {
    path = path.replace('{' + inp.dataset.param + '}', inp.value.trim())
  })

  // Query params
  const qEl = tester.querySelector('[data-query]')
  if (qEl && qEl.value.trim()) path += '?' + qEl.value.trim()

  const token = document.getElementById('global-token').value.trim()
  const headers = {'Content-Type': 'application/json'}
  if (token) headers['Authorization'] = 'Bearer ' + token

  const bodyEl = tester.querySelector('[data-body]')
  const opts = {method, headers}
  if (bodyEl && bodyEl.value.trim() && method !== 'GET' && method !== 'DELETE') {
    opts.body = bodyEl.value.trim()
  }

  const resBox = tester.querySelector('.response')
  const statusBox = tester.querySelector('.res-status')
  resBox.classList.remove('show')
  btn.textContent = '...'

  try {
    const r = await fetch(path, opts)
    const text = await r.text()
    let pretty = text
    try { pretty = JSON.stringify(JSON.parse(text), null, 2) } catch {}

    statusBox.textContent = r.status + ' ' + r.statusText
    statusBox.className = 'res-status ' + (r.ok ? 'ok' : 'err')
    resBox.textContent = pretty
    resBox.classList.add('show')

    // Auto-fill token from login/register response
    if (r.ok && (path.includes('/login') || path.includes('/register'))) {
      try {
        const d = JSON.parse(text)
        if (d.access_token) document.getElementById('global-token').value = d.access_token
      } catch {}
    }
  } catch (err) {
    statusBox.textContent = 'Network error: ' + err.message
    statusBox.className = 'res-status err'
    resBox.textContent = ''
    resBox.classList.remove('show')
  } finally {
    btn.textContent = btn.textContent === '...' ? 'Send' : btn.textContent
    const origText = btn.dataset.origText || btn.textContent
    btn.dataset.origText = origText
    btn.textContent = origText
  }
}
</script>
</body>
</html>`

// IndexHandler serves the interactive API docs page at "/"
func IndexHandler(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(indexHTML))
}
