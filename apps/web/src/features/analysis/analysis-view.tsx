"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import {
  ArrowLeft,
  BarChart3,
  Brain,
  CheckCircle2,
  ClipboardList,
  Gauge,
  GitCompare,
  LineChart,
  SearchCheck,
  ShieldCheck,
  Target,
} from "lucide-react";

import { KineticLoader } from "@/components/kinetic-loader";
import { platformColors, platformLabels } from "@/features/dashboard/constants";
import { apiGet } from "@/lib/api";
import type {
  AnalysisRecommendation,
  BenchmarkAnalysis,
  EvidenceAnalysis,
  PlatformAnalysis,
  ProfileAnalysisResponse,
  QuestionQualityAnalysis,
  SkillScore,
  SplitComparison,
  TopicSignalDetail,
  WeaknessTrend,
} from "@/types/api";

type AnalysisMode = "all" | "leetcode" | "codeforces";

const analysisModes: Array<{ value: AnalysisMode; label: string; detail: string }> = [
  { value: "all", label: "Aggregate", detail: "All synced platforms" },
  { value: "leetcode", label: "LeetCode", detail: "DSA focused" },
  { value: "codeforces", label: "Codeforces", detail: "CP focused" },
];

export function AnalysisView() {
  const [mode, setMode] = useState<AnalysisMode>("all");
  const [analysis, setAnalysis] = useState<ProfileAnalysisResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function loadAnalysis() {
      try {
        setLoading(true);
        setError(null);
        const path = mode === "all" ? "/analysis/profile" : `/analysis/profile?platform=${mode}`;
        const response = await apiGet<ProfileAnalysisResponse>(path);
        setAnalysis(response);
      } catch (err) {
        const message = err instanceof Error ? err.message : "Failed to load analysis";
        setError(message);
      } finally {
        setLoading(false);
      }
    }

    void loadAnalysis();
  }, [mode]);

  const totalDifficulty = useMemo(() => {
    if (!analysis) return 0;
    return (
      analysis.difficultyAnalysis.easySolved +
      analysis.difficultyAnalysis.mediumSolved +
      analysis.difficultyAnalysis.hardSolved +
      analysis.difficultyAnalysis.unknownSolved
    );
  }, [analysis]);

  if (loading) {
    return <KineticLoader />;
  }

  if (error || !analysis) {
    return (
      <main className="min-h-screen bg-background px-6 py-8 text-foreground">
        <div className="mx-auto max-w-5xl rounded-xl border border-red-400/20 bg-red-500/5 p-6">
          <p className="font-mono text-xs uppercase text-red-300">analysis failed</p>
          <h1 className="mt-3 text-3xl font-semibold">Unable to load profile analysis</h1>
          <p className="mt-3 text-sm text-muted-foreground">{error}</p>
          <Link className="mt-5 inline-flex text-sm text-primary" href="/dashboard">
            Back to dashboard
          </Link>
        </div>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-background text-foreground">
      <section className="border-b border-white/10 bg-[linear-gradient(135deg,rgba(47,217,244,0.16),rgba(5,5,5,0.96)_38%,rgba(221,183,255,0.12))] px-5 py-5">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4">
          <div>
            <Link
              className="inline-flex items-center gap-2 text-sm text-muted-foreground transition hover:text-primary"
              href="/dashboard"
            >
              <ArrowLeft className="h-4 w-4" aria-hidden="true" />
              Dashboard
            </Link>
            <p className="mt-5 font-mono text-[11px] uppercase tracking-[0.24em] text-tertiary">
              deterministic profile analysis
            </p>
            <h1 className="mt-3 text-4xl font-semibold tracking-tight md:text-5xl">
              Training signal report
            </h1>
            <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground">
              {analysis.focus}
            </p>
            <ModeTabs mode={mode} onChange={setMode} />
          </div>
          <HeroSignalPanel analysis={analysis} />
        </div>
      </section>

      <section className="mx-auto grid max-w-7xl gap-6 px-5 py-6">
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <MetricCard tone="cyan" label="Solved" value={analysis.overview.totalSolved} detail={mode === "all" ? "Across synced profiles" : `${analysisModes.find((item) => item.value === mode)?.label} only`} />
          <MetricCard tone="green" label="30-day AC" value={analysis.overview.accepted30} detail={`${analysis.overview.acceptanceRate30}% acceptance`} />
          <MetricCard tone="violet" label="Active days" value={analysis.overview.activeDays30} detail="Unique active dates in the last 30 days" />
          <MetricCard tone="amber" label="Speed" value={`${analysis.overview.solveVelocity30}/day`} detail={`${analysis.overview.submissionVelocity} submissions/day`} />
        </div>

        <div className="grid gap-6 xl:grid-cols-[1fr_0.95fr]">
          <BenchmarkPanel benchmark={analysis.benchmark} />
          <OpportunityPanel analysis={analysis} />
        </div>

        <div className="grid gap-6 xl:grid-cols-[0.95fr_1.05fr]">
          <div className="glass-panel rounded-xl p-5">
            <SectionHeader
              icon={Gauge}
              eyebrow="contest readiness"
              title={analysis.consistency.label}
            />
            <div className="mt-6 grid gap-5 md:grid-cols-[180px_1fr]">
              <ScoreRing score={analysis.consistency.score} />
              <div className="space-y-4">
                <p className="text-sm leading-6 text-muted-foreground">
                  {analysis.consistency.reason}
                </p>
                <div className="grid grid-cols-3 gap-3 text-sm">
                  <SmallStat label="Streak" value={analysis.consistency.currentStreakDays} />
                  <SmallStat label="Accepted" value={analysis.consistency.accepted30} />
                  <SmallStat label="Score" value={analysis.consistency.score} />
                </div>
              </div>
            </div>
          </div>

          <div className="glass-panel rounded-xl p-5">
            <SectionHeader icon={BarChart3} eyebrow="difficulty mix" title="Practice distribution" />
            <div className="mt-6 space-y-4">
              <DifficultySegment
                label="Easy"
                value={analysis.difficultyAnalysis.easySolved}
                total={totalDifficulty}
                color="#2fd9f4"
              />
              <DifficultySegment
                label="Medium"
                value={analysis.difficultyAnalysis.mediumSolved}
                total={totalDifficulty}
                color="#adc6ff"
              />
              <DifficultySegment
                label="Hard"
                value={analysis.difficultyAnalysis.hardSolved}
                total={totalDifficulty}
                color="#ddb7ff"
              />
            </div>
            <p className="mt-5 text-sm leading-6 text-muted-foreground">
              {analysis.difficultyAnalysis.reason}
            </p>
          </div>
        </div>

        <div className="grid gap-6 xl:grid-cols-[0.85fr_1.15fr]">
          <div className="glass-panel rounded-xl p-5">
            <SectionHeader icon={LineChart} eyebrow="growth and speed" title={analysis.growth.label} />
            <div className="mt-5 grid gap-3 sm:grid-cols-2">
              <SmallStat label="Growth score" value={analysis.growth.score} />
              <SmallStat label="Rating 90d" value={analysis.growth.ratingChange90} />
              <SmallStat label="Velocity" value={analysis.velocity.score} />
              <SmallStat label="Active rate" value={Math.round(analysis.velocity.activeDayRate30)} />
            </div>
            <p className="mt-4 text-sm leading-6 text-muted-foreground">{analysis.growth.reason}</p>
            <p className="mt-2 text-sm leading-6 text-muted-foreground">{analysis.velocity.reason}</p>
          </div>

          <div className="glass-panel rounded-xl p-5">
            <SectionHeader icon={Gauge} eyebrow="skill scores" title="Deterministic scoring" />
            <SkillScoreGrid scores={analysis.skillScores} />
          </div>
        </div>

        <div className="grid gap-6 xl:grid-cols-3">
          <TopicPanel title="Strengths" topics={analysis.topicAnalysis.strong} tone="strong" />
          <TopicPanel title="Weak signals" topics={analysis.topicAnalysis.weak} tone="weak" />
          <TopicPanel title="Core gaps" topics={analysis.topicAnalysis.gaps} tone="gap" />
        </div>

        <div className="grid gap-6 xl:grid-cols-[1fr_0.9fr]">
          <EvidencePanel evidence={analysis.evidence} />
          <QuestionQualityPanel quality={analysis.questionQuality} />
        </div>

        <div className="grid gap-6 xl:grid-cols-[0.9fr_1fr]">
          <SplitComparisonPanel comparison={analysis.splitComparison} />
          <WeaknessTrendPanel trend={analysis.weaknessTrend} />
        </div>

        <div className="grid gap-6 xl:grid-cols-[1fr_0.9fr]">
          <div className="glass-panel rounded-xl p-5">
            <SectionHeader icon={Target} eyebrow="recommendations" title="Next actions" />
            <div className="mt-5 grid gap-3">
              {analysis.recommendations.map((recommendation) => (
                <RecommendationCard key={recommendation.id} recommendation={recommendation} />
              ))}
            </div>
          </div>

          <div className="glass-panel rounded-xl p-5">
            <SectionHeader icon={Brain} eyebrow="ai insight layer" title="Coach readout" />
            <div className="mt-5 space-y-3">
              {analysis.aiInsights.map((insight) => (
                <div className="rounded-lg border border-white/10 bg-black/25 p-4" key={insight.title}>
                  <div className="flex items-center justify-between gap-3">
                    <h3 className="text-sm font-semibold">{insight.title}</h3>
                    <span className="font-mono text-[11px] text-primary">{insight.confidence}%</span>
                  </div>
                  <p className="mt-2 text-sm leading-6 text-muted-foreground">{insight.insight}</p>
                  <p className="mt-3 border-l border-primary/40 pl-3 text-xs leading-5 text-muted-foreground">
                    {insight.evidence}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="glass-panel rounded-xl p-5">
          <SectionHeader icon={LineChart} eyebrow="platform breakdown" title="Synced evidence" />
          <div className="mt-5 grid gap-4 lg:grid-cols-3">
            {analysis.platformBreakdown.map((platform) => (
              <PlatformCard key={platform.platform} platform={platform} />
            ))}
          </div>
          {analysis.coverage.missingData.length ? (
            <div className="mt-5 rounded-lg border border-yellow-300/15 bg-yellow-300/[0.04] p-4">
              <p className="font-mono text-[11px] uppercase text-yellow-200">missing data</p>
              <ul className="mt-2 space-y-1 text-sm text-muted-foreground">
                {analysis.coverage.missingData.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            </div>
          ) : null}
        </div>
      </section>
    </main>
  );
}

function ModeTabs({
  mode,
  onChange,
}: {
  mode: AnalysisMode;
  onChange: (mode: AnalysisMode) => void;
}) {
  return (
    <div className="mt-6 flex flex-wrap gap-2 rounded-xl border border-white/10 bg-black/25 p-2">
      {analysisModes.map((item) => (
        <button
          className={`rounded-lg px-4 py-3 text-left transition ${
            mode === item.value
              ? "bg-primary text-primary-foreground shadow-glow"
              : "bg-white/[0.03] text-muted-foreground hover:bg-white/[0.06] hover:text-foreground"
          }`}
          key={item.value}
          onClick={() => onChange(item.value)}
          type="button"
        >
          <span className="block text-sm font-semibold">{item.label}</span>
          <span className="mt-1 block font-mono text-[10px] uppercase opacity-75">
            {item.detail}
          </span>
        </button>
      ))}
    </div>
  );
}

function HeroSignalPanel({ analysis }: { analysis: ProfileAnalysisResponse }) {
  const primaryRating = analysis.ratingAnalysis.currentRating ?? "Unrated";
  const coverage = Math.round(analysis.benchmark.coreCoverage);
  const confidenceColor =
    analysis.coverage.dataConfidence === "high"
      ? "#64f4ac"
      : analysis.coverage.dataConfidence === "medium"
        ? "#ffb454"
        : "#ff6b6b";

  return (
    <div className="w-full max-w-md overflow-hidden rounded-xl border border-white/10 bg-black/35 shadow-glow">
      <div className="grid grid-cols-3 border-b border-white/10">
        <HeroSignal label="coverage" value={`${coverage}%`} color="#2fd9f4" />
        <HeroSignal label="rating" value={primaryRating} color="#ddb7ff" />
        <HeroSignal label="band" value={analysis.difficultyAnalysis.recommendedBand} color="#ffb454" />
      </div>
      <div className="flex items-center justify-between gap-3 px-4 py-3">
        <div>
          <p className="font-mono text-[10px] uppercase text-muted-foreground">data confidence</p>
          <p className="mt-1 text-sm font-semibold capitalize" style={{ color: confidenceColor }}>
            {analysis.coverage.dataConfidence}
          </p>
        </div>
        <div className="flex gap-1.5">
          {analysis.coverage.includedPlatforms.map((platform) => (
            <span
              className="h-2.5 w-8 rounded-full"
              key={platform}
              style={{ backgroundColor: platformColorFor(platform) }}
            />
          ))}
        </div>
      </div>
    </div>
  );
}

function platformColorFor(platform: string) {
  return platformColors[platform as keyof typeof platformColors] ?? "#c8d3ff";
}

function HeroSignal({
  label,
  value,
  color,
}: {
  label: string;
  value: number | string;
  color: string;
}) {
  return (
    <div className="min-h-24 border-r border-white/10 p-4 last:border-r-0">
      <p className="font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-3 text-2xl font-semibold leading-none" style={{ color }}>
        {value}
      </p>
    </div>
  );
}

function MetricCard({
  label,
  value,
  detail,
  tone,
}: {
  label: string;
  value: number | string;
  detail: string;
  tone: "cyan" | "green" | "violet" | "amber";
}) {
  const colors = {
    cyan: "#2fd9f4",
    green: "#64f4ac",
    violet: "#ddb7ff",
    amber: "#ffb454",
  };
  const color = colors[tone];

  return (
    <div
      className="relative min-h-32 overflow-hidden rounded-xl border border-white/10 bg-black/30 p-4"
      style={{ boxShadow: `inset 0 3px 0 ${color}` }}
    >
      <div
        className="absolute right-0 top-0 h-full w-1.5"
        style={{ backgroundColor: color }}
      />
      <p className="font-mono text-[11px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-3 text-3xl font-semibold" style={{ color }}>
        {value}
      </p>
      <p className="mt-2 text-sm text-muted-foreground">{detail}</p>
    </div>
  );
}

function SkillScoreGrid({ scores }: { scores: SkillScore[] }) {
  return (
    <div className="mt-5 grid gap-3 sm:grid-cols-2">
      {scores.map((score) => (
        <div className="rounded-lg border border-white/10 bg-black/25 p-4" key={score.name}>
          <div className="flex items-start justify-between gap-3">
            <div>
              <p className="text-sm font-semibold">{score.name}</p>
              <p className="mt-1 text-xs leading-5 text-muted-foreground">{score.detail}</p>
            </div>
            <span className="font-mono text-xl font-semibold text-primary">{score.score}</span>
          </div>
          <div className="mt-3 h-2 overflow-hidden rounded-full bg-white/10">
            <div
              className="h-full rounded-full bg-primary"
              style={{ width: `${Math.max(4, score.score)}%` }}
            />
          </div>
          <p className="mt-2 font-mono text-[11px] uppercase text-muted-foreground">{score.value}</p>
        </div>
      ))}
    </div>
  );
}

function SectionHeader({
  icon: Icon,
  eyebrow,
  title,
}: {
  icon: typeof BarChart3;
  eyebrow: string;
  title: string;
}) {
  return (
    <div className="flex items-start gap-3">
      <div className="flex h-9 w-9 items-center justify-center rounded-md border border-primary/20 bg-primary/10 text-primary">
        <Icon className="h-4 w-4" aria-hidden="true" />
      </div>
      <div>
        <p className="font-mono text-[11px] uppercase text-tertiary">{eyebrow}</p>
        <h2 className="mt-1 text-xl font-semibold">{title}</h2>
      </div>
    </div>
  );
}

function ScoreRing({ score }: { score: number }) {
  return (
    <div
      className="mx-auto flex h-40 w-40 items-center justify-center rounded-full"
      style={{
        background: `conic-gradient(#2fd9f4 ${score * 3.6}deg, rgba(255,255,255,0.08) 0deg)`,
      }}
    >
      <div className="flex h-32 w-32 flex-col items-center justify-center rounded-full bg-background">
        <span className="text-4xl font-semibold">{score}</span>
        <span className="font-mono text-[10px] uppercase text-muted-foreground">score</span>
      </div>
    </div>
  );
}

function SmallStat({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/25 p-3">
      <p className="font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-2 text-xl font-semibold">{value}</p>
    </div>
  );
}

function DifficultySegment({
  label,
  value,
  total,
  color,
}: {
  label: string;
  value: number;
  total: number;
  color: string;
}) {
  const width = total > 0 ? Math.max(5, Math.round((value / total) * 100)) : 0;

  return (
    <div>
      <div className="flex items-center justify-between text-sm">
        <span>{label}</span>
        <span className="font-mono text-muted-foreground">{value}</span>
      </div>
      <div className="mt-2 h-2 overflow-hidden rounded-full bg-white/10">
        <div className="h-full rounded-full" style={{ width: `${width}%`, backgroundColor: color }} />
      </div>
    </div>
  );
}

function OpportunityPanel({ analysis }: { analysis: ProfileAnalysisResponse }) {
  const focus = analysis.topicAnalysis.gaps[0] ?? analysis.topicAnalysis.weak[0] ?? analysis.topicAnalysis.strong[0];
  const ratingLabel =
    analysis.ratingAnalysis.currentRating == null
      ? "Unrated"
      : `${analysis.ratingAnalysis.currentRating} ${analysis.ratingAnalysis.momentum}`;

  return (
    <div className="overflow-hidden rounded-xl border border-white/10 bg-[linear-gradient(180deg,rgba(255,180,84,0.12),rgba(5,5,5,0.28))]">
      <div className="border-b border-white/10 p-5">
        <SectionHeader icon={Target} eyebrow="priority readout" title={focus?.topic ?? "Sync more evidence"} />
        <p className="mt-4 text-sm leading-6 text-muted-foreground">
          {focus?.reason ?? "No dominant topic signal is available yet. Sync platform data before deciding the next training target."}
        </p>
      </div>

      <div className="grid gap-0 sm:grid-cols-3">
        <OpportunityStat label="target band" value={analysis.difficultyAnalysis.recommendedBand} color="#ffb454" />
        <OpportunityStat label="rating" value={ratingLabel} color="#ddb7ff" />
        <OpportunityStat label="velocity" value={analysis.velocity.label} color="#64f4ac" />
      </div>

      <div className="border-t border-white/10 p-5">
        <p className="font-mono text-[11px] uppercase text-tertiary">top actions</p>
        <div className="mt-3 grid gap-2">
          {analysis.recommendations.slice(0, 3).map((recommendation) => (
            <div
              className="grid gap-3 rounded-md border border-white/10 bg-black/25 px-3 py-2 sm:grid-cols-[88px_1fr]"
              key={recommendation.id}
            >
              <span className="font-mono text-[10px] uppercase text-primary">{recommendation.priority}</span>
              <span className="text-sm font-medium">{recommendation.title}</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

function OpportunityStat({
  label,
  value,
  color,
}: {
  label: string;
  value: number | string;
  color: string;
}) {
  return (
    <div className="min-h-28 border-b border-white/10 p-4 sm:border-b-0 sm:border-r sm:last:border-r-0">
      <p className="font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-3 text-lg font-semibold leading-tight" style={{ color }}>
        {value}
      </p>
    </div>
  );
}

function TopicPanel({
  title,
  topics,
  tone,
}: {
  title: string;
  topics: TopicSignalDetail[];
  tone: "strong" | "weak" | "gap";
}) {
  const color = tone === "strong" ? "#2fd9f4" : tone === "weak" ? "#ddb7ff" : "#f5a623";

  return (
    <div className="glass-panel rounded-xl p-5">
      <p className="font-mono text-[11px] uppercase text-tertiary">{title}</p>
      <div className="mt-5 space-y-4">
        {topics.length ? (
          topics.map((topic) => (
            <div key={topic.topic}>
              <div className="flex items-center justify-between gap-3">
                <p className="text-sm font-semibold">{topic.topic}</p>
                <p className="font-mono text-[11px] text-muted-foreground">{topic.solved} solved</p>
              </div>
              <div className="mt-2 h-2 rounded-full bg-white/10">
                <div
                  className="h-full rounded-full"
                  style={{ width: `${Math.max(8, topic.score)}%`, backgroundColor: color }}
                />
              </div>
              <p className="mt-2 text-xs leading-5 text-muted-foreground">{topic.reason}</p>
            </div>
          ))
        ) : (
          <p className="text-sm text-muted-foreground">Sync more profile data to populate this section.</p>
        )}
      </div>
    </div>
  );
}

function BenchmarkPanel({ benchmark }: { benchmark?: BenchmarkAnalysis | null }) {
  const safeBenchmark = benchmark ?? {
    mode: "all" as const,
    levelLabel: "Benchmark unavailable",
    basis: "The API response did not include benchmark data.",
    explanation: "Restart the backend after pulling the latest analysis changes to populate this section.",
    coreCoverage: 0,
    topics: [],
  };
  const visibleTopics = safeBenchmark.topics.slice(0, 7);

  return (
    <div className="glass-panel rounded-xl p-5">
      <SectionHeader icon={ShieldCheck} eyebrow="level benchmark" title={safeBenchmark.levelLabel} />
      <div className="mt-5 grid gap-4 lg:grid-cols-[170px_1fr]">
        <div className="rounded-lg border border-white/10 bg-black/25 p-4">
          <p className="font-mono text-[10px] uppercase text-muted-foreground">core coverage</p>
          <p className="mt-3 text-4xl font-semibold">{Math.round(safeBenchmark.coreCoverage)}%</p>
          <p className="mt-3 text-xs leading-5 text-muted-foreground">{safeBenchmark.basis}</p>
        </div>
        <div className="space-y-3">
          <p className="text-sm leading-6 text-muted-foreground">{safeBenchmark.explanation}</p>
          {visibleTopics.length ? (
            visibleTopics.map((topic) => (
              <div className="rounded-lg border border-white/10 bg-black/25 p-3" key={topic.topic}>
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <p className="text-sm font-semibold">{topic.topic}</p>
                    <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
                      {topic.importance} · {topic.actualSolved}/{topic.expectedSolved} expected
                    </p>
                  </div>
                  <span className={`rounded-full px-2 py-1 font-mono text-[10px] uppercase ${statusPillClass(topic.status)}`}>
                    {statusLabel(topic.status)}
                  </span>
                </div>
                <div className="mt-3 h-2 rounded-full bg-white/10">
                  <div
                    className="h-full rounded-full bg-primary"
                    style={{ width: `${Math.min(100, Math.max(4, topic.coveragePercent))}%` }}
                  />
                </div>
              </div>
            ))
          ) : (
            <p className="rounded-lg border border-white/10 bg-black/25 p-4 text-sm text-muted-foreground">
              Sync LeetCode or Codeforces data to generate a level-based benchmark.
            </p>
          )}
        </div>
      </div>
    </div>
  );
}

function EvidencePanel({ evidence }: { evidence?: EvidenceAnalysis | null }) {
  const safeEvidence = evidence ?? { focusTopic: "", items: [] };

  return (
    <div className="glass-panel rounded-xl p-5">
      <SectionHeader icon={SearchCheck} eyebrow="evidence drilldown" title={safeEvidence.focusTopic || "Topic evidence"} />
      <div className="mt-5 grid gap-4">
        {safeEvidence.items.length ? (
          safeEvidence.items.map((item) => (
            <div className="rounded-lg border border-white/10 bg-black/25 p-4" key={item.topic}>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h3 className="text-sm font-semibold">{item.topic}</h3>
                  <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
                    {item.actualSolved}/{item.expectedSolved} solved · {Math.round(item.coveragePercent)}% coverage
                  </p>
                </div>
                <span className={`rounded-full px-2 py-1 font-mono text-[10px] uppercase ${statusPillClass(item.status)}`}>
                  {statusLabel(item.status)}
                </span>
              </div>
              <p className="mt-3 text-xs leading-5 text-muted-foreground">{item.reason}</p>
              <div className="mt-3 grid gap-2">
                {item.recentProblems.length ? (
                  item.recentProblems.map((problem) => (
                    <a
                      className="rounded-md border border-white/10 bg-white/[0.03] p-3 transition hover:border-primary/30"
                      href={problem.url || "#"}
                      key={`${item.topic}-${problem.platform}-${problem.title}-${problem.submittedAt}`}
                      rel="noreferrer"
                      target="_blank"
                    >
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <p className="text-sm font-medium">{problem.title}</p>
                        <span className="font-mono text-[10px] uppercase text-muted-foreground">
                          {platformLabels[problem.platform]} · {problem.difficulty}
                        </span>
                      </div>
                      <p className="mt-1 text-xs text-muted-foreground">
                        {problem.verdict} · {formatShortDate(problem.submittedAt)}
                      </p>
                    </a>
                  ))
                ) : (
                  <p className="rounded-md border border-white/10 bg-white/[0.03] p-3 text-xs text-muted-foreground">
                    No recent tagged submission for this topic. Use the benchmark count as the evidence source.
                  </p>
                )}
              </div>
            </div>
          ))
        ) : (
          <p className="rounded-lg border border-white/10 bg-black/25 p-4 text-sm text-muted-foreground">
            No weak benchmark topic is available yet. Sync more submissions to populate drilldowns.
          </p>
        )}
      </div>
    </div>
  );
}

function QuestionQualityPanel({ quality }: { quality?: QuestionQualityAnalysis | null }) {
  const safeQuality = quality ?? {
    label: "Question quality unavailable",
    score: 0,
    summary: "The API response did not include recent-question quality data.",
    items: [],
  };

  return (
    <div className="glass-panel rounded-xl p-5">
      <SectionHeader icon={ClipboardList} eyebrow="last questions" title={safeQuality.label} />
      <div className="mt-5 rounded-lg border border-white/10 bg-black/25 p-4">
        <div className="flex items-end justify-between gap-4">
          <div>
            <p className="font-mono text-[10px] uppercase text-muted-foreground">quality score</p>
            <p className="mt-2 text-4xl font-semibold">{safeQuality.score}</p>
          </div>
          <p className="max-w-sm text-right text-sm leading-6 text-muted-foreground">{safeQuality.summary}</p>
        </div>
      </div>
      <div className="mt-4 max-h-[520px] space-y-3 overflow-auto pr-1">
        {safeQuality.items.length ? (
          safeQuality.items.map((item) => (
            <div className="rounded-lg border border-white/10 bg-black/25 p-4" key={`${item.platform}-${item.title}-${item.submittedAt}`}>
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <p className="text-sm font-semibold">{item.title}</p>
                  <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
                    {platformLabels[item.platform]} · {item.difficulty} · {formatShortDate(item.submittedAt)}
                  </p>
                </div>
                <span className={`rounded-full px-2 py-1 font-mono text-[10px] uppercase ${qualityPillClass(item.quality)}`}>
                  {item.quality}
                </span>
              </div>
              <p className="mt-3 text-xs leading-5 text-muted-foreground">{item.reason}</p>
              {item.tags.length ? (
                <div className="mt-3 flex flex-wrap gap-2">
                  {item.tags.slice(0, 4).map((tag) => (
                    <span className="rounded-full bg-white/[0.04] px-2 py-1 text-[11px] text-muted-foreground" key={tag}>
                      {tag}
                    </span>
                  ))}
                </div>
              ) : null}
            </div>
          ))
        ) : (
          <p className="rounded-lg border border-white/10 bg-black/25 p-4 text-sm text-muted-foreground">
            Recent submissions are not available yet.
          </p>
        )}
      </div>
    </div>
  );
}

function SplitComparisonPanel({ comparison }: { comparison?: SplitComparison | null }) {
  const emptyPlatform = {
    available: false,
    summary: "This platform split is not present in the API response.",
    strengths: [],
    weaknesses: [],
  };
  const safeComparison = comparison ?? {
    leetcode: emptyPlatform,
    codeforces: emptyPlatform,
    overlap: [],
  };

  return (
    <div className="glass-panel rounded-xl p-5">
      <SectionHeader icon={GitCompare} eyebrow="lc vs cf split" title="Transfer map" />
      <div className="mt-5 grid gap-4 md:grid-cols-2">
        <PlatformFocusBlock label="LeetCode" data={safeComparison.leetcode} />
        <PlatformFocusBlock label="Codeforces" data={safeComparison.codeforces} />
      </div>
      <div className="mt-5 space-y-3">
        {safeComparison.overlap.length ? safeComparison.overlap.map((item) => (
          <div className="rounded-lg border border-white/10 bg-black/25 p-3" key={item.topic}>
            <div className="flex flex-wrap items-center justify-between gap-3">
              <p className="text-sm font-semibold">{item.topic}</p>
              <p className="font-mono text-[10px] uppercase text-muted-foreground">
                LC {item.leetcodeSolved} · CF {item.codeforcesSolved}
              </p>
            </div>
            <p className="mt-2 text-xs leading-5 text-muted-foreground">{item.signal}</p>
          </div>
        )) : (
          <p className="rounded-lg border border-white/10 bg-black/25 p-4 text-sm text-muted-foreground">
            No LC/CF overlap data is available in the current response.
          </p>
        )}
      </div>
    </div>
  );
}

function PlatformFocusBlock({
  label,
  data,
}: {
  label: string;
  data: SplitComparison["leetcode"];
}) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/25 p-4">
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm font-semibold">{label}</p>
        <span className="font-mono text-[10px] uppercase text-muted-foreground">
          {data.available ? "synced" : "missing"}
        </span>
      </div>
      <p className="mt-2 text-xs leading-5 text-muted-foreground">{data.summary}</p>
      <div className="mt-4 grid gap-3">
        <TopicChipList label="strengths" topics={data.strengths} />
        <TopicChipList label="weaknesses" topics={data.weaknesses} />
      </div>
    </div>
  );
}

function WeaknessTrendPanel({ trend }: { trend?: WeaknessTrend | null }) {
  const safeTrend = trend ?? {
    status: "unavailable",
    summary: "The API response did not include weakness trend data.",
    items: [],
  };

  return (
    <div className="glass-panel rounded-xl p-5">
      <SectionHeader icon={LineChart} eyebrow="weakness trend" title={safeTrend.status} />
      <p className="mt-4 text-sm leading-6 text-muted-foreground">{safeTrend.summary}</p>
      <div className="mt-5 grid gap-3">
        {safeTrend.items.length ? (
          safeTrend.items.map((item) => (
            <div className="rounded-lg border border-white/10 bg-black/25 p-4" key={item.topic}>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <p className="text-sm font-semibold">{item.topic}</p>
                <span className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
                  {item.direction}
                </span>
              </div>
              <p className="mt-2 font-mono text-[10px] uppercase text-primary">
                current {item.currentScore}
                {item.previousScore === null || item.previousScore === undefined ? "" : ` · previous ${item.previousScore}`}
              </p>
              <p className="mt-2 text-xs leading-5 text-muted-foreground">{item.evidence}</p>
            </div>
          ))
        ) : (
          <p className="rounded-lg border border-white/10 bg-black/25 p-4 text-sm text-muted-foreground">
            No weakness trend items are available.
          </p>
        )}
      </div>
    </div>
  );
}

function TopicChipList({ label, topics }: { label: string; topics: string[] }) {
  return (
    <div>
      <p className="font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <div className="mt-2 flex flex-wrap gap-2">
        {topics.length ? (
          topics.map((topic) => (
            <span className="rounded-full bg-white/[0.04] px-2 py-1 text-[11px] text-muted-foreground" key={topic}>
              {topic}
            </span>
          ))
        ) : (
          <span className="text-xs text-muted-foreground">No signal yet</span>
        )}
      </div>
    </div>
  );
}

function RecommendationCard({ recommendation }: { recommendation: AnalysisRecommendation }) {
  const tone =
    recommendation.priority === "high"
      ? "border-red-300/20 bg-red-400/[0.04]"
      : "border-white/10 bg-black/25";
  const isAIRecommendation = recommendation.id.startsWith("ai-");

  return (
    <div className={`rounded-lg border p-4 ${tone}`}>
      <div className="flex items-center justify-between gap-3">
        <h3 className="text-base font-semibold">{recommendation.title}</h3>
        <div className="flex shrink-0 items-center gap-2">
          {isAIRecommendation ? (
            <span className="rounded-full border border-primary/25 bg-primary/10 px-2 py-1 font-mono text-[10px] uppercase text-primary">
              AI
            </span>
          ) : null}
          <span className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
            {recommendation.priority}
          </span>
        </div>
      </div>
      <p className="mt-2 text-sm leading-6 text-muted-foreground">{recommendation.reason}</p>
      <ul className="mt-3 space-y-2">
        {recommendation.actions.map((action) => (
          <li className="flex gap-2 text-sm text-muted-foreground" key={action}>
            <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
            <span>{action}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

function PlatformCard({ platform }: { platform: PlatformAnalysis }) {
  const color = platformColors[platform.platform];

  return (
    <div className="rounded-xl border border-white/10 bg-black/25 p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="font-mono text-[11px] uppercase" style={{ color }}>
            {platformLabels[platform.platform]}
          </p>
          <h3 className="mt-1 text-xl font-semibold">{platform.handle}</h3>
        </div>
        <span className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          {platform.status}
        </span>
      </div>

      <div className="mt-4 grid grid-cols-3 gap-2 text-sm">
        <SmallStat label="Solved" value={platform.totalSolved} />
        <SmallStat label="AC 30d" value={platform.accepted30} />
        <SmallStat label="Active" value={platform.activeDays30} />
      </div>

      <div className="mt-3 grid grid-cols-3 gap-2 text-sm">
        <SmallStat label="AC/day" value={platform.acceptedPerActiveDay} />
        <SmallStat label="MH share" value={Math.round(platform.mediumHardShare)} />
        <SmallStat label="90d" value={platform.ratingChange90} />
      </div>

      <div className="mt-4 border-t border-white/10 pt-4">
        <p className="font-mono text-[10px] uppercase text-muted-foreground">top topics</p>
        <div className="mt-2 flex flex-wrap gap-2">
          {platform.topTopics.length ? (
            platform.topTopics.map((topic) => (
              <span className="rounded-full bg-white/[0.04] px-2 py-1 text-xs text-muted-foreground" key={topic.name}>
                {topic.name}: {topic.solved}
              </span>
            ))
          ) : (
            <span className="text-xs text-muted-foreground">No topic stats yet</span>
          )}
        </div>
      </div>
    </div>
  );
}

function statusLabel(status: string) {
  return status.replace("_", " ");
}

function statusPillClass(status: string) {
  switch (status) {
    case "ahead":
      return "border border-cyan-300/25 bg-cyan-300/10 text-cyan-200";
    case "on_track":
      return "border border-emerald-300/25 bg-emerald-300/10 text-emerald-200";
    case "watch":
      return "border border-yellow-300/25 bg-yellow-300/10 text-yellow-100";
    case "weak":
      return "border border-purple-300/25 bg-purple-300/10 text-purple-100";
    case "gap":
      return "border border-red-300/25 bg-red-300/10 text-red-100";
    default:
      return "border border-white/10 bg-white/[0.04] text-muted-foreground";
  }
}

function qualityPillClass(quality: string) {
  switch (quality) {
    case "high-value":
      return "border border-cyan-300/25 bg-cyan-300/10 text-cyan-200";
    case "productive":
    case "stretch":
      return "border border-emerald-300/25 bg-emerald-300/10 text-emerald-200";
    case "review needed":
      return "border border-yellow-300/25 bg-yellow-300/10 text-yellow-100";
    case "routine":
    case "low-evidence":
      return "border border-white/10 bg-white/[0.04] text-muted-foreground";
    default:
      return "border border-white/10 bg-white/[0.04] text-muted-foreground";
  }
}

function formatShortDate(value: string) {
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) {
    return value;
  }
  return parsed.toLocaleDateString(undefined, { month: "short", day: "numeric" });
}
