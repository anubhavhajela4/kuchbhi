export interface UserScores {
  userA: number;
  userB: number;
}

export interface CategoryScores {
  problemSolving: UserScores;
  contest: UserScores;
  consistency: UserScores;
  efficiency: UserScores;
  learningDepth: UserScores;
  growth: UserScores;
}

export interface MetricComparison {
  metricName: string;
  userAValue: number;
  userBValue: number;
  userAFormatted: string;
  userBFormatted: string;
  winner: 'A' | 'B' | 'Tie';
  pointsAwarded: number;
  explanation?: string;
}

export interface TotalScore {
  userA: number;
  userB: number;
  winner: 'A' | 'B' | 'Tie';
}

export interface AIInsight {
  title: string;
  insight: string;
  evidence: string;
  confidence: number;
}

export interface ComparisonResponse {
  userA: string;
  userB: string;
  platform: string;
  categoryScores: CategoryScores;
  metricComparisons: MetricComparison[];
  totalScore: TotalScore;
  aiInsights: AIInsight[];
  narrative?: string;
  winnerHighlights?: string;
}
