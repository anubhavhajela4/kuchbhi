# Task Distribution For 3 Members

The fastest path is to split by ownership boundaries, not by pages.

## Member 1: API, Auth, and Database

Owns:

- Go API server structure
- config and error response patterns
- Supabase JWT verification
- database migrations
- sqlc query files
- user and connected profile APIs

First deliverable:

```txt
User can authenticate, save a Codeforces handle, and request a manual sync job.
```

## Member 2: Platform Sync and Backend Intelligence

Owns:

- Codeforces adapter
- sync queue and worker
- raw snapshot storage
- normalization layer
- analysis engine
- daily planner

First deliverable:

```txt
Given a Codeforces handle, the worker stores submissions, rating events, topic stats, and a first analysis snapshot.
```

## Member 3: Frontend and Product Experience

Owns:

- Next.js app shell
- auth screens
- connect profile UI
- dashboard page
- analysis page
- daily plan page
- API client and loading/error states

First deliverable:

```txt
Logged-in user can add a handle, trigger sync, and view dashboard data returned by the backend.
```

## Parallel Milestones

### Milestone 1

- Member 1 creates auth and profile APIs.
- Member 2 builds Codeforces fetch and normalization using fixtures.
- Member 3 builds frontend shell with mocked API responses.

### Milestone 2

- Member 1 wires queue job creation and DB queries.
- Member 2 connects worker to database writes.
- Member 3 swaps mocked responses for real API client calls.

### Milestone 3

- Member 1 hardens auth, ownership checks, and error responses.
- Member 2 adds analysis and daily planner.
- Member 3 builds analysis and plan pages.

### Milestone 4

- Add LeetCode adapter.
- Add CodeChef adapter.
- Add admin/debug view for sync status.

## Merge Rule

Do not let frontend mock contracts drift from backend API contracts. If a response shape changes, update the shared type notes and the frontend in the same PR or a paired PR.
