# Project Analysis — Distributed Code Execution Engine

> **Analyzed on:** 2026-07-12  
> **Goal:** Replica of [Judge0 architecture](https://doi.org/10.23919/MIPRO.2019.8757223) built in Go  
> **Module:** `github.com/go-gateway`  
> **Language:** Go 1.26.3

---

## 1. What Has Been Built (Current State)

The project has a **solid, working core pipeline** — the end-to-end happy path from HTTP submission to sandboxed Docker execution and verdict persistence is fully functional. Below is a component-by-component breakdown.

---

### 1.1 Entry Points (`cmd/`)

| File | Status | Notes |
|------|--------|-------|
| `cmd/api/main.go` | ✅ Complete | Bootstraps config, Postgres pool, Redis queue, HTTP server |
| `cmd/worker/main.go` | ✅ Complete | Bootstraps worker with graceful shutdown via `signal.NotifyContext` |

Both binaries are independently deployable — this is the correct Judge0 pattern of separating the **API Gateway** from the **Code Execution Engine (CEE)** workers.

---

### 1.2 Configuration (`pkg/config/`)

| Feature | Status |
|---------|--------|
| Env-var based config (`DATABASE_URL`, `REDIS_URL`, `PORT`) | ✅ Done |
| Fallback defaults (hardcoded dev credentials) | ✅ Done |
| Secret management / vault integration | ❌ Not done |
| `docker-compose.yml` / K8s manifests | 🟡 `docker-compose.yml` done, K8s manifests missing |

**Note:** `config.go` has a hardcoded `wolverine:dahiya2809` credential as the Postgres fallback — this is a dev convenience but should never reach production.

---

### 1.3 Data Layer (`internal/store/`)

| Feature | Status |
|---------|--------|
| `pgx/v5` connection pool (`pgxpool`) | ✅ Done |
| `CreateSubmission` — inserts with `status: queued` | ✅ Done |
| `GetSubmission` — fetch by UUID | ✅ Done |
| `UpdateVerdict` — sets status, output, error, finished_at | ✅ Done |
| Schema (`schema.sql`) with UUID PK, all verdict columns | ✅ Done |
| Database migrations tooling (e.g., `goose`, `migrate`) | ✅ Done |
| Input-size guards on `code` field | ❌ Not done |

**Schema design is correct** — the `submissions` table covers all lifecycle states: `queued → running → ok | tle | mle | runtime_error | internal_error`.

---

### 1.4 Queue (`internal/queue/`)

| Feature | Status |
|---------|--------|
| Redis `LPUSH` on submit | ✅ Done |
| Redis `BRPOP` with blocking wait (0 timeout = block forever) | ✅ Done |
| JSON serialization of `Job` struct | ✅ Done |
| Queue key: `submissions:queue` | ✅ Done |
| Dead-letter queue / failed job handling | ❌ Not done |
| Job retry logic | ❌ Not done |

The LPUSH/BRPOP pattern matches Judge0's design exactly — workers burn zero CPU while idle.

---

### 1.5 API Layer (`internal/api/`)

#### Router (`router.go`)

| Route | Status | Notes |
|-------|--------|-------|
| `POST /submissions` | ✅ Done | Submit code, returns `{id, status: queued}` |
| `GET /submissions/{id}` | ✅ Done | Poll verdict |
| `POST /execute` | 🟡 Commented out | Legacy synchronous execute endpoint, kept but unused |
| `POST /auth` | ✅ Done | JWT issuance endpoint |
| `GET /metrics` | ❌ Missing | Prometheus metrics endpoint from README |

#### Middleware (`internal/api/middleware/`)

| Feature | Status |
|---------|--------|
| JWT Authentication | ✅ Done |
| Rate Limiting (token-bucket per IP) | ❌ **Directory is empty** |
| Circuit Breaker | ❌ Not implemented |
| Request Logger | ❌ Not implemented |

> **This is the largest gap.** The middleware directory exists but contains zero files. The README describes JWT auth, rate limiting, and circuit breakers — none are implemented.

#### Handlers

| Handler | Status | Notes |
|---------|--------|-------|
| `SubmitHandler.Submit` | ✅ Done | Writes to DB, pushes to Redis |
| `SubmitHandler.GetSubmission` | ✅ Done | UUID validation, DB fetch, JSON response |
| `Execute` (legacy) | ✅ Code exists | Synchronous path, now commented out of router |

**Security gap:** Any unauthenticated client can submit code right now — there are no auth checks at the handler or middleware level.

---

### 1.6 Worker (`internal/worker/`)

| Feature | Status |
|---------|--------|
| BRPOP dequeue loop with context cancellation | ✅ Done |
| Mark submission `running` before execution | ✅ Done |
| Execute via `executor.Get(language)` | ✅ Done |
| Verdict mapping: `DeadlineExceeded → tle`, `exit 137 → mle`, `err → runtime_error`, `nil → ok` | ✅ Done |
| Write verdict + output to Postgres | ✅ Done |
| Graceful shutdown on SIGINT/SIGTERM | ✅ Done |
| Worker concurrency (goroutine pool) | ❌ Not done — single-goroutine sequential processing |
| Worker metrics / utilization tracking | ❌ Not done |

**Critical gap:** The worker processes one job at a time sequentially. Even with multiple worker replicas (K8s HPA), each individual process is single-threaded. A concurrent goroutine pool (e.g., `golang.org/x/sync/errgroup` or semaphore) would multiply throughput per pod.

---

### 1.7 Executor (`internal/executor/`)

| Feature | Status |
|---------|--------|
| `Executor` interface (`Run(code string) (Result, error)`) | ✅ Done |
| `PythonExecutor` — writes temp file, calls `sandbox.RunInContainer` | ✅ Done |
| Language registry (`map[string]Executor`) | ✅ Done |
| Python 3.11 via `python:3.11-slim` | ✅ Done |
| Node.js / Go executors | ❌ Not done (marked "coming soon") |
| Per-language resource tuning (different memory/CPU limits) | ❌ Not done — limits are hardcoded in sandbox |
| Stdin support for test-case input | ❌ Not done |

The extensibility design is excellent — adding a new language is one file + one registry line.

---

### 1.8 Sandbox (`internal/sandbox/`)

#### `docker.go` — Sandboxed Execution

| Security Control | Status | Notes |
|-----------------|--------|-------|
| `--network none` | ✅ Done | No outbound network |
| `--memory 128m` | ✅ Done | OOM kill → exit 137 → `mle` |
| `--cpus 0.5` | ✅ Done | cgroup CPU throttle |
| `--pids-limit 64` | ✅ Done | Fork bomb protection |
| Read-only volume mount (`:ro`) | ✅ Done |  |
| Named container + `docker kill` on timeout | ✅ Done | No leaked containers |
| Outer `context.WithTimeout` (Go-side) | ✅ Done | Container hang recovery |
| Inner `coreutils timeout` (wall-clock) | ❌ Not done | README mentions it but it's not in the `cmd` array |
| `--read-only` filesystem for container root | ❌ Not done |
| User namespace isolation (`--user nobody`) | ❌ Not done |
| `--security-opt no-new-privileges` | ❌ Not done |
| `--cap-drop ALL` | ❌ Not done |

The dual-timeout described in the README (inner `timeout 5s` + outer Go context) is only half-implemented — the Go context timeout exists but the `coreutils timeout` wrapper inside the container is absent.

#### `local.go` — Unsandboxed Local Execution

| Feature | Status |
|---------|--------|
| Runs code directly on host OS with timeout | ✅ Done |
| Used by old synchronous `/execute` path | 🟡 Exists but unused |

> **Security risk:** `local.go` runs arbitrary code on the host. It's currently unused (the router comments out `/execute`), but its existence is a hazard — it should either be gated behind a `dev`-only build tag or removed.

---

### 1.9 Model (`internal/model/execute.go`)

All necessary types are defined:
- `ExecuteRequest` / `ExecuteResponse` (legacy sync path)
- `Job` (queued job payload)
- `Submission` (DB record)
- `Result` (stdout/stderr/exitCode from sandbox)

Everything is idiomatic Go with proper JSON tags and pointer types for nullable fields.

---

## 2. What Is Missing vs. Aspirational Architecture

```
README Target                         │ Current Status
──────────────────────────────────────┼────────────────────────────────────────
JWT Authentication                    │ ✅ Done
Token-bucket Rate Limiting (per IP)   │ ❌ Middleware dir is empty
Circuit Breaker                       │ ❌ Not started
POST /auth endpoint                   │ ✅ Done
GET /metrics (Prometheus)             │ ❌ Not started
deploy/docker-compose.yml             │ ✅ Done
deploy/k8s/ manifests                 │ ❌ Files missing (referenced in README)
deploy/grafana/ dashboard             │ ❌ Files missing (referenced in README)
Worker goroutine concurrency pool     │ ❌ Worker is single-threaded
Inner coreutils timeout               │ ❌ Only outer Go timeout exists
Node.js / Go language executors       │ ❌ Only Python done
Per-language resource tuning          │ ❌ Hardcoded in sandbox
Stdin / test-case input support       │ ❌ Not implemented
Database migration tooling            │ ✅ golang-migrate in docker-compose
Dead-letter / retry queue             │ ❌ Not implemented
Security hardening (--cap-drop, user) │ ❌ Partial
KEDA autoscaler integration           │ ❌ No manifests exist
```

---

## 3. Architecture Comparison: Judge0 Paper vs. This Project

| Judge0 Concept | Paper Description | Project Implementation |
|---------------|-------------------|----------------------|
| **Isolate** sandbox | `isolate` — Linux namespaces + cgroups | Docker with cgroup flags — simpler but less precise |
| **Worker pool** | Multiple CEE processes, each picks one job | Single-threaded Go worker per pod; scalable via K8s replicas |
| **Queue** | Sidekiq (Redis-backed) | Direct Redis LPUSH/BRPOP — functionally equivalent |
| **Verdict codes** | Detailed (AC, WA, TLE, MLE, RE, CE, IE) | Simplified: `ok`, `tle`, `mle`, `runtime_error`, `internal_error` |
| **Compile step** | Separate compile + run phases for compiled langs | Not implemented — only interpreted Python |
| **stdin injection** | Passes test input to code via stdin | ❌ Not implemented |
| **Expected output** | Compare output vs. expected for AC/WA | ❌ Not implemented — no judge logic |
| **Callback URL** | Webhook-style push on verdict | ❌ Not implemented — client must poll |
| **Multi-tenancy** | Per-client tokens with quotas | 🟡 JWT implemented, quotas missing |

> **Key insight:** The project is a solid infrastructure skeleton implementing the *execution pipeline* of Judge0. It does **not yet** implement the *judge* part — there's no test-case input/output comparison, no compile/run phase split, and no WA/AC verdict. It's currently a "run code, return output" engine.

---

## 4. Code Quality Assessment

| Aspect | Rating | Notes |
|--------|--------|-------|
| Package structure | ⭐⭐⭐⭐⭐ | Clean domain separation, idiomatic Go layout |
| Error handling | ⭐⭐⭐⭐ | Errors propagated correctly; some silent ignores in worker |
| Context propagation | ⭐⭐⭐⭐⭐ | Properly threaded through all layers |
| Graceful shutdown | ⭐⭐⭐⭐⭐ | SIGINT/SIGTERM handled in worker |
| Security | ⭐⭐⭐ | Docker flags are good; no auth at all is critical gap |
| Observability | ⭐ | Only `log.Printf` — no metrics, no tracing |
| Test coverage | ⭐ | No tests found in any package |
| Documentation | ⭐⭐⭐⭐⭐ | Excellent README with architecture diagrams |

---

## 5. Execution Flow (Current, End-to-End)

```
Client
  │
  │  POST /submissions {"language":"python","code":"print(1+1)"}
  ▼
[cmd/api/main.go] → [internal/api/router.go]
  │
  ▼
[handler/submission.go: Submit()]
  ├─ store.CreateSubmission()  →  INSERT INTO submissions (status='queued')
  └─ queue.Push(Job{...})      →  LPUSH submissions:queue <json>
  │
  │  HTTP 201 {"id":"<uuid>","status":"queued",...}
  ▼
Client polls GET /submissions/<uuid>

Meanwhile...

[cmd/worker/main.go] → [worker/worker.go: Run()]
  │
  │  BRPOP submissions:queue  (blocks until job arrives)
  ▼
[worker.go: process()]
  ├─ store.UpdateVerdict(id, "running", ...)
  ├─ executor.Get("python")  →  PythonExecutor
  └─ exec.Run(code)
       │
       ├─ os.MkdirTemp()        create /tmp/exec-xxx/
       ├─ os.WriteFile()        write main.py
       └─ sandbox.RunInContainer("python:3.11-slim", tmpDir, [...])
            │
            └─ docker run --rm --name exec-<uuid> \
                  --network none --memory 128m    \
                  --cpus 0.5 --pids-limit 64      \
                  -v /tmp/exec-xxx:/sandbox:ro    \
                  python:3.11-slim                \
                  python3 /sandbox/main.py
            │
            └─ capture stdout/stderr, exit code
  │
  └─ store.UpdateVerdict(id, verdict, stdout, stderr)
       │
       └─  UPDATE submissions SET status=?, output=?, finished_at=NOW()

Client polls again → gets final verdict
```

---

## 6. Recommended Next Steps (Priority Order)

### 🔴 Critical (Security / Correctness)

1. ~~**Implement JWT middleware** in `internal/api/middleware/` — block unauthenticated requests at the router level.~~ (Done)
2. ~~**Add `POST /auth`** route — issue signed JWT tokens.~~ (Done)
3. **Add inner `coreutils timeout`** — wrap the Python command as `["timeout", "5", "python3", "/sandbox/main.py"]` in `python.go` for precise wall-clock enforcement.
4. **Add `--user nobody`**, `--cap-drop ALL`, `--security-opt no-new-privileges` to `docker.go`.
5. **Remove or build-tag `local.go`** — running host-native code is unsafe.

### 🟡 Important (Feature Completeness)

6. **Concurrent worker goroutine pool** — use a semaphore or `golang.org/x/sync/semaphore` to run N jobs in parallel per worker pod.
7. **Prometheus metrics** — `GET /metrics` endpoint tracking `submissions_total`, `queue_depth`, `execution_duration_seconds`.
8. **Rate limiting** — token-bucket middleware using `golang.org/x/time/rate`.
9. **Stdin support** — pass test-case input to executor, enable judge-style comparison.
10. **Node.js and Go executors** — extend the registry.

### 🟢 Infrastructure

11. ~~**Create `deploy/docker-compose.yml`** — the README references it but the file doesn't exist.~~ (Done)
12. **Create `deploy/k8s/`** manifests — API deployment, worker deployment, KEDA HPA.
13. ~~**Add database migration tooling** — `golang-migrate` or `goose`.~~ (Done)
14. **Dead-letter queue** — move failed jobs to a DLQ after N retries.

### 🔵 Long-term (Full Judge0 Parity)

15. **Compile + run phase split** — for C/C++/Java, add a compile step, map compilation errors to `compile_error` verdict.
16. **Expected output comparison** — store expected output per submission, emit `accepted` or `wrong_answer`.
17. **Circuit breaker** — wrap downstream calls (DB, Redis, Docker) with a breaker.
18. **Webhook / callback** — push verdict to a callback URL instead of requiring polling.

---

## 7. File Inventory

```
go-gateway/
├── cmd/
│   ├── api/main.go              ✅ 33 lines  — bootstraps API server
│   └── worker/main.go           ✅ 36 lines  — bootstraps worker process
├── internal/
│   ├── api/
│   │   ├── router.go            ✅ 25 lines  — routes registered, wrapped with JWT middleware
│   │   ├── handler/
│   │   │   ├── submission.go    ✅ 74 lines  — Submit + GetSubmission
│   │   │   ├── execute.go       🟡 49 lines  — legacy sync execute (unused)
│   │   │   └── auth.go          ✅ 45 lines  — AuthHandler issues JWTs
│   │   └── middleware/
│   │       └── auth.go          ✅ 49 lines  — JWT middleware
│   ├── worker/
│   │   └── worker.go            ✅ 89 lines  — dequeue → execute → verdict
│   ├── executor/
│   │   ├── execute.go           ✅ 12 lines  — Executor interface
│   │   ├── python.go            ✅ 46 lines  — Python executor
│   │   └── registry.go          ✅ 18 lines  — language dispatch map
│   ├── sandbox/
│   │   ├── docker.go            ✅ 57 lines  — Docker run wrapper
│   │   └── local.go             🟡 35 lines  — host-native exec (unused/unsafe)
│   ├── store/
│   │   ├── postgres.go          ✅ 71 lines  — 3 CRUD operations
│   │   └── schema.sql           ✅ 12 lines  — submissions table
│   ├── queue/
│   │   └── redis.go             ✅ 53 lines  — LPUSH/BRPOP
│   └── model/
│       └── execute.go           ✅ 41 lines  — all domain types
└── pkg/
    └── config/
        └── config.go            ✅ 30 lines  — env-var config with defaults

Total: ~14 source files, ~648 lines of Go
Missing: middleware/, deploy/, tests
```

---

## 8. Summary

> The project is approximately **55-60% complete** relative to its aspirational architecture.

**What works:** The full async execution pipeline — HTTP API → PostgreSQL → Redis queue → Docker-sandboxed execution → verdict persistence — is functional and correct. The code quality is high, the package design is idiomatic Go, and the sandboxing flags are appropriate.

**What's missing:** Rate limiting, observability (Prometheus), infrastructure files (K8s manifests), worker concurrency, most language executors, and judge logic (stdin/expected output).

The strongest foundation to build on is the **executor/registry pattern** and the **clean pipeline separation** between API and Worker — both are designed for extensibility and horizontal scale.
