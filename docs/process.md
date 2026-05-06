# Development Process

Use this process for human teammates and coding agents.

## Branching

- `main` stays stable.
- Create feature branches from `main`.
- Use branch names like:
  - `feat/codeforces-sync`
  - `feat/profile-api`
  - `feat/dashboard-ui`
  - `fix/sync-status`

## Task Flow

1. Read `README.md`, `docs/hld-lld.md`, and `docs/development-rules.md`.
2. Confirm the task belongs to one subsystem.
3. Make the smallest useful implementation.
4. Add tests for backend logic or adapter parsing.
5. Run relevant checks.
6. Open a PR with clear notes on behavior, tests, and follow-up work.

## PR Expectations

Each PR should include:

- what changed
- why it changed
- how it was tested
- any known limitations
- screenshots for frontend changes
- sample API response for backend endpoint changes

## Build Order

Recommended order:

1. API health, config, database, and migrations
2. Supabase auth verification
3. connected profile CRUD
4. Codeforces adapter
5. sync queue and worker
6. normalized storage
7. dashboard API
8. analysis engine
9. daily planner
10. frontend pages
11. LeetCode adapter
12. CodeChef adapter

## Coding-Agent Task Prompt Template

```txt
You are working in the CP Journey Analyzer repo.
Read README.md, docs/hld-lld.md, and docs/development-rules.md first.
Implement only: <specific task>.
Keep backend logic in Go services, not frontend components.
Use existing package boundaries.
Add tests for non-trivial backend behavior.
Do not introduce new stack choices.
Return changed files, test results, and any limitations.
```
