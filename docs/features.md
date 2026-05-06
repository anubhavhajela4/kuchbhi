# Features

This document defines the product direction and the MVP boundaries.

## MVP Features

### Authentication

- Users can sign up and log in.
- Supabase Auth stores identity.
- The Go API validates user JWTs before returning private profile data.

### Connected Profiles

- Users can save handles for Codeforces, LeetCode, and CodeChef.
- Profile ownership verification is not part of MVP.
- Each connected profile stores sync status, last sync time, and data confidence.

### Platform Sync

- Codeforces is implemented first because it has the strongest public API.
- LeetCode and CodeChef are added after the sync pipeline works end to end.
- Sync jobs store raw snapshots before normalizing data.
- Sync failures are stored and shown to the user.

### Unified Dashboard

The dashboard should show:

- connected handles
- rating and rank summary
- solved count
- recent activity
- contest/rating history summary
- sync health
- data confidence per platform

### Analysis

The backend computes:

- consistency score
- strong topics
- weak topics
- recommended difficulty band
- rating momentum
- inactivity risk

Analysis should be explainable. A user should understand why a topic is considered weak.

### Daily Plan

The backend generates one plan per user per day:

- one focus topic
- 2-3 recommended problems
- warmup, target, and optional stretch difficulty
- reason for each recommendation
- completion tracking

The same day should return the same saved plan unless the user explicitly regenerates it in a later feature.

## Later Features

- Platform profile verification
- Public shareable profile report
- Admin/debug dashboard for sync health
- AI-generated coach summaries
- Team and friend comparison
- Calendar streaks and reminders
- Problem bank refresh from multiple sources
- Browser extension for marking external problems complete
