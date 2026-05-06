# Development Rules

Use this document as coding-agent context before starting any task.

## Core Principle

This is a backend-first product. The Go backend owns data fetching, normalization, analysis, recommendation, persistence, and sync status. The frontend renders backend state and handles user interaction.

## Tech Stack Rules

- Frontend uses Next.js App Router, TypeScript, Tailwind CSS, and shadcn/ui-compatible component organization.
- Backend uses Go with chi for routing.
- Database access uses PostgreSQL, pgx, and sqlc-generated typed query code.
- Database migrations use goose.
- Background jobs use Redis and asynq.
- Auth uses Supabase Auth. The frontend obtains the access token; the Go API validates it.
- Do not introduce a second backend framework, ORM, auth system, or queue system without team agreement.

## Backend Structure Rules

- Handlers only parse input, call services, and return responses.
- Services own business logic.
- SQL lives in `services/api/sql`.
- Generated database code lives in `services/api/internal/db/generated`.
- Platform-specific code must stay inside `internal/platforms/{platform}`.
- Sync orchestration must stay separate from platform adapters.
- Analysis and planner logic must be deterministic before optional AI wording is added.

## Frontend Structure Rules

- Pages belong in `apps/web/src/app`.
- Reusable UI belongs in `apps/web/src/components`.
- Product-specific frontend modules belong in `apps/web/src/features`.
- API clients and shared helpers belong in `apps/web/src/lib`.
- Shared frontend types belong in `apps/web/src/types`.
- Do not duplicate backend scoring logic in React components.

## Data Rules

- Store raw external responses before normalizing them.
- Normalize every platform into shared concepts: profile, problem, submission, contest/rating event, topic, and activity.
- Add `data_confidence` to platform-derived insights when data quality differs by platform.
- Prefer upserts for sync results so repeated syncs are idempotent.
- Failed syncs should be visible through status fields and sync logs.

## Quality Rules

- Every backend feature should include service-level tests when logic is non-trivial.
- Platform adapters should use fixtures for parser and normalization tests.
- Every API response should have a stable JSON shape.
- Errors should be explicit, typed where useful, and safe to display.
- Keep feature branches small and mergeable.

## Coding-Agent Prompt Context

When asking a coding agent to work on this repo, include:

```txt
This repo is a backend-first CP analytics platform.
Use Go chi + pgx + sqlc + goose + asynq for backend work.
Use Next.js App Router + TypeScript + Tailwind for frontend work.
Do not put analytics or recommendation logic in the frontend.
Follow docs/hld-lld.md and docs/development-rules.md.
Keep changes scoped, test backend logic, and do not introduce new stack choices.
```
