# HLD and LLD

Use this document as the architecture source of truth during development.

## High-Level Design

```txt
Browser
  -> Next.js frontend
  -> Go API server
  -> PostgreSQL
  -> Redis queue
  -> Go worker
  -> External platforms
```

External platforms:

- Codeforces API
- LeetCode public profile/GraphQL-style access
- CodeChef public profile pages

## Component Responsibilities

### Next.js Frontend

- login and session UI
- profile connection forms
- dashboard, analysis, and plan pages
- charts and tables
- frontend API client

The frontend must not own analytics logic.

### Go API Server

- verify Supabase JWTs
- expose user, profile, dashboard, analysis, and plan APIs
- validate ownership
- enqueue sync and planner jobs
- return stable JSON responses

### Go Worker

- process platform sync jobs
- apply platform rate limits
- retry transient failures
- save raw snapshots
- normalize submissions, problems, and rating events
- recompute analysis
- generate daily plans

### PostgreSQL

- durable product data
- raw source snapshots
- normalized submissions and problems
- analysis snapshots
- daily plans

### Redis

- asynq queue storage
- short-lived cache where useful
- job retry and scheduling state

## Low-Level Design

### Backend Package Layout

```txt
cmd/api          API entrypoint
cmd/worker       Worker entrypoint
internal/auth    JWT verification and auth context
internal/config  Environment config
internal/server  Router, middleware, response helpers
internal/db      sqlc output and DB connection helpers
internal/queue   Job client and worker setup
internal/users   User identity service
internal/profiles Connected profile service
internal/platforms Platform adapters
internal/sync    Sync orchestration
internal/analysis Analytics engine
internal/planner Daily plan engine
internal/problems Problem bank logic
```

### Platform Adapter Contract

Every platform adapter must implement the same high-level behavior:

```txt
Fetch profile data by handle
Store raw response
Normalize into shared submissions, problems, rating events, and profile stats
Return data confidence and warnings
```

### Initial API Contract

```txt
GET    /health              (Done)
GET    /me                  (Done - Supabase JWT verified)
GET    /profiles            (Done)
POST   /profiles            (Implemented - Body parsing pending)
PATCH  /profiles/{id}
DELETE /profiles/{id}
POST   /profiles/{id}/sync
GET    /dashboard
GET    /analysis
GET    /plan/today
POST   /plan/today/items/{id}/complete
```

### Queue Jobs

```txt
profile.sync.codeforces
profile.sync.leetcode
profile.sync.codechef
analysis.recompute
plan.generate_daily
problem_bank.refresh
```

### Database Tables

Initial tables:

```txt
users
connected_profiles
sync_jobs
raw_snapshots
problems
submissions
rating_events
analysis_snapshots
daily_plans
daily_plan_items
```

### Sync Flow

```txt
API receives sync request
  -> validate user owns profile
  -> enqueue platform sync job
  -> worker marks sync running
  -> worker fetches external data
  -> worker stores raw snapshot
  -> worker normalizes data
  -> worker upserts normalized records
  -> worker marks sync completed or failed
  -> worker enqueues analysis recompute
```

### Daily Plan Flow

```txt
Frontend requests today's plan
  -> API checks for existing plan
  -> if found, return it
  -> if missing, generate from latest analysis
  -> save plan and items
  -> return stable response
```

## Design Constraints

- Codeforces should be the first complete adapter.
- LeetCode and CodeChef should not block the first end-to-end milestone.
- Store raw snapshots so parser changes can be debugged.
- Recommendation logic should be rule-based before optional AI summaries.
- Avoid platform-specific assumptions leaking into dashboard or planner APIs.
