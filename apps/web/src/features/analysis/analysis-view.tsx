"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import {
  ArrowLeft,
  BarChart3,
  Brain,
  CheckCircle2,
  ClipboardList,
  CreditCard,
  Gauge,
  LineChart,
  SearchCheck,
  ShieldCheck,
  Sparkles,
  Target,
} from "lucide-react";

import { KineticLoader } from "@/components/kinetic-loader";
import { FlexCardOverlay } from "@/features/flex-card/flex-card";
import { CodeforcesFocusSection, LeetCodeFocusSection } from "@/features/analysis/mode-focus-section";
import { platformColors, platformLabels } from "@/features/dashboard/constants";
import { apiGet } from "@/lib/api";
import { difficultyBackgroundColor, difficultyColor } from "@/lib/difficulty";
import type {
  AIInsight,
  AnalysisRecommendation,
  BenchmarkAnalysis,
  EvidenceAnalysis,
  PlatformAnalysis,
  ProfileNarrative,
  ProfileNarrativeItem,
  ProfileAnalysisResponse,
  QuestionQualityAnalysis,
  SkillScore,
  TopicBenchmark,
  TopicEvidence,
  TopicSignalDetail,
} from "@/types/api";

type AnalysisMode = "all" | "leetcode" | "codeforces";
type TopicTone = "strong" | "weak" | "gap";
type SelectedTopicSignal = {
  topic: TopicSignalDetail;
  tone: TopicTone;
  groupTitle: string;
};

const analysisModes: Array<{ value: AnalysisMode; label: string; detail: string }> = [
  { value: "all", label: "Aggregate", detail: "All synced platforms" },
  { value: "leetcode", label: "LeetCode", detail: "DSA only" },
  { value: "codeforces", label: "Codeforces", detail: "CP contest" },
];

const analysisRouteByMode: Record<AnalysisMode, string> = {
  all: "/analysis",
  leetcode: "/analysis/lc",
  codeforces: "/analysis/cf",
};

export function AnalysisView({ mode = "all" }: { mode?: AnalysisMode }) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [analysis, setAnalysis] = useState<ProfileAnalysisResponse | null>(null);
  const [selectedTopic, setSelectedTopic] = useState<SelectedTopicSignal | null>(null);
  const [showFlexCard, setShowFlexCard] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const openFlexFromRoute = searchParams.get("flex") === "1";

  useEffect(() => {
    async function loadAnalysis() {
      try {
        setLoading(true);
        setError(null);
        const path = mode === "all" ? "/analysis/profile" : `/analysis/profile?platform=${mode}`;
        const response = await apiGet<ProfileAnalysisResponse>(path);
        setAnalysis(response);
        setSelectedTopic(null);
        setShowFlexCard(false);
      } catch (err) {
        const message = err instanceof Error ? err.message : "Failed to load analysis";
        setError(message);
      } finally {
        setLoading(false);
      }
    }

    void loadAnalysis();
  }, [mode]);

  useEffect(() => {
    if (!loading && analysis && openFlexFromRoute) {
      setShowFlexCard(true);
    }
  }, [analysis, loading, openFlexFromRoute]);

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

  function closeFlexCard() {
    setShowFlexCard(false);
    if (openFlexFromRoute) {
      router.replace(analysisRouteByMode[mode], { scroll: false });
    }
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
              {analysisPageTitle(mode)}
            </h1>
            <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground">
              {analysis.focus}
            </p>
            <ModeLinks mode={mode} />
          </div>
          <HeroSidePanel analysis={analysis} onOpenFlexCard={() => setShowFlexCard(true)} />
        </div>
      </section>

      {showFlexCard ? (
        <FlexCardOverlay card={analysis.flexCard} onClose={closeFlexCard} />
      ) : null}

      <section className="mx-auto grid max-w-7xl gap-6 px-5 py-6">
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <MetricCard tone="cyan" label="Solved" value={analysis.overview.totalSolved} detail={mode === "all" ? "Across synced profiles" : `${analysisModes.find((item) => item.value === mode)?.label} only`} />
          <MetricCard tone="green" label="30-day AC" value={analysis.overview.accepted30} detail={`${analysis.overview.acceptanceRate30}% acceptance`} />
          <MetricCard tone="violet" label="Active days" value={analysis.overview.activeDays30} detail="Unique active dates in the last 30 days" />
          <MetricCard tone="amber" label="Speed" value={`${analysis.overview.solveVelocity30}/day`} detail={`${analysis.overview.submissionVelocity} submissions/day`} />
        </div>

        {mode === "leetcode" ? (
          <LeetCodeFocusSection analysis={analysis} />
        ) : null}

        {mode === "codeforces" ? (
          <CodeforcesFocusSection analysis={analysis} />
        ) : null}

        <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_380px] xl:items-start">
          <BenchmarkPanel benchmark={analysis.benchmark} />
          <div className="grid gap-4">
            <OpportunityPanel analysis={analysis} />
            <DifficultyMixPanel
              analysis={analysis.difficultyAnalysis}
              total={totalDifficulty}
            />
          </div>
        </div>

        <div className="grid gap-6 xl:grid-cols-[0.8fr_1.2fr]">
          <div className="glass-panel rounded-xl p-5">
            <SectionHeader
              icon={Gauge}
              eyebrow="contest readiness"
              title={analysis.consistency.label}
            />
            <div className="mt-6 grid gap-5 md:grid-cols-[180px_1fr]">
              <div>
                <ScoreRing score={analysis.consistency.score} />
                <ReadinessExplanation consistency={analysis.consistency} />
              </div>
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

          <PerformanceMatrixPanel analysis={analysis} />
        </div>

        <div className="grid gap-6 xl:grid-cols-3">
          <TopicPanel
            selectedTopic={selectedTopic?.topic.topic}
            title="Strengths"
            topics={analysis.topicAnalysis.strong}
            tone="strong"
            onSelect={(topic) => setSelectedTopic({ topic, tone: "strong", groupTitle: "Strengths" })}
          />
          <TopicPanel
            selectedTopic={selectedTopic?.topic.topic}
            title="Weak signals"
            topics={analysis.topicAnalysis.weak}
            tone="weak"
            onSelect={(topic) => setSelectedTopic({ topic, tone: "weak", groupTitle: "Weak signals" })}
          />
          <TopicPanel
            selectedTopic={selectedTopic?.topic.topic}
            title="Core gaps"
            topics={analysis.topicAnalysis.gaps}
            tone="gap"
            onSelect={(topic) => setSelectedTopic({ topic, tone: "gap", groupTitle: "Core gaps" })}
          />
        </div>

        {selectedTopic ? (
          <TopicEvidencePanel
            benchmark={analysis.benchmark}
            evidence={analysis.evidence}
            insights={analysis.aiInsights}
            signal={selectedTopic}
          />
        ) : null}

        <div className="grid gap-6 xl:grid-cols-[0.95fr_1.05fr]">
          <QuestionQualityPanel quality={analysis.questionQuality} />
          <ProfileNarrativePanel narrative={analysis.profileNarrative} />
        </div>

        <CoachPanel insights={analysis.aiInsights} recommendations={analysis.recommendations} />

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

function analysisPageTitle(mode: AnalysisMode) {
  switch (mode) {
    case "leetcode":
      return "DSA pattern analysis";
    case "codeforces":
      return "CP contest analysis";
    default:
      return "Training signal report";
  }
}

function ModeLinks({ mode }: { mode: AnalysisMode }) {
  return (
    <div className="mt-6 flex flex-wrap gap-2 rounded-xl border border-white/10 bg-black/25 p-2">
      {analysisModes.map((item) => (
        <Link
          className={`rounded-lg px-4 py-3 text-left transition ${
            mode === item.value
              ? "bg-primary text-primary-foreground shadow-glow"
            : "bg-white/[0.03] text-muted-foreground hover:bg-white/[0.06] hover:text-foreground"
          }`}
          href={analysisRouteByMode[item.value]}
          key={item.value}
        >
          <span className="block text-sm font-semibold">{item.label}</span>
          <span className="mt-1 block font-mono text-[10px] uppercase opacity-75">
            {item.detail}
          </span>
        </Link>
      ))}
    </div>
  );
}

function HeroSidePanel({
  analysis,
  onOpenFlexCard,
}: {
  analysis: ProfileAnalysisResponse;
  onOpenFlexCard: () => void;
}) {
  return (
    <div className="grid w-full max-w-md gap-3">
      <HeroSignalPanel analysis={analysis} />
      <button
        className="group flex items-center justify-between gap-4 rounded-xl border border-primary/25 bg-primary/10 px-4 py-4 text-left transition hover:border-primary/50 hover:bg-primary/15"
        onClick={onOpenFlexCard}
        type="button"
      >
        <span className="flex items-center gap-3">
          <span className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary text-primary-foreground shadow-glow">
            <Sparkles className="h-4 w-4" aria-hidden="true" />
          </span>
          <span>
            <span className="block text-sm font-semibold">Generate flex card</span>
            <span className="mt-1 block font-mono text-[10px] uppercase text-muted-foreground">
              {analysis.flexCard?.rankLabel ?? "profile card"}
            </span>
          </span>
        </span>
        <CreditCard className="h-5 w-5 text-primary transition group-hover:translate-x-0.5" aria-hidden="true" />
      </button>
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

function ReadinessExplanation({ consistency }: { consistency: ProfileAnalysisResponse["consistency"] }) {
  const message =
    consistency.score >= 80
      ? "You are showing enough rhythm to treat contests as performance checks instead of only practice."
      : consistency.score >= 60
        ? "Your rhythm is usable, but contest readiness still depends on keeping active days spread across the week."
        : consistency.score >= 40
          ? "The main blocker is practice spacing. Add more separate active days before increasing difficulty."
          : "This score is mostly a rhythm warning: recent solves exist, but active days are too sparse for reliable contest form.";

  return (
    <p className="mx-auto mt-4 max-w-48 rounded-lg border border-white/10 bg-black/20 p-3 text-center text-xs leading-5 text-muted-foreground">
      {message}
    </p>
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

function DifficultyMixPanel({
  analysis,
  total,
}: {
  analysis: ProfileAnalysisResponse["difficultyAnalysis"];
  total: number;
}) {
  const items = [
    { label: "Easy", value: analysis.easySolved, color: difficultyColor("Easy") },
    { label: "Medium", value: analysis.mediumSolved, color: difficultyColor("Medium") },
    { label: "Hard", value: analysis.hardSolved, color: difficultyColor("Hard") },
    { label: "Unknown", value: analysis.unknownSolved, color: difficultyColor("Unknown") },
  ].filter((item) => item.value > 0 || item.label !== "Unknown");
  const stretchShare = Math.round(((analysis.mediumSolved + analysis.hardSolved) / Math.max(1, total)) * 100);

  return (
    <div className="rounded-xl border border-white/10 bg-black/25 p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase text-tertiary">difficulty mix</p>
          <h3 className="mt-1 text-lg font-semibold">Training load</h3>
        </div>
        <span className="rounded-md border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          {stretchShare}% stretch
        </span>
      </div>

      <div className="mt-4 flex h-3 overflow-hidden rounded-full bg-white/10">
        {items.map((item) => (
          <div
            key={item.label}
            style={{
              width: `${difficultyPercent(item.value, total)}%`,
              backgroundColor: item.color,
            }}
          />
        ))}
      </div>

      <div className="mt-4 grid grid-cols-3 gap-2">
        {items.slice(0, 3).map((item) => (
          <div className="rounded-lg border border-white/10 bg-black/20 p-2" key={item.label}>
            <p className="font-mono text-[10px] uppercase text-muted-foreground">{item.label}</p>
            <p className="mt-1 text-lg font-semibold" style={{ color: item.color }}>
              {item.value}
            </p>
          </div>
        ))}
      </div>

      <p className="mt-4 text-xs leading-5 text-muted-foreground">{analysis.reason}</p>
    </div>
  );
}

function difficultyPercent(value: number, total: number) {
  if (total <= 0 || value <= 0) {
    return 0;
  }
  return Math.max(4, Math.round((value / total) * 100));
}

function PerformanceMatrixPanel({ analysis }: { analysis: ProfileAnalysisResponse }) {
  const ratingChange = analysis.growth.ratingChange90 > 0
    ? `+${analysis.growth.ratingChange90}`
    : String(analysis.growth.ratingChange90);
  const consistency = clampScore(analysis.consistency.score);
  const growth = clampScore(analysis.growth.score);

  return (
    <div className="glass-panel rounded-xl p-5">
      <SectionHeader icon={LineChart} eyebrow="momentum matrix" title={analysis.growth.label} />
      <div className="mt-5 grid gap-5 lg:grid-cols-[260px_1fr]">
        <div>
          <div className="relative aspect-square rounded-xl border border-white/10 bg-black/25 p-3">
            <div className="absolute inset-x-3 top-1/2 border-t border-white/10" />
            <div className="absolute inset-y-3 left-1/2 border-l border-white/10" />
            <QuadrantLabel className="left-4 top-4" label="steady climb" />
            <QuadrantLabel className="right-4 top-4 text-right" label="spiky growth" />
            <QuadrantLabel className="bottom-4 left-4" label="base build" />
            <QuadrantLabel className="bottom-4 right-4 text-right" label="needs rhythm" />
            <div
              className="absolute h-4 w-4 rounded-full border-2 border-background bg-primary shadow-glow"
              style={{
                left: `${consistency}%`,
                bottom: `${growth}%`,
                transform: "translate(-50%, 50%)",
              }}
            />
          </div>
          <div className="mt-3 flex items-center justify-between font-mono text-[10px] uppercase text-muted-foreground">
            <span>low rhythm</span>
            <span>high rhythm</span>
          </div>
        </div>

        <div className="grid gap-4">
          <div className="grid gap-2 sm:grid-cols-3">
            <CompactSignal label="90d rating" value={ratingChange} />
            <CompactSignal label="growth" value={`${analysis.growth.score}/100`} />
            <CompactSignal label="active rate" value={`${Math.round(analysis.velocity.activeDayRate30)}%`} />
          </div>
          <div className="grid gap-3 sm:grid-cols-2">
            {analysis.skillScores.map((score) => (
              <SkillScoreBar key={score.name} score={score} />
            ))}
          </div>
          <p className="rounded-lg border border-white/10 bg-black/20 p-3 text-xs leading-5 text-muted-foreground">
            {analysis.growth.reason} {analysis.velocity.reason}
          </p>
        </div>
      </div>
    </div>
  );
}

function QuadrantLabel({ className, label }: { className: string; label: string }) {
  return (
    <span className={`absolute max-w-24 font-mono text-[9px] uppercase text-muted-foreground ${className}`}>
      {label}
    </span>
  );
}

function CompactSignal({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/25 px-3 py-2">
      <p className="font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-1 text-lg font-semibold text-primary">{value}</p>
    </div>
  );
}

function SkillScoreBar({ score }: { score: SkillScore }) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/20 p-3">
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm font-semibold">{score.name}</p>
        <span className="font-mono text-sm text-primary">{score.score}</span>
      </div>
      <div className="mt-2 h-2 overflow-hidden rounded-full bg-white/10">
        <div
          className="h-full rounded-full bg-primary"
          style={{ width: `${Math.max(4, clampScore(score.score))}%` }}
        />
      </div>
      <p className="mt-2 text-xs leading-5 text-muted-foreground">{score.value}</p>
    </div>
  );
}

function clampScore(value: number) {
  return Math.min(100, Math.max(0, value));
}

function OpportunityPanel({ analysis }: { analysis: ProfileAnalysisResponse }) {
  const focus = analysis.topicAnalysis.gaps[0] ?? analysis.topicAnalysis.weak[0] ?? analysis.topicAnalysis.strong[0];
  const topRecommendation = analysis.recommendations[0];

  return (
    <div className="self-start rounded-xl border border-amber-300/20 bg-[linear-gradient(135deg,rgba(255,180,84,0.12),rgba(5,5,5,0.34))] p-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 items-start gap-3">
          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-amber-300/20 bg-amber-300/10 text-amber-100">
            <Target className="h-4 w-4" aria-hidden="true" />
          </div>
          <div className="min-w-0">
            <p className="font-mono text-[10px] uppercase text-amber-100">priority readout</p>
            <h2 className="mt-1 text-xl font-semibold">{focus?.topic ?? "Sync more evidence"}</h2>
          </div>
        </div>
        <span className="rounded-md border border-amber-300/20 bg-amber-300/10 px-3 py-2 font-mono text-[10px] uppercase text-amber-100">
          target {analysis.difficultyAnalysis.recommendedBand}
        </span>
      </div>

      <p className="mt-4 text-sm leading-6 text-muted-foreground">
        {focus?.reason ?? "No dominant topic signal is available yet. Sync platform data before deciding the next training target."}
      </p>
      <div className="mt-4 rounded-lg border border-white/10 bg-black/20 p-3">
        <p className="font-mono text-[10px] uppercase text-tertiary">primary move</p>
        <p className="mt-1 text-sm font-semibold">
          {topRecommendation?.title ?? "AI recommendation pending"}
        </p>
      </div>
    </div>
  );
}

function TopicPanel({
  selectedTopic,
  title,
  topics,
  tone,
  onSelect,
}: {
  selectedTopic?: string;
  title: string;
  topics: TopicSignalDetail[];
  tone: TopicTone;
  onSelect: (topic: TopicSignalDetail) => void;
}) {
  const color = tone === "strong" ? "#2fd9f4" : tone === "weak" ? "#ddb7ff" : "#f5a623";

  return (
    <div className="glass-panel rounded-xl p-5">
      <div className="flex items-center justify-between gap-3">
        <p className="font-mono text-[11px] uppercase text-tertiary">{title}</p>
        <span className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          click for evidence
        </span>
      </div>
      <div className="mt-4 space-y-2">
        {topics.length ? (
          topics.map((topic) => (
            <button
              className={`w-full rounded-lg border p-3 text-left transition ${
                selectedTopic === topic.topic
                  ? "border-primary/50 bg-primary/10"
                  : "border-white/10 bg-black/20 hover:border-primary/30 hover:bg-white/[0.04]"
              }`}
              key={topic.topic}
              onClick={() => onSelect(topic)}
              type="button"
            >
              <div className="flex items-center justify-between gap-3">
                <div className="min-w-0">
                  <p className="truncate text-sm font-semibold">{topic.topic}</p>
                  <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
                    {coverageSignalLabel(topic.status)} · {formatCoverage(topic.coveragePercent)} coverage
                  </p>
                </div>
                <p className="font-mono text-[11px] text-muted-foreground">{formatCoverage(topic.coveragePercent)}</p>
              </div>
              <div className="mt-2 h-2 rounded-full bg-white/10">
                <div
                  className="h-full rounded-full"
                  style={{ width: `${Math.min(100, Math.max(8, topic.coveragePercent))}%`, backgroundColor: color }}
                />
              </div>
            </button>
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
  const visibleTopics = safeBenchmark.topics.slice(0, 4);
  const remainingTopics = Math.max(0, safeBenchmark.topics.length - visibleTopics.length);

  return (
    <div className="glass-panel rounded-xl p-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <SectionHeader icon={ShieldCheck} eyebrow="level benchmark" title={safeBenchmark.levelLabel} />
        <div className="rounded-lg border border-cyan-300/20 bg-cyan-300/10 px-4 py-3 text-right">
          <p className="font-mono text-[10px] uppercase text-cyan-100">core coverage</p>
          <p className="mt-1 text-3xl font-semibold text-cyan-100">
            {formatCoverage(safeBenchmark.coreCoverage)}
          </p>
        </div>
      </div>

      <p className="mt-4 text-sm leading-6 text-muted-foreground">{safeBenchmark.explanation}</p>
      <p className="mt-2 font-mono text-[10px] uppercase text-muted-foreground">
        {safeBenchmark.basis}
      </p>

      <div className="mt-5">
        <div className="grid gap-2">
          {visibleTopics.length ? (
            visibleTopics.map((topic) => (
              <div
                className="grid gap-3 rounded-lg border border-white/10 bg-black/25 p-3 md:grid-cols-[minmax(0,1fr)_140px_88px] md:items-center"
                key={topic.topic}
              >
                <div>
                  <p className="text-sm font-semibold">{topic.topic}</p>
                  <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
                    {topic.importance} · {coverageSignalLabel(topic.status)} · {formatCoverage(topic.coveragePercent)} coverage
                  </p>
                </div>
                <div className="h-2 rounded-full bg-white/10">
                  <div
                    className="h-full rounded-full"
                    style={{
                      width: `${Math.min(100, Math.max(4, topic.coveragePercent))}%`,
                      backgroundColor: benchmarkStatusColor(topic.status),
                    }}
                  />
                </div>
                <span className={`w-fit rounded-full px-2 py-1 font-mono text-[10px] uppercase ${statusPillClass(topic.status)}`}>
                  {coverageSignalLabel(topic.status)}
                </span>
              </div>
            ))
          ) : (
            <p className="rounded-lg border border-white/10 bg-black/25 p-4 text-sm text-muted-foreground">
              Sync LeetCode or Codeforces data to generate a level-based benchmark.
            </p>
          )}
        </div>
        {remainingTopics > 0 ? (
          <p className="mt-3 text-xs text-muted-foreground">
            +{remainingTopics} more benchmark topic{remainingTopics === 1 ? "" : "s"} included in the analysis evidence.
          </p>
        ) : null}
      </div>
    </div>
  );
}

function TopicEvidencePanel({
  benchmark,
  evidence,
  insights,
  signal,
}: {
  benchmark?: BenchmarkAnalysis | null;
  evidence?: EvidenceAnalysis | null;
  insights: AIInsight[];
  signal: SelectedTopicSignal;
}) {
  const evidenceItem = findTopicEvidence(evidence?.items ?? [], signal.topic.topic);
  const benchmarkItem = findBenchmarkTopic(benchmark?.topics ?? [], signal.topic.topic);
  const relatedInsight = findRelatedInsight(insights, signal.topic.topic);
  const coverage = evidenceItem?.coveragePercent ?? benchmarkItem?.coveragePercent ?? signal.topic.coveragePercent;
  const status = evidenceItem?.status ?? benchmarkItem?.status ?? signal.topic.status;
  const importance = benchmarkItem?.importance ?? signal.topic.importance;
  const reason = evidenceItem?.reason ?? benchmarkItem?.reason ?? signal.topic.reason;

  return (
    <div className="rounded-xl border border-primary/20 bg-[linear-gradient(135deg,rgba(47,217,244,0.10),rgba(5,5,5,0.30))] p-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <SectionHeader icon={SearchCheck} eyebrow={`${signal.groupTitle} evidence`} title={signal.topic.topic} />
        <span className={`rounded-full px-2 py-1 font-mono text-[10px] uppercase ${statusPillClass(status)}`}>
          {coverageSignalLabel(status)}
        </span>
      </div>

      <div className="mt-5 grid gap-4 lg:grid-cols-[0.9fr_1.1fr]">
        <div className="grid gap-3 sm:grid-cols-3 lg:grid-cols-1">
          <EvidenceMetric label="coverage" value={formatCoverage(coverage)} />
          <EvidenceMetric label="signal" value={coverageSignalLabel(status)} />
          <EvidenceMetric label="importance" value={importance} />
        </div>

        <div className="grid gap-3">
          <div className="rounded-lg border border-white/10 bg-black/20 p-4">
            <p className="font-mono text-[10px] uppercase text-tertiary">grounding basis</p>
            <p className="mt-2 text-sm leading-6 text-muted-foreground">{reason}</p>
            {signal.topic.platforms.length ? (
              <div className="mt-3 flex flex-wrap gap-2">
                {signal.topic.platforms.map((platform) => (
                  <span
                    className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 text-[11px] text-muted-foreground"
                    key={platform}
                  >
                    {platformLabels[platform as keyof typeof platformLabels] ?? platform}
                  </span>
                ))}
              </div>
            ) : null}
          </div>

          {relatedInsight ? (
            <div className="rounded-lg border border-purple-300/20 bg-purple-300/[0.06] p-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <p className="font-mono text-[10px] uppercase text-purple-100">ai context</p>
                <span className="font-mono text-[10px] text-purple-100">
                  {relatedInsight.confidence}% confidence
                </span>
              </div>
              <h3 className="mt-2 text-sm font-semibold">{relatedInsight.title}</h3>
              <p className="mt-2 text-xs leading-5 text-muted-foreground">{relatedInsight.insight}</p>
              <p className="mt-2 border-l border-purple-300/30 pl-3 text-xs leading-5 text-muted-foreground">
                {relatedInsight.evidence}
              </p>
            </div>
          ) : null}
        </div>
      </div>

      <div className="mt-4 grid gap-2 md:grid-cols-2">
        {evidenceItem?.recentProblems.length ? (
          evidenceItem.recentProblems.slice(0, 4).map((problem) => (
            <a
              className="rounded-md border border-white/10 bg-black/20 p-3 transition hover:border-primary/30"
              href={problem.url || "#"}
              key={`${problem.platform}-${problem.title}-${problem.submittedAt}`}
              rel="noreferrer"
              target="_blank"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-sm font-medium">{problem.title}</p>
                <span
                  className="rounded-full px-2 py-1 font-mono text-[10px] uppercase"
                  style={{
                    backgroundColor: difficultyBackgroundColor(problem.difficulty),
                    color: difficultyColor(problem.difficulty, "rgb(156 163 175)"),
                  }}
                >
                  {platformLabels[problem.platform]} · {problem.difficulty}
                </span>
              </div>
              <p className="mt-1 text-xs text-muted-foreground">
                {problem.verdict} · {formatShortDate(problem.submittedAt)}
              </p>
            </a>
          ))
        ) : (
          <p className="rounded-md border border-white/10 bg-black/20 p-3 text-xs text-muted-foreground md:col-span-2">
            No recent tagged submission is attached to this topic yet. The displayed signal is grounded in benchmark expectations and synced topic counts.
          </p>
        )}
      </div>
    </div>
  );
}

function EvidenceMetric({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/20 p-3">
      <p className="font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-1 text-xl font-semibold text-primary">{value}</p>
    </div>
  );
}

function findTopicEvidence(items: TopicEvidence[], topic: string) {
  const normalizedTopic = normalizeTopicName(topic);
  return items.find((item) => normalizeTopicName(item.topic) === normalizedTopic);
}

function findBenchmarkTopic(items: TopicBenchmark[], topic: string) {
  const normalizedTopic = normalizeTopicName(topic);
  return items.find((item) => normalizeTopicName(item.topic) === normalizedTopic);
}

function findRelatedInsight(items: AIInsight[], topic: string) {
  const normalizedTopic = normalizeTopicName(topic);
  return items.find((item) => {
    const searchable = normalizeTopicName(`${item.title} ${item.insight} ${item.evidence}`);
    return searchable.includes(normalizedTopic);
  });
}

function normalizeTopicName(value: string) {
  return value.trim().toLowerCase().replace(/[^a-z0-9]+/g, "");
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
                  <p className="mt-1 flex flex-wrap items-center gap-2 font-mono text-[10px] uppercase text-muted-foreground">
                    <span>{platformLabels[item.platform]}</span>
                    <span
                      className="rounded-full px-2 py-1"
                      style={{
                        backgroundColor: difficultyBackgroundColor(questionMetaLabel(item)),
                        color: difficultyColor(questionMetaLabel(item), "rgb(156 163 175)"),
                      }}
                    >
                      {questionMetaLabel(item)}
                    </span>
                    <span>{formatShortDate(item.submittedAt)}</span>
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

function ProfileNarrativePanel({ narrative }: { narrative?: ProfileNarrative | null }) {
  const safeNarrative = narrative ?? {
    strengths: [],
    weaknesses: [],
    behaviorPatterns: [],
    source: "ai-unavailable",
  };

  return (
    <div className="rounded-xl border border-white/10 bg-[linear-gradient(135deg,rgba(100,244,172,0.08),rgba(5,5,5,0.32))] p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <SectionHeader icon={Brain} eyebrow="profile readout" title="Strengths, risks, behavior" />
        <span className="rounded-md border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          {safeNarrative.source === "ai" ? "ai generated" : "ai pending"}
        </span>
      </div>

      <div className="mt-5 grid gap-4">
        <NarrativeColumn
          color="#64f4ac"
          items={safeNarrative.strengths}
          title="Strengths"
        />
        <NarrativeColumn
          color="#ff6b6b"
          items={safeNarrative.weaknesses}
          title="Weaknesses"
        />
        <NarrativeColumn
          color="#ffb454"
          items={safeNarrative.behaviorPatterns}
          title="Behavior patterns"
        />
      </div>
    </div>
  );
}

function NarrativeColumn({
  color,
  items,
  title,
}: {
  color: string;
  items: ProfileNarrativeItem[];
  title: string;
}) {
  return (
    <div>
      <p className="font-mono text-[10px] uppercase" style={{ color }}>
        {title}
      </p>
      <div className="mt-2 grid gap-2">
        {items.length ? (
          items.map((item) => (
            <div className="rounded-lg border border-white/10 bg-black/25 p-3" key={`${title}-${item.title}`}>
              <div className="flex items-start justify-between gap-3">
                <div>
                  <p className="text-sm font-semibold">{item.title}</p>
                  <p className="mt-1 text-xs leading-5 text-muted-foreground">{item.detail}</p>
                </div>
                <span className="font-mono text-[10px] text-muted-foreground">{item.confidence}%</span>
              </div>
              <p className="mt-2 border-l pl-3 text-[11px] leading-5 text-muted-foreground" style={{ borderColor: color }}>
                {item.evidence}
              </p>
            </div>
          ))
        ) : (
          <p className="rounded-lg border border-white/10 bg-black/20 p-3 text-xs text-muted-foreground">
            AI readout is unavailable right now. The metrics and evidence sections are still based on synced data.
          </p>
        )}
      </div>
    </div>
  );
}

function CoachPanel({
  insights,
  recommendations,
}: {
  insights: AIInsight[];
  recommendations: AnalysisRecommendation[];
}) {
  const primaryInsight = insights[0];
  const supportingInsights = insights.slice(1);

  return (
    <div className="rounded-xl border border-primary/20 bg-[linear-gradient(135deg,rgba(221,183,255,0.10),rgba(5,5,5,0.34))] p-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <SectionHeader icon={Brain} eyebrow="coach layer" title="AI readout and next actions" />
        {primaryInsight ? (
          <span className="rounded-md border border-primary/25 bg-primary/10 px-3 py-2 font-mono text-[10px] uppercase text-primary">
            {primaryInsight.confidence}% confidence
          </span>
        ) : null}
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[0.9fr_1.1fr]">
        <div className="rounded-lg border border-white/10 bg-black/25 p-4">
          <p className="font-mono text-[10px] uppercase text-tertiary">diagnosis</p>
          {primaryInsight ? (
            <>
              <h3 className="mt-2 text-xl font-semibold">{primaryInsight.title}</h3>
              <p className="mt-3 text-sm leading-6 text-muted-foreground">{primaryInsight.insight}</p>
              <p className="mt-4 border-l border-primary/40 pl-3 text-xs leading-5 text-muted-foreground">
                {primaryInsight.evidence}
              </p>
            </>
          ) : (
            <p className="mt-3 text-sm text-muted-foreground">
              AI readout is unavailable right now. Deterministic metrics and evidence are still shown above.
            </p>
          )}
          {supportingInsights.length ? (
            <div className="mt-4 grid gap-2">
              {supportingInsights.map((insight) => (
                <div className="rounded-md border border-white/10 bg-white/[0.03] p-3" key={insight.title}>
                  <div className="flex items-center justify-between gap-3">
                    <p className="text-sm font-semibold">{insight.title}</p>
                    <span className="font-mono text-[10px] text-primary">{insight.confidence}%</span>
                  </div>
                  <p className="mt-1 text-xs leading-5 text-muted-foreground">{insight.insight}</p>
                </div>
              ))}
            </div>
          ) : null}
        </div>

        <div className="grid gap-3">
          {recommendations.length ? (
            recommendations.map((recommendation) => (
              <RecommendationCard key={recommendation.id} recommendation={recommendation} />
            ))
          ) : (
            <p className="rounded-lg border border-white/10 bg-black/25 p-4 text-sm text-muted-foreground">
              AI recommendations are unavailable right now. Use the benchmark, topic evidence, and question quality sections as the current action basis.
            </p>
          )}
        </div>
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
  const visibleActions = recommendation.actions.slice(0, 2);
  const extraActions = Math.max(0, recommendation.actions.length - visibleActions.length);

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
      <ul className="mt-3 grid gap-2 sm:grid-cols-2">
        {visibleActions.map((action) => (
          <li className="flex gap-2 text-sm text-muted-foreground" key={action}>
            <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
            <span>{action}</span>
          </li>
        ))}
        {extraActions > 0 ? (
          <li className="font-mono text-[10px] uppercase text-muted-foreground">
            +{extraActions} more action{extraActions === 1 ? "" : "s"}
          </li>
        ) : null}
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

function coverageSignalLabel(status: string) {
  switch (status) {
    case "ahead":
    case "on_track":
      return "Strong";
    case "watch":
      return "Mid";
    case "weak":
    case "gap":
      return "Weak";
    default:
      return "Mid";
  }
}

function formatCoverage(value: number) {
  if (value >= 100) {
    return "100%+";
  }
  return `${Math.max(0, Math.round(value))}%`;
}

function benchmarkStatusColor(status: string) {
  switch (status) {
    case "ahead":
      return "#2fd9f4";
    case "on_track":
      return "#64f4ac";
    case "watch":
      return "#ffb454";
    case "weak":
      return "#ddb7ff";
    case "gap":
      return "#ff6b6b";
    default:
      return "#c8d3ff";
  }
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

function questionMetaLabel(item: QuestionQualityAnalysis["items"][number]) {
  if (item.difficulty !== "Unknown") {
    return item.difficulty;
  }
  if (item.platform === "codeforces" && item.tags.length > 0) {
    return item.tags.slice(0, 2).join(", ");
  }
  return item.difficulty;
}

function formatShortDate(value: string) {
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) {
    return value;
  }
  return parsed.toLocaleDateString(undefined, { month: "short", day: "numeric" });
}
