# Project Analysis — Distributed Code Execution Engine

> **Analyzed on:** 2026-07-12 | **Updated on:** 2026-09-27  
> **Goal:** Replica of [Judge0 architecture](https://doi.org/10.23919/MIPRO.2019.8757223) built in Go  
> **Module:** `github.com/go-gateway`  
> **Language:** Go 1.26.3

---

## 1. What Has Been Built (Current State)

The project has a **solid, working core pipeline** — the end-to-end happy path from HTTP submission to sandboxed isolate execution, judge-style output comparison, and verdict persistence is fully functional.

---

### 1.1 Entry Points (`cmd/`)

| File | Status | Notes |
|------|--------|-------|
| `cmd/api/main.go` | ✅ Complete | Bootstraps config, Postgres pool, Redis queue, HTTP server |
| `cmd/worker/main.go` | ✅ Complete | Bootstraps storage provider, worker with graceful shutdown via `signal.NotifyContext` |

Both binaries are independently deployable — this is the correct Judge0 pattern of separating the **API Gateway** from the **Code Execution Engine (CEE)** workers.

---

### 1.2 Configuration (`pkg/config/`)

| Feature | Status |
|---------|--------|
| Env-var based config (`DATABASE_URL`, `REDIS_URL`, `PORT`) | ✅ Done |
| `JWT_SECRET` config | ✅ Done |
| `STORAGE_BACKEND`, `S3_BUCKET_NAME`, `AWS_REGION` config | ✅ Done |
| Fallback defaults (hardcoded dev credentials) | ✅ Done |
| Secret management / vault integration | ❌ Not done |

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
| Database migrations tooling (`golang-migrate`) | ✅ Done |
| Input-size guards on `code` field | ❌ Not done |

---

### 1.4 Queue (`internal/queue/`)

| Feature | Status |
|---------|--------|
| Redis `LPUSH` on submit | ✅ Done |
| Redis `BRPOP` with blocking wait | ✅ Done |
| JSON serialization of `Job` struct (`TestCaseFileKey` included) | ✅ Done |
| Queue key: `submissions:queue` | ✅ Done |
| Dead-letter queue / failed job handling | ❌ Not done |
| Job retry logic | ❌ Not done |

---

### 1.5 API Layer (`internal/api/`)

#### Router (`router.go`)

| Route | Status | Notes |
|-------|--------|-------|
| `POST /submissions` | ✅ Done | Submit code, returns `{id, status: queued}` |
| `GET /submissions/{id}` | ✅ Done | Poll verdict |
| `POST /auth` | ✅ Done | JWT issuance endpoint |
| `GET /metrics` | ❌ Missing | Prometheus metrics endpoint |

#### Middleware (`internal/api/middleware/`)

| Feature | Status |
|---------|--------|
| JWT Authentication (`JWTAuth` wraps entire mux) | ✅ Done — blocks all routes except `/auth` |
| Rate Limiting (token-bucket per IP) | ❌ Not implemented |
| Circuit Breaker | ❌ Not implemented |
| Request Logger | ❌ Not implemented |

#### Handlers

| Handler | Status | Notes |
|---------|--------|-------|
| `SubmitHandler.Submit` | ✅ Done | Writes to DB, pushes to Redis with `TestCaseFileKey` |
| `SubmitHandler.GetSubmission` | ✅ Done | UUID validation, DB fetch, JSON response |

---

### 1.6 Worker (`internal/worker/`)

| Feature | Status |
|---------|--------|
| BRPOP dequeue loop with context cancellation | ✅ Done |
| Mark submission `running` before execution | ✅ Done |
| Execute via `executor.Run(job)` with injected storage provider | ✅ Done |
| Verdict mapping: `Accepted`, `Wrong Answer`, `Time Limit Exceeded`, `Memory Limit Exceeded`, `Runtime Error`, `Compile Error` | ✅ Done |
| Write verdict + output to Postgres | ✅ Done |
| Graceful shutdown on SIGINT/SIGTERM | ✅ Done |
| Worker concurrency (unbounded `go` per job) | ⚠️ Concurrent but **no goroutine pool / cap** |
| Worker metrics / utilization tracking | ❌ Not done |

> **Note:** Jobs are dispatched with `go w.process(ctx, job)` — so execution IS concurrent. However there is no semaphore/pool limiting how many run simultaneously. Under heavy load this could exhaust resources.

---

### 1.7 Executor (`internal/executor/`)

| Feature | Status |
|---------|--------|
| `Run(ctx, job)` → calls injected storage provider + sandbox | ✅ Done |
| `SetProvider(p storage.Provider)` injection pattern | ✅ Done |
| Language registry (`map[string]Language`) | ✅ Done |
| Python executor | ✅ Done |
| C++ executor (compile + run) | ✅ Done |
| Go executor | ⚠️ Defined but **commented out** in `registry.go` |
| Node.js executor | ❌ Not present |
| Inner `coreutils timeout` wrapper in run command | ❌ Not done — time limiting done via isolate flags only |
| Per-language resource tuning (different memory/CPU limits) | ❌ Not done — limits are per-submission from request |

---

### 1.8 Storage (`pkg/storage/`)

| Feature | Status |
|---------|--------|
| `Provider` interface (`GetTestCases(ctx, key)`) | ✅ Done |
| `local.Provider` — reads `.in`/`.out` pairs from local directory | ✅ Done |
| `s3.Provider` — downloads `.in`/`.out` from S3 prefix; caches to `/tmp/testcases/{key}` | ✅ Done |
| Provider injected via `STORAGE_BACKEND` env var at worker startup | ✅ Done |
| Test case upload API (`POST /problems/{id}/testcases`) | ❌ Not done |

---

### 1.9 Sandbox (`internal/sandbox/`)

#### `isolate.go` — Isolate Sandboxed Execution

| Feature | Status | Notes |
|---------|--------|-------|
| Isolate sandbox init/cleanup (`--init`, `--cleanup`) | ✅ Done |
| Cgroup-based memory enforcement (`--cg`, `-m`) | ✅ Done |
| CPU time limit (`-t`) + wall time limit (`-w`) | ✅ Done |
| Environment whitelist (`-E PATH`) | ✅ Done |
| Metadata file parsing (status, exitcode, time, memory) | ✅ Done |
| Separate compile step inside isolate (with `-p` for forking) | ✅ Done |
| Stdin injection per test case | ✅ Done |
| Multi-test-case loop (`RunTestCasesInIsolate`) | ✅ Done |
| Codeforces-style token comparison (`compareOutputs`) | ✅ Done |
| Verdict: Accepted, Wrong Answer, TLE, MLE, RE, Compile Error | ✅ Done |
| Stop on first failed test case | ✅ Done |
| Inner `coreutils timeout` in command arrays | ❌ Not done |
| Explicit `--user` UID flag | ❌ Not done |

---

### 1.10 Model (`internal/model/execute.go`)

All necessary types are defined:
- `Job` (queued job payload, includes `TestCaseFileKey`)
- `Submission` (DB record with full verdict fields)
- `Result` (aggregated verdict + per-test-case breakdown)
- `TestCase` (ID, Input, ExpectedOutput)
- `TestCaseResult` (ID, Verdict, Time, Memory, Stdout, Stderr, ExitCode, IsolateStatus)

---

## 2. What Is Missing vs. Aspirational Architecture

```
README Target                         │ Current Status
──────────────────────────────────────┼────────────────────────────────────────
JWT Authentication                    │ ✅ Done — wraps entire mux
Token-bucket Rate Limiting (per IP)   │ ❌ Middleware dir has only auth.go
Circuit Breaker                       │ ❌ Not started
POST /auth endpoint                   │ ✅ Done
GET /metrics (Prometheus)             │ ❌ Not started
deploy/docker-compose.yml             │ ✅ Done (with storage env var docs)
deploy/k8s/ manifests                 │ ❌ Directory does not exist
deploy/grafana/ dashboard             │ ❌ Directory does not exist
Worker goroutine pool (capped)        │ ⚠️ Concurrent but unbounded
Inner coreutils timeout               │ ❌ Only isolate -t/-w flags exist
Node.js executor                      │ ❌ Not present
Go executor                           │ ⚠️ Defined but commented out
Per-language resource tuning          │ ❌ Per-submission from request only
Stdin / test-case input support       │ ✅ Done (both single and multi-TC)
Expected output / WA/AC verdict       │ ✅ Done (Codeforces token comparison)
Storage abstraction (local + S3)      │ ✅ Done
Compile + run phase split             │ ✅ Done (g++ → isolate → ./main)
Database migration tooling            │ ✅ Done (golang-migrate)
Dead-letter / retry queue             │ ❌ Not implemented
Security hardening (isolate built-in) │ ⚠️ Isolate namespaces + cgroups; no --user
Test case upload API endpoint         │ ❌ Not implemented
Webhook / callback verdict push       │ ❌ Clients must poll
KEDA autoscaler integration           │ ❌ No manifests exist
```

---

## 3. Architecture Comparison: Judge0 Paper vs. This Project

| Judge0 Concept | Paper Description | Project Implementation |
|---------------|-------------------|----------------------|
| **Isolate** sandbox | `isolate` — Linux namespaces + cgroups | ✅ `isolate` binary used directly with cgroup flags |
| **Worker pool** | Multiple CEE processes, each picks one job | ⚠️ Unbounded goroutines per pod; K8s replicas for scale |
| **Queue** | Sidekiq (Redis-backed) | ✅ Redis LPUSH/BRPOP — functionally equivalent |
| **Verdict codes** | Detailed (AC, WA, TLE, MLE, RE, CE, IE) | ✅ AC, WA, TLE, MLE, RE, CE, Internal Error all mapped |
| **Compile step** | Separate compile + run phases for compiled langs | ✅ Compile inside isolate, separate from run phase |
| **stdin injection** | Passes test input to code via stdin | ✅ Per test case, written to `stdin.txt` and piped |
| **Expected output** | Compare output vs. expected for AC/WA | ✅ Token-based whitespace-insensitive comparison |
| **Storage** | Test cases stored per-problem | ✅ Local FS or S3 via pluggable `Provider` interface |
| **Callback URL** | Webhook-style push on verdict | ❌ Not implemented — client must poll |
| **Multi-tenancy** | Per-client tokens with quotas | 🟡 JWT implemented, quotas/rate limiting missing |

---

## 4. Code Quality Assessment

| Aspect | Rating | Notes |
|--------|--------|-------|
| Package structure | ⭐⭐⭐⭐⭐ | Clean domain separation, idiomatic Go layout |
| Error handling | ⭐⭐⭐⭐ | Errors propagated correctly; debug logging added to worker |
| Context propagation | ⭐⭐⭐⭐⭐ | Properly threaded through all layers |
| Graceful shutdown | ⭐⭐⭐⭐⭐ | SIGINT/SIGTERM handled in worker |
| Security | ⭐⭐⭐⭐ | Isolate sandbox is correct; no rate limiting is a gap |
| Observability | ⭐ | Only `log.Printf` — no metrics, no tracing |
| Test coverage | ⭐ | No automated tests |
| Documentation | ⭐⭐⭐⭐⭐ | Excellent README with architecture diagrams |

---

## 5. Execution Flow (Current, End-to-End)

```
Client
  │
  │  POST /submissions {JSON with code, language, test_case_file_key, ...}
  ▼
[cmd/api/main.go] → [internal/api/router.go]
  │
  │  middleware.JWTAuth() validates Bearer token → 401 if invalid
  ▼
[handler/submission.go: Submit()]
  ├─ store.CreateSubmission()   → INSERT INTO submissions (status='queued')
  └─ queue.Push(Job{..., TestCaseFileKey})  → LPUSH submissions:queue <json>
  │
  │  HTTP 201 {"id":"<uuid>","status":"queued",...}
  ▼
Client polls GET /submissions/<uuid>

Meanwhile...

[cmd/worker/main.go]
  ├─ config.Load() reads STORAGE_BACKEND
  ├─ local.New() or s3.New() → executor.SetProvider(p)
  └─ worker.New(db, q).Run(ctx)
       │
       │  BRPOP submissions:queue (blocks until job arrives)
       ▼
[worker.go: process()]  ← runs in a goroutine
  ├─ store.UpdateVerdict(id, "running", ...)
  └─ executor.Run(ctx, job)
       │
       ├─ provider.GetTestCases(ctx, key)
       │     local: os.ReadDir(key)  ← .in/.out pairs
       │     s3:    s3.ListObjectsV2 → download → cache /tmp/testcases/{key}/
       │
       └─ sandbox.RunTestCasesInIsolate(...)
            │
            ├─ isolate --init  (create sandbox)
            ├─ write source file to box/
            ├─ copy ld.bfd to box/
            │
            ├─ [if compiled language]
            │     isolate --run -- g++ -O2 -o main main.cpp
            │     → Compile Error on failure
            │
            └─ for each TestCase:
                  write input → stdin.txt
                  isolate -t <TL> -w <TL+2> -m <ML> --run -- ./main
                  parse metadata (time, memory, status)
                  compareOutputs(actual, expected)  ← token-based
                  → Accepted / Wrong Answer / TLE / MLE / RE
                  break on first failure

  └─ store.UpdateVerdict(id, "completed", verdict, stdout, msg)
       └─ UPDATE submissions SET verdict=?, ...

Client polls again → gets final verdict
```

---

## 6. Recommended Next Steps (Priority Order)

### 🔴 Critical (Security / Correctness)

1. **Bounded goroutine pool** — replace unbounded `go w.process()` with a semaphore (e.g., `golang.org/x/sync/semaphore`) to cap concurrent sandbox executions.
2. **Add inner `coreutils timeout`** — wrap run commands as `["timeout", "5", "./main"]` for precise wall-clock enforcement independent of isolate.
3. **Rate limiting** — token-bucket middleware using `golang.org/x/time/rate` to protect from submission floods.

### 🟡 Important (Feature Completeness)

4. **Test case upload API** — `POST /problems/{id}/testcases` to accept `.zip`, validate pairs, store via `Provider`.
5. **Prometheus metrics** — `GET /metrics` endpoint tracking `submissions_total`, `queue_depth`, `execution_duration_seconds`.
6. **Dead-letter queue** — move failed jobs to a DLQ after N retries instead of silently discarding.
7. **Node.js executor** — add to registry; uncomment Go executor.

### 🟢 Infrastructure

8. **Create `deploy/k8s/`** manifests — API deployment, worker deployment, KEDA HPA.
9. **Create `deploy/grafana/`** dashboard JSON.
10. **Dead-letter queue** — move failed jobs to a DLQ key after N retries.

### 🔵 Long-term (Full Judge0 Parity)

11. **Webhook / callback** — push verdict to a callback URL instead of requiring polling.
12. **Circuit breaker** — wrap downstream calls (DB, Redis) with a breaker.
13. **Per-language resource tuning** — default time/memory limits per language in the registry.
14. **Multi-tenancy quotas** — per-client submission rate limits and monthly caps.

---

## 7. File Inventory

```
go-gateway/
├── cmd/
│   ├── api/main.go              ✅ — bootstraps API server
│   └── worker/main.go           ✅ — bootstraps storage provider + worker
├── internal/
│   ├── api/
│   │   ├── router.go            ✅ — 3 routes + JWT middleware wrapper
│   │   ├── handler/
│   │   │   ├── submission.go    ✅ — Submit (with TestCaseFileKey) + GetSubmission
│   │   │   └── auth.go          ✅ — AuthHandler issues JWTs
│   │   └── middleware/
│   │       └── auth.go          ✅ — JWT middleware
│   ├── worker/
│   │   └── worker.go            ✅ — dequeue → execute → verdict (concurrent goroutines)
│   ├── executor/
│   │   ├── execute.go           ✅ — Run() uses injected Provider; SetProvider()
│   │   └── registry.go          ✅ — python, cpp registered; go commented out
│   ├── sandbox/
│   │   └── isolate.go           ✅ — RunInIsolate + RunTestCasesInIsolate + compareOutputs
│   ├── store/
│   │   ├── postgres.go          ✅ — 3 CRUD operations
│   │   └── schema.sql           ✅ — submissions table
│   ├── queue/
│   │   └── redis.go             ✅ — LPUSH/BRPOP
│   └── model/
│       └── execute.go           ✅ — Job, Submission, Result, TestCase, TestCaseResult
└── pkg/
    ├── config/
    │   └── config.go            ✅ — env-var config (DB, Redis, JWT, Storage)
    └── storage/
        ├── provider.go          ✅ — Provider interface
        ├── local/
        │   └── local.go         ✅ — local filesystem implementation
        └── s3/
            └── s3.go            ✅ — AWS S3 implementation with local cache

Missing: deploy/k8s/, deploy/grafana/, rate limiting middleware, metrics endpoint
```

---

## 8. Summary

> The project is approximately **70-75% complete** relative to its aspirational architecture.

**What works:** The full async execution pipeline — HTTP API → JWT auth → PostgreSQL → Redis queue → isolate-sandboxed execution with compile/run split → multi-test-case evaluation → Codeforces-style token comparison → WA/AC/TLE/MLE/RE/CE verdict → persistence — is **fully functional**. The pluggable storage backend (local FS + S3) provides a clean path to cloud deployment.

**What's missing:** Rate limiting, observability (Prometheus), infrastructure files (K8s manifests, Grafana), bounded worker goroutine pool, webhook callback, and test case upload API.

The strongest foundation to build on is the **`storage.Provider` interface**, the **`RunTestCasesInIsolate` judge engine**, and the **clean pipeline separation** between API and Worker — all designed for extensibility and horizontal scale.
