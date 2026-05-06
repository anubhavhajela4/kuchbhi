# CP Journey Analyzer

CP Journey Analyzer is a backend-driven competitive programming analytics platform. The product aggregates a user's Codeforces, LeetCode, and CodeChef profiles, normalizes activity across platforms, analyzes strengths and weaknesses, and generates a personalized daily practice plan.

The project is designed as a serious backend-heavy system, not a static dashboard. The frontend displays dynamic insights returned by the Go backend. Syncing, normalization, scoring, recommendation, caching, and background jobs all belong in the backend.

## MVP Goal

The first milestone is:

```txt
User logs in
  -> connects a Codeforces handle
  -> backend syncs submissions and rating history
  -> dashboard shows real stats
  -> analysis identifies strong and weak topics
  -> daily plan recommends 2-3 problems
```

After Codeforces works end to end, LeetCode and CodeChef adapters should be added behind the same platform interface.

## Tech Stack

- Frontend: Next.js App Router, TypeScript, Tailwind CSS, shadcn/ui-compatible structure
- Backend API: Go, chi, standard net/http patterns
- Database: PostgreSQL
- DB access: pgx plus sqlc-generated typed query code
- Migrations: goose
- Queue: Redis plus asynq
- Auth: Supabase Auth on the frontend, JWT verification in the Go API
- Deployment target: Vercel for web, Fly.io/Render/Railway for API and worker, Supabase or Neon for Postgres, Upstash/Railway for Redis

## Repository Map

```txt
apps/web        Next.js frontend
services/api    Go API, worker, migrations, SQL contracts
docs            Team process, architecture, features, and development rules
```

## Local Development

Prerequisites:

- Go 1.22+
- Node.js 20+
- pnpm 9+
- Docker Desktop

Start local infrastructure:

```bash
docker compose up -d
```

Run the API:

```bash
cd services/api
go run ./cmd/api
```

Run the worker:

```bash
cd services/api
go run ./cmd/worker
```

Run the frontend:

```bash
pnpm install
pnpm --filter @cpjourney/web dev
```

## Development Docs

Read these before starting feature work:

- [Process](docs/process.md)
- [Features](docs/features.md)
- [Development Rules](docs/development-rules.md)
- [HLD and LLD](docs/hld-lld.md)
- [Task Distribution](docs/task-distribution.md)

## Engineering Principle

Keep the backend as the source of truth. The frontend should not compute profile analytics, recommendation scores, topic weakness, or sync status. It should call stable backend APIs and render the response.
