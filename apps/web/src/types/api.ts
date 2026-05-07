export type Platform = "codeforces" | "leetcode" | "codechef";

export type ConnectedProfile = {
  id: string;
  platform: Platform;
  handle: string;
  status: "pending" | "syncing" | "active" | "failed";
  dataConfidence: "high" | "medium" | "low";
  lastSyncedAt: string | null;
  lastError?: string | null;
};

export type CreateConnectedProfileRequest = {
  platform: Platform;
  handle: string;
};

export type UpdateConnectedProfileRequest = {
  handle?: string;
};

export type AuthUser = {
  id: string;
  email: string;
};

export type LoginRequest = {
  email: string;
  password: string;
};

export type RegisterRequest = {
  name: string;
  email: string;
  password: string;
};

export type AuthResponse = {
  user: AuthUser;
  accessToken: string;
};

export type PasswordResetRequest = {
  email: string;
};

export type DashboardMetric = {
  label: string;
  value: string;
  detail: string;
};

export type RecentActivity = {
  id: string;
  platform: Platform;
  title: string;
  verdict: "accepted" | "wrong_answer" | "time_limit" | "runtime_error";
  submittedAt: string;
  difficulty: string;
};

export type TopicSignal = {
  topic: string;
  score: number;
  reason: string;
};

export type DailyPlanItem = {
  id: string;
  title: string;
  platform: Platform;
  difficulty: string;
  reason: string;
  completedAt: string | null;
};

export type DailyPlan = {
  focusTopic: string;
  reason: string;
  items: DailyPlanItem[];
};

export type RatingPoint = {
  label: string;
  rating: number;
};

export type ActivityPoint = {
  label: string;
  solved: number;
  attempted: number;
};

export type PlatformSolved = {
  platform: Platform;
  solved: number;
};

export type TopicRadarPoint = {
  topic: string;
  score: number;
};

export type CoachInsight = {
  greeting: string;
  focusTopic: string;
  summary: string;
  action: string;
};

export type DashboardResponse = {
  user: AuthUser;
  profiles: ConnectedProfile[];
  metrics: DashboardMetric[];
  recentActivity: RecentActivity[];
  strongTopics: TopicSignal[];
  weakTopics: TopicSignal[];
  todayPlan: DailyPlan;
  ratingHistory: RatingPoint[];
  activityTrend: ActivityPoint[];
  platformSolved: PlatformSolved[];
  topicRadar: TopicRadarPoint[];
  coachInsight: CoachInsight;
};
