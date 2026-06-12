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

export type AuthUser = {
  id: string;
  email: string;
  username: string;
};

export type LoginRequest = {
  email: string;
  password: string;
};

export type RegisterRequest = {
  username: string;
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
  url: string;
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

export type StudyPlanItem = {
  id: string;
  title: string;
  platform: Platform;
  topic: string;
  difficulty: string;
  rating?: number | null;
  url: string;
  stage: "Warm-up" | "Core" | "Stretch" | string;
  teaches: string;
  reason: string;
  estimatedMinutes: number;
  completedAt: string | null;
};

export type StudyPlanVideo = {
  title: string;
  channel: string;
  url: string;
  reason: string;
};

export type TopicMicroLesson = {
  coreIdea: string;
  whenToUse: string;
  commonTrap: string;
  miniExample: string;
  checklist: string[];
};

export type StudyPlanRecentVariety = {
  windowSize: number;
  avoidedTopics: string[];
  topicMix: Array<{
    topic: string;
    count: number;
  }>;
  summary: string;
};

export type StudyPlanResponse = {
  generatedAt: string;
  date: string;
  focusTopic: string;
  focusSummary: string;
  microLesson: TopicMicroLesson;
  reason: string;
  keyPoints: string[];
  difficultyBand: string;
  dataConfidence: "high" | "medium" | "low" | string;
  recentVariety: StudyPlanRecentVariety;
  selectionLogic: string[];
  items: StudyPlanItem[];
  videos: StudyPlanVideo[];
  coachNotes: string[];
};

export type StudyPlanTopicResponse = {
  generatedAt: string;
  date: string;
  focusTopic: string;
  focusSummary: string;
  microLesson: TopicMicroLesson;
  reason: string;
  keyPoints: string[];
  difficultyBand: string;
  dataConfidence: "high" | "medium" | "low" | string;
  recentVariety: StudyPlanRecentVariety;
  coachNotes: string[];
  selectionLogic: string[];
};

export type StudyPlanQuestionsResponse = {
  generatedAt: string;
  date: string;
  focusTopic: string;
  difficultyBand: string;
  recentVariety: StudyPlanRecentVariety;
  selectionLogic: string[];
  items: StudyPlanItem[];
};

export type StudyPlanVideosResponse = {
  generatedAt: string;
  date: string;
  focusTopic: string;
  videos: StudyPlanVideo[];
};

export type StudyPlanCompletionResponse = {
  itemId: string;
  completed: boolean;
  completedAt: string | null;
};

export type StudyPlanHistoryItem = {
  id: string;
  title: string;
  platform: Platform;
  topic: string;
  stage: string;
  url: string;
  completed: boolean;
  completedAt: string | null;
};

export type StudyPlanHistoryDay = {
  date: string;
  focusTopic: string;
  completedCount: number;
  totalCount: number;
  items: StudyPlanHistoryItem[];
};

export type StudyPlanHistoryResponse = {
  days: StudyPlanHistoryDay[];
};

export type RatingPoint = {
  label: string;
  rating: number;
  ratedAt: string;
  contestName: string;
};

export type ActivityPoint = {
  label: string;
  solved: number;
  attempted: number;
};

export type PlatformSolved = {
  platform: Platform;
  solved: number;
  easySolved: number;
  mediumSolved: number;
  hardSolved: number;
  currentRating?: number | null;
  maxRating?: number | null;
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

export type DebugDuelVisibleTest = {
  name: string;
  input: string;
  expected: string;
};

export type DebugDuelOption = {
  id: string;
  text: string;
};

export type DebugDuelChallenge = {
  id: string;
  slug: string;
  title: string;
  statement: string;
  buggyCode: string;
  language: string;
  difficulty: number;
  tags: string[];
  questionKind: string;
  options: DebugDuelOption[];
  visibleTests: DebugDuelVisibleTest[];
  timeLimitMs: number;
  status: string;
  createdAt: string;
  updatedAt: string;
};

export type DebugDuelQueueEntry = {
  queueId: string;
  userId: string;
  rating: number;
  ratingBucket: string;
  language: string;
  status: string;
  enqueuedAt: string;
  expiresAt: string;
  estimatedWaitSeconds: number;
  matchedMatchId?: string;
  requeueAllowed: boolean;
};

export type DebugDuelAnswer = {
  id: string;
  matchId: string;
  questionId: string;
  roundNo: number;
  userId: string;
  selectedOptionId: string;
  correct: boolean;
  pointsAwarded: number;
  responseMs: number;
  answeredAt: string;
};

export type DebugDuelPlayer = {
  userId: string;
  username: string;
  rating: number;
  score: number;
  solved: boolean;
  solvedAt?: string | null;
  isComputer: boolean;
};

export type DebugDuelRound = {
  matchId: string;
  questionId: string;
  roundNo: number;
  question: DebugDuelChallenge;
  winnerUserId?: string | null;
  openedAt?: string | null;
  closedAt?: string | null;
  createdAt: string;
};

export type DebugDuelMatch = {
  id: string;
  challenge: DebugDuelChallenge;
  players: DebugDuelPlayer[];
  rounds: DebugDuelRound[];
  answers: DebugDuelAnswer[];
  status: string;
  phase: string;
  startedAt?: string | null;
  countdownStartedAt?: string | null;
  finishedAt?: string | null;
  timerSeconds: number;
  secondsRemaining: number;
  winnerUserId?: string | null;
  finishReason?: string | null;
  questionCount: number;
  currentRoundNo: number;
  createdAt: string;
  updatedAt: string;
};

export type DebugDuelMatchSnapshot = {
  match: DebugDuelMatch;
  challenge: DebugDuelChallenge;
  players: DebugDuelPlayer[];
  rounds: DebugDuelRound[];
  currentRound?: DebugDuelRound | null;
  answers: DebugDuelAnswer[];
  scores: Record<string, number>;
  secondsLeft: number;
  phase: string;
  visibleScore: number;
  hiddenScore: number;
};

export type DebugDuelJoinResponse = {
  queued?: DebugDuelQueueEntry | null;
  match?: DebugDuelMatchSnapshot | null;
};

export type DebugDuelSubmitResponse = {
  answer: DebugDuelAnswer;
  match: DebugDuelMatchSnapshot;
};

export type DebugDuelLeaderboardEntry = {
  userId: string;
  username: string;
  rating: number;
  wins: number;
  losses: number;
  matches: number;
  provisional: boolean;
};

export type DebugDuelStateResponse = {
  event: {
    type: string;
    matchId?: string;
    eventId: string;
    ts: string;
    data?: unknown;
  } | null;
  queue: DebugDuelQueueEntry | null;
  match: DebugDuelMatchSnapshot | null;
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
  ratingHistoryByPlatform: Partial<Record<Platform, RatingPoint[]>>;
  activityTrend: ActivityPoint[];
  platformSolved: PlatformSolved[];
  topicRadar: TopicRadarPoint[];
  coachInsight: CoachInsight;
};

export type SyncQueueResponse = {
  jobId: string;
  connectedProfileId: string;
  platform: Platform;
  status: ConnectedProfile["status"];
  message: string;
};

export type SyncJob = {
  id: string;
  connectedProfileId: string;
  userId: string;
  platform: Platform;
  handle: string;
  status: ConnectedProfile["status"];
  startedAt?: string;
  finishedAt?: string;
  error?: string;
  createdAt: string;
};

export type ProfileAnalysisResponse = {
  generatedAt: string;
  mode: "all" | Platform;
  focus: string;
  coverage: AnalysisCoverage;
  overview: AnalysisOverview;
  platformBreakdown: PlatformAnalysis[];
  topicAnalysis: AnalysisTopicAnalysis;
  difficultyAnalysis: DifficultyAnalysis;
  consistency: ConsistencyAnalysis;
  ratingAnalysis: RatingAnalysis;
  velocity: VelocityAnalysis;
  growth: GrowthAnalysis;
  modeFocus: ModeFocusAnalysis;
  benchmark: BenchmarkAnalysis;
  evidence: EvidenceAnalysis;
  splitComparison: SplitComparison;
  questionQuality: QuestionQualityAnalysis;
  profileNarrative: ProfileNarrative;
  flexCard: FlexCard;
  skillScores: SkillScore[];
  recommendations: AnalysisRecommendation[];
  aiInsights: AIInsight[];
};

export type AnalysisCoverage = {
  connectedPlatforms: string[];
  includedPlatforms: string[];
  missingData: string[];
  dataConfidence: "high" | "medium" | "low";
};

export type AnalysisOverview = {
  totalSolved: number;
  totalSubmissions30: number;
  accepted30: number;
  acceptanceRate30: number;
  solveVelocity30: number;
  submissionVelocity: number;
  activeDays30: number;
  strongTopicCount: number;
  weakTopicCount: number;
  recommendedBand: string;
};

export type PlatformAnalysis = {
  platform: Platform;
  handle: string;
  status: ConnectedProfile["status"];
  dataConfidence: ConnectedProfile["dataConfidence"];
  lastSyncedAt: string | null;
  totalSolved: number;
  easySolved: number;
  mediumSolved: number;
  hardSolved: number;
  accepted30: number;
  submissions30: number;
  activeDays30: number;
  acceptanceRate30: number;
  acceptedPerActiveDay: number;
  submissionsPerActiveDay: number;
  mediumHardShare: number;
  topicDiversity: number;
  currentRating?: number | null;
  maxRating?: number | null;
  ratingChange90: number;
  avatarUrl: string;
  topTopics: TopicScore[];
  difficultyMix: Record<string, number>;
  dataNotes: string[];
};

export type TopicScore = {
  name: string;
  solved: number;
};

export type AnalysisTopicAnalysis = {
  strong: TopicSignalDetail[];
  weak: TopicSignalDetail[];
  gaps: TopicSignalDetail[];
};

export type TopicSignalDetail = {
  topic: string;
  score: number;
  solved: number;
  expectedSolved: number;
  coveragePercent: number;
  status: string;
  importance: string;
  platforms: string[];
  reason: string;
};

export type VelocityAnalysis = {
  score: number;
  label: string;
  acceptedPerActiveDay30: number;
  submissionsPerActiveDay: number;
  activeDayRate30: number;
  reason: string;
};

export type GrowthAnalysis = {
  score: number;
  label: string;
  ratingChange90: number;
  currentRating?: number | null;
  maxRating?: number | null;
  reason: string;
};

export type SkillScore = {
  name: string;
  score: number;
  value: string;
  detail: string;
};

export type ModeFocusAnalysis = {
  mode: "all" | Platform | string;
  score: number;
  stats: ModeFocusStat[];
  weights: ModeFocusWeight[];
  checklist: ModeFocusChecklistItem[];
};

export type ModeFocusStat = {
  id: string;
  value: string;
  number: number;
  context: string;
};

export type ModeFocusWeight = {
  id: string;
  weight: number;
  context: string;
};

export type ModeFocusChecklistItem = {
  id: string;
  label: string;
  solved: number;
  expected: number;
  state: string;
  weight: number;
};

export type DifficultyAnalysis = {
  easySolved: number;
  mediumSolved: number;
  hardSolved: number;
  unknownSolved: number;
  recommendedBand: string;
  reason: string;
};

export type ConsistencyAnalysis = {
  score: number;
  activeDays30: number;
  accepted30: number;
  currentStreakDays: number;
  label: string;
  reason: string;
};

export type RatingAnalysis = {
  primaryPlatform: string;
  currentRating?: number | null;
  maxRating?: number | null;
  change90Days: number;
  momentum: string;
  byPlatform: PlatformRatingSignal[];
};

export type PlatformRatingSignal = {
  platform: Platform;
  currentRating?: number | null;
  maxRating?: number | null;
  change90Days: number;
  contestCount: number;
};

export type BenchmarkAnalysis = {
  mode: "all" | Platform;
  levelLabel: string;
  basis: string;
  explanation: string;
  coreCoverage: number;
  topics: TopicBenchmark[];
};

export type TopicBenchmark = {
  topic: string;
  expectedSolved: number;
  actualSolved: number;
  coveragePercent: number;
  status: string;
  importance: string;
  reason: string;
};

export type EvidenceAnalysis = {
  focusTopic: string;
  items: TopicEvidence[];
};

export type TopicEvidence = {
  topic: string;
  expectedSolved: number;
  actualSolved: number;
  coveragePercent: number;
  status: string;
  reason: string;
  recentProblems: EvidenceProblem[];
};

export type EvidenceProblem = {
  platform: Platform;
  title: string;
  verdict: string;
  difficulty: string;
  rating?: number | null;
  submittedAt: string;
  url: string;
  tags: string[];
};

export type SplitComparison = {
  leetcode: PlatformFocusComparison;
  codeforces: PlatformFocusComparison;
  overlap: SplitOverlap[];
};

export type PlatformFocusComparison = {
  available: boolean;
  summary: string;
  strengths: string[];
  weaknesses: string[];
};

export type SplitOverlap = {
  topic: string;
  leetcodeSolved: number;
  codeforcesSolved: number;
  signal: string;
};

export type QuestionQualityAnalysis = {
  label: string;
  score: number;
  summary: string;
  items: QuestionQualityItem[];
};

export type QuestionQualityItem = {
  platform: Platform;
  title: string;
  verdict: string;
  difficulty: string;
  rating?: number | null;
  submittedAt: string;
  quality: string;
  reason: string;
  url: string;
  tags: string[];
};

export type ProfileNarrative = {
  strengths: ProfileNarrativeItem[];
  weaknesses: ProfileNarrativeItem[];
  behaviorPatterns: ProfileNarrativeItem[];
  source: "deterministic" | "ai" | string;
};

export type ProfileNarrativeItem = {
  title: string;
  detail: string;
  evidence: string;
  confidence: number;
};

export type FlexCard = {
  title: string;
  trait: string;
  tagline: string;
  handle: string;
  primaryPlatform: string;
  photoUrl: string;
  photoSource: string;
  photoAlt: string;
  accentColor: string;
  overallScore: number;
  formScore: number;
  formLabel: string;
  rankLabel: string;
  metrics: FlexCardMetric[];
  badges: string[];
  signatureStats: FlexCardStat[];
  source: "deterministic" | "ai-polished" | string;
};

export type FlexCardResponse = {
  generatedAt: string;
  card: FlexCard;
};

export type FlexCardMetric = {
  name: string;
  score: number;
  label: string;
  detail: string;
};

export type FlexCardStat = {
  label: string;
  value: string;
};

export type AnalysisRecommendation = {
  id: string;
  priority: "high" | "medium" | "low";
  title: string;
  reason: string;
  actions: string[];
  confidence: number;
};

export type AIInsight = {
  title: string;
  insight: string;
  evidence: string;
  confidence: number;
};
