import type { DashboardResponse } from "@/types/api";

export const dashboardPreview: DashboardResponse = {
  user: {
    id: "preview-user",
    email: "ritik@example.com",
  },
  profiles: [
    {
      id: "profile-codeforces",
      platform: "codeforces",
      handle: "tourist",
      status: "active",
      dataConfidence: "high",
      lastSyncedAt: "2026-05-07T13:30:00.000Z",
    },
    {
      id: "profile-leetcode",
      platform: "leetcode",
      handle: "not_connected",
      status: "pending",
      dataConfidence: "low",
      lastSyncedAt: null,
    },
  ],
  metrics: [
    {
      label: "Solved",
      value: "312",
      detail: "+18 in 30 days",
    },
    {
      label: "Current rating",
      value: "1542",
      detail: "Codeforces specialist",
    },
    {
      label: "Consistency",
      value: "71",
      detail: "4 active days this week",
    },
    {
      label: "Recommended band",
      value: "1400-1600",
      detail: "Target weak topics",
    },
  ],
  recentActivity: [
    {
      id: "submission-1",
      platform: "codeforces",
      title: "Interesting Array",
      verdict: "accepted",
      submittedAt: "2026-05-07T11:04:00.000Z",
      difficulty: "1500",
    },
    {
      id: "submission-2",
      platform: "codeforces",
      title: "Books",
      verdict: "wrong_answer",
      submittedAt: "2026-05-06T18:20:00.000Z",
      difficulty: "1400",
    },
    {
      id: "submission-3",
      platform: "leetcode",
      title: "Longest Consecutive Sequence",
      verdict: "accepted",
      submittedAt: "2026-05-05T16:42:00.000Z",
      difficulty: "Medium",
    },
  ],
  strongTopics: [
    {
      topic: "implementation",
      score: 84,
      reason: "High solve rate across recent attempts.",
    },
    {
      topic: "binary search",
      score: 78,
      reason: "Consistent accepted submissions at target rating.",
    },
  ],
  weakTopics: [
    {
      topic: "graphs",
      score: 41,
      reason: "Low acceptance and long gaps between practice.",
    },
    {
      topic: "dynamic programming",
      score: 46,
      reason: "Repeated wrong answers near the recommended band.",
    },
  ],
  todayPlan: {
    focusTopic: "graphs",
    reason: "Graph problems show the largest gap against nearby rating bands.",
    items: [
      {
        id: "plan-1",
        title: "Bertown roads",
        platform: "codeforces",
        difficulty: "1400 warmup",
        reason: "Bridge-finding refresher with manageable implementation.",
        completedAt: null,
      },
      {
        id: "plan-2",
        title: "Road Map",
        platform: "codeforces",
        difficulty: "1500 target",
        reason: "Shortest-path reasoning in the current target band.",
        completedAt: null,
      },
      {
        id: "plan-3",
        title: "Course Schedule II",
        platform: "leetcode",
        difficulty: "Medium stretch",
        reason: "Topological sorting practice outside Codeforces style.",
        completedAt: null,
      },
    ],
  },
};
