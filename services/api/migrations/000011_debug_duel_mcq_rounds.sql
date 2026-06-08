-- +goose Up
ALTER TABLE debug_challenges
  ADD COLUMN IF NOT EXISTS question_kind TEXT NOT NULL DEFAULT 'wrong_line',
  ADD COLUMN IF NOT EXISTS options JSONB NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN IF NOT EXISTS correct_option_id TEXT,
  ADD COLUMN IF NOT EXISTS explanation TEXT;

ALTER TABLE debug_matches
  ADD COLUMN IF NOT EXISTS question_count INTEGER NOT NULL DEFAULT 10;

CREATE TABLE IF NOT EXISTS debug_match_questions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  match_id UUID NOT NULL REFERENCES debug_matches(id) ON DELETE CASCADE,
  question_id UUID NOT NULL REFERENCES debug_challenges(id) ON DELETE RESTRICT,
  round_no INTEGER NOT NULL,
  winner_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  opened_at TIMESTAMPTZ,
  closed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT debug_match_questions_round_unique UNIQUE (match_id, round_no),
  CONSTRAINT debug_match_questions_question_unique UNIQUE (match_id, question_id)
);

CREATE INDEX IF NOT EXISTS debug_match_questions_match_round_idx
  ON debug_match_questions(match_id, round_no);

CREATE INDEX IF NOT EXISTS debug_match_questions_open_idx
  ON debug_match_questions(match_id, opened_at, closed_at);

CREATE TABLE IF NOT EXISTS debug_answers (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  match_id UUID NOT NULL REFERENCES debug_matches(id) ON DELETE CASCADE,
  question_id UUID NOT NULL REFERENCES debug_challenges(id) ON DELETE CASCADE,
  round_no INTEGER NOT NULL,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  selected_option_id TEXT NOT NULL,
  correct BOOLEAN NOT NULL DEFAULT FALSE,
  points_awarded INTEGER NOT NULL DEFAULT 0,
  response_ms INTEGER NOT NULL DEFAULT 0,
  answered_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT debug_answers_match_question_user_unique UNIQUE (match_id, question_id, user_id)
);

CREATE INDEX IF NOT EXISTS debug_answers_match_round_idx
  ON debug_answers(match_id, round_no, answered_at);

CREATE INDEX IF NOT EXISTS debug_answers_user_time_idx
  ON debug_answers(user_id, answered_at DESC);

UPDATE debug_challenges
SET
  question_kind = 'wrong_line',
  options = '[
    {"id":"A","text":"Initialize high as a.size() - 1 and allow low <= high."},
    {"id":"B","text":"Start low from 1 because arrays are 1-indexed in C++."},
    {"id":"C","text":"Return high after the loop instead of low."},
    {"id":"D","text":"Use mid = (low + high + 1) / 2 for all lower-bound searches."}
  ]'::jsonb,
  correct_option_id = 'A',
  explanation = 'The bug is a boundary mismatch: high is exclusive but the loop is written like a closed interval search.'
WHERE slug = 'binary-search-boundary-bug';

INSERT INTO debug_challenges (
  slug,
  title,
  statement,
  buggy_code,
  language,
  difficulty,
  tags,
  question_kind,
  options,
  correct_option_id,
  explanation,
  status
)
VALUES
(
  'prefix-sum-off-by-one',
  'Prefix Sum Query Trap',
  'For 0-indexed inclusive range sum query [l, r], which expression is correct when pref[i + 1] stores sum of a[0..i]?',
  'vector<int> pref(n + 1); for (int i = 0; i < n; i++) pref[i + 1] = pref[i] + a[i];',
  'cpp',
  1050,
  ARRAY['prefix-sum', 'indexing', 'range-query'],
  'correct_result',
  '[
    {"id":"A","text":"pref[r] - pref[l]"},
    {"id":"B","text":"pref[r + 1] - pref[l]"},
    {"id":"C","text":"pref[r] - pref[l - 1]"},
    {"id":"D","text":"pref[r + 1] - pref[l + 1]"}
  ]'::jsonb,
  'B',
  'The prefix array is shifted by one, so [l, r] maps to pref[r + 1] - pref[l].',
  'published'
),
(
  'two-pointer-stale-window',
  'Two Pointer Window Bug',
  'In a sliding window that keeps sum <= k for positive numbers, which line fixes the stale window size bug?',
  'while (sum > k) { l++; sum -= a[l]; } ans = max(ans, r - l + 1);',
  'cpp',
  1180,
  ARRAY['two-pointers', 'sliding-window', 'implementation'],
  'wrong_line',
  '[
    {"id":"A","text":"Move l++ after subtracting: sum -= a[l]; l++;"},
    {"id":"B","text":"Use while (sum >= k) instead of while (sum > k)."},
    {"id":"C","text":"Replace max with min for ans."},
    {"id":"D","text":"Reset sum to zero every time sum > k."}
  ]'::jsonb,
  'A',
  'The current code increments l before removing a[l], so it subtracts the wrong element.',
  'published'
),
(
  'mod-negative-output',
  'Negative Modulo Output',
  'In C++, what should be used to normalize (x - y) modulo MOD when x may be smaller than y?',
  'int value = (x - y) % MOD;',
  'cpp',
  1220,
  ARRAY['modular-arithmetic', 'implementation'],
  'correct_result',
  '[
    {"id":"A","text":"(x - y) % MOD is already always non-negative."},
    {"id":"B","text":"((x - y) % MOD + MOD) % MOD"},
    {"id":"C","text":"(x + y) % MOD"},
    {"id":"D","text":"abs(x - y) % MOD"}
  ]'::jsonb,
  'B',
  'C++ keeps the sign of the left operand for %, so add MOD before taking modulo again.',
  'published'
),
(
  'dfs-parent-cycle',
  'DFS Cycle False Positive',
  'In an undirected graph DFS cycle check, which missing condition avoids treating the parent edge as a cycle?',
  'if (visited[v]) return true;',
  'cpp',
  1300,
  ARRAY['graphs', 'dfs', 'cycles'],
  'wrong_line',
  '[
    {"id":"A","text":"Only report a visited neighbor as a cycle when v != parent."},
    {"id":"B","text":"Never mark nodes visited in undirected graphs."},
    {"id":"C","text":"Sort adjacency lists before DFS."},
    {"id":"D","text":"Use BFS because DFS cannot detect cycles."}
  ]'::jsonb,
  'A',
  'The edge back to the parent is expected in an undirected graph and must be excluded.',
  'published'
),
(
  'bfs-level-visited',
  'BFS Duplicate Push',
  'When should a node be marked visited in standard shortest-path BFS on an unweighted graph?',
  'for (int v : adj[u]) if (!vis[v]) q.push(v);',
  'cpp',
  1250,
  ARRAY['bfs', 'graphs', 'shortest-path'],
  'invariant',
  '[
    {"id":"A","text":"When it is popped from the queue."},
    {"id":"B","text":"When it is pushed into the queue."},
    {"id":"C","text":"Only after all of its neighbors are processed."},
    {"id":"D","text":"Visited is not required for BFS."}
  ]'::jsonb,
  'B',
  'Marking on push prevents the same node from being enqueued many times by different parents.',
  'published'
),
(
  'dp-knapsack-loop-order',
  'Knapsack Loop Direction',
  'For 0/1 knapsack using one-dimensional dp, why must capacity usually be iterated downward?',
  'for (int w = weight; w <= W; w++) dp[w] = max(dp[w], dp[w - weight] + value);',
  'cpp',
  1450,
  ARRAY['dp', 'knapsack', 'loop-order'],
  'invariant',
  '[
    {"id":"A","text":"Downward iteration prevents using the same item more than once."},
    {"id":"B","text":"Downward iteration makes the complexity O(log W)."},
    {"id":"C","text":"Upward iteration is always correct for 0/1 knapsack."},
    {"id":"D","text":"The loop direction only affects memory, not correctness."}
  ]'::jsonb,
  'A',
  'Upward iteration reuses dp states updated by the same item, turning 0/1 knapsack into unbounded knapsack.',
  'published'
),
(
  'dijkstra-negative-edge',
  'Dijkstra Assumption',
  'Which input property breaks the correctness guarantee of normal Dijkstra?',
  'priority_queue<pair<int,int>, vector<pair<int,int>>, greater<pair<int,int>>> pq;',
  'cpp',
  1500,
  ARRAY['graphs', 'dijkstra', 'shortest-path'],
  'concept',
  '[
    {"id":"A","text":"Disconnected graph."},
    {"id":"B","text":"Multiple edges between the same pair of nodes."},
    {"id":"C","text":"Negative edge weights."},
    {"id":"D","text":"A graph with more edges than vertices."}
  ]'::jsonb,
  'C',
  'Dijkstra relies on non-negative edge weights so finalized distances never need to decrease later.',
  'published'
),
(
  'binary-lifting-parent-zero',
  'Binary Lifting Root Case',
  'In binary lifting for LCA, what is the safest parent value for the root when using -1 as no-parent?',
  'up[root][0] = -1; up[v][j] = up[up[v][j-1]][j-1];',
  'cpp',
  1580,
  ARRAY['trees', 'lca', 'binary-lifting'],
  'edge_case',
  '[
    {"id":"A","text":"Guard -1 before indexing, or set root parent to root consistently."},
    {"id":"B","text":"Set root parent to a random leaf."},
    {"id":"C","text":"Use 1-indexing and the issue disappears."},
    {"id":"D","text":"Only compute up[v][0], higher jumps are unnecessary."}
  ]'::jsonb,
  'A',
  'Indexing up[-1] is invalid; either guard the sentinel or avoid it by pointing root to itself.',
  'published'
),
(
  'greedy-sort-key',
  'Interval Greedy Key',
  'For selecting the maximum number of non-overlapping intervals, what should be the primary sort key?',
  'sort(intervals.begin(), intervals.end());',
  'cpp',
  1350,
  ARRAY['greedy', 'intervals', 'sorting'],
  'concept',
  '[
    {"id":"A","text":"Start time ascending."},
    {"id":"B","text":"End time ascending."},
    {"id":"C","text":"Interval length descending."},
    {"id":"D","text":"Input order."}
  ]'::jsonb,
  'B',
  'Choosing the earliest finishing compatible interval leaves maximum room for future intervals.',
  'published'
),
(
  'set-iterator-erase',
  'Iterator Erase Bug',
  'Which erase pattern is safe while iterating over a std::set?',
  'for (auto it = s.begin(); it != s.end(); it++) { if (bad(*it)) s.erase(it); }',
  'cpp',
  1380,
  ARRAY['stl', 'iterators', 'implementation'],
  'wrong_line',
  '[
    {"id":"A","text":"Use it = s.erase(it) when erasing, otherwise ++it."},
    {"id":"B","text":"Erase by value and keep using the same iterator."},
    {"id":"C","text":"Use reverse iterators only."},
    {"id":"D","text":"Copy the set into a vector after every erase."}
  ]'::jsonb,
  'A',
  'Erasing invalidates that iterator; set::erase(iterator) returns the next valid iterator in modern C++.',
  'published'
),
(
  'overflow-midpoint',
  'Midpoint Overflow',
  'Which midpoint formula avoids overflow when low and high can be large integers?',
  'int mid = (low + high) / 2;',
  'cpp',
  1120,
  ARRAY['binary-search', 'overflow', 'implementation'],
  'wrong_line',
  '[
    {"id":"A","text":"int mid = low + (high - low) / 2;"},
    {"id":"B","text":"int mid = low * high / 2;"},
    {"id":"C","text":"int mid = high - low / 2;"},
    {"id":"D","text":"int mid = (low - high) / 2;"}
  ]'::jsonb,
  'A',
  'Subtract before adding back to low so the intermediate sum does not overflow.',
  'published'
),
(
  'toposort-cycle',
  'Topo Sort Cycle Signal',
  'In Kahn topological sort, how do you detect that the directed graph has a cycle?',
  'while (!q.empty()) { int u = q.front(); q.pop(); order.push_back(u); }',
  'cpp',
  1420,
  ARRAY['graphs', 'toposort', 'cycles'],
  'correct_result',
  '[
    {"id":"A","text":"If order.size() < n after processing."},
    {"id":"B","text":"If the queue was non-empty initially."},
    {"id":"C","text":"If any node has outdegree zero."},
    {"id":"D","text":"Kahn algorithm cannot detect cycles."}
  ]'::jsonb,
  'A',
  'Nodes remaining outside the produced order could not be reduced to indegree zero, which indicates a cycle.',
  'published'
)
ON CONFLICT (slug) DO UPDATE
SET
  title = EXCLUDED.title,
  statement = EXCLUDED.statement,
  buggy_code = EXCLUDED.buggy_code,
  language = EXCLUDED.language,
  difficulty = EXCLUDED.difficulty,
  tags = EXCLUDED.tags,
  question_kind = EXCLUDED.question_kind,
  options = EXCLUDED.options,
  correct_option_id = EXCLUDED.correct_option_id,
  explanation = EXCLUDED.explanation,
  status = EXCLUDED.status,
  updated_at = now();

-- +goose Down
DROP TABLE IF EXISTS debug_answers;
DROP TABLE IF EXISTS debug_match_questions;

ALTER TABLE debug_matches
  DROP COLUMN IF EXISTS question_count;

ALTER TABLE debug_challenges
  DROP COLUMN IF EXISTS explanation,
  DROP COLUMN IF EXISTS correct_option_id,
  DROP COLUMN IF EXISTS options,
  DROP COLUMN IF EXISTS question_kind;
