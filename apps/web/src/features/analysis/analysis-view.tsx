"use client";

import Link from "next/link";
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
  Share2,
  ShieldCheck,
  Sparkles,
  Target,
  Trophy,
  X,
} from "lucide-react";

import { KineticLoader } from "@/components/kinetic-loader";
import { platformColors, platformLabels } from "@/features/dashboard/constants";
import { apiGet } from "@/lib/api";
import type {
  AIInsight,
  AnalysisRecommendation,
  BenchmarkAnalysis,
  EvidenceAnalysis,
  FlexCard,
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
  const [analysis, setAnalysis] = useState<ProfileAnalysisResponse | null>(null);
  const [selectedTopic, setSelectedTopic] = useState<SelectedTopicSignal | null>(null);
  const [showFlexCard, setShowFlexCard] = useState(false);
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
        <FlexCardOverlay card={analysis.flexCard} onClose={() => setShowFlexCard(false)} />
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

function FlexCardOverlay({
  card,
  onClose,
}: {
  card?: FlexCard | null;
  onClose: () => void;
}) {
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/80 p-3 backdrop-blur-md">
      <button
        aria-label="Close flex card"
        className="absolute right-4 top-4 flex h-9 w-9 items-center justify-center rounded-lg border border-white/10 bg-white/[0.04] text-muted-foreground transition hover:text-foreground"
        onClick={onClose}
        type="button"
      >
        <X className="h-4 w-4" aria-hidden="true" />
      </button>
      <div className="w-[min(92vw,360px)]">
        <FlexCardArtifact card={card} />
      </div>
    </div>
  );
}

function FlexCardArtifact({ card }: { card?: FlexCard | null }) {
  const safeCard = card ?? fallbackFlexCard;
  const [selectedMetric, setSelectedMetric] = useState<FlexCard["metrics"][number] | null>(null);
  const accent = safeCard.accentColor || "#2fd9f4";
  const initials = safeCard.title
    .split(/\s+/)
    .map((part) => part[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();

  return (
    <article
      className="relative mx-auto w-full overflow-hidden rounded-[18px] border border-white/20 bg-black p-2 shadow-2xl"
      style={{
        background: `radial-gradient(circle at 18% 18%, ${accent}40, transparent 28%), linear-gradient(135deg, #050505 0%, #10131d 52%, #050505 100%)`,
      }}
    >
      <div className="flex flex-col rounded-[14px] border border-white/10 bg-black/28 p-2.5">
        <div className="flex items-center justify-between gap-2">
          <span className="rounded-full border border-white/15 bg-white/[0.05] px-2.5 py-1 font-mono text-[9px] uppercase text-muted-foreground">
            CP Journey
          </span>
          <button
            className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-white/[0.05] px-2.5 py-1 font-mono text-[9px] uppercase text-muted-foreground transition hover:border-primary/40 hover:text-primary"
            title="Share card coming soon"
            type="button"
          >
            <Share2 className="h-3 w-3" aria-hidden="true" />
            Share
          </button>
        </div>

        <div className="mt-2 grid grid-cols-[1fr_68px] gap-2">
          <div>
            <p className="truncate font-mono text-[9px] uppercase text-tertiary">{safeCard.handle}</p>
            <h2 className="mt-1 line-clamp-1 text-[1.65rem] font-semibold leading-none tracking-tight">
              {safeCard.title}
            </h2>
            <p className="mt-1 truncate text-xs text-white/70">{safeCard.trait}</p>
          </div>
          <div className="rounded-xl border border-white/10 bg-white/[0.04] p-1.5 text-center">
            <Trophy className="mx-auto h-3.5 w-3.5" style={{ color: accent }} aria-hidden="true" />
            <p className="mt-1 text-[1.85rem] font-semibold leading-none" style={{ color: accent }}>
              {safeCard.overallScore}
            </p>
            <p className="mt-1 font-mono text-[8px] uppercase text-muted-foreground">{safeCard.rankLabel}</p>
          </div>
        </div>

        <div className="relative mt-2 h-[122px] shrink-0 overflow-hidden rounded-xl border border-white/10 bg-white/[0.04]">
          <div
            className="absolute inset-0 flex items-center justify-center text-5xl font-semibold text-white/20"
            style={{ background: `linear-gradient(135deg, ${accent}33, rgba(255,255,255,0.04))` }}
          >
            {initials || "CP"}
          </div>
          {safeCard.photoUrl ? (
            <div
              aria-label={safeCard.photoAlt || safeCard.title}
              className="relative h-full w-full bg-cover bg-center"
              role="img"
              style={{ backgroundImage: `url("${safeCard.photoUrl}")` }}
            />
          ) : null}
          <div className="absolute inset-x-0 bottom-0 flex items-end justify-between gap-2 bg-gradient-to-t from-black via-black/65 to-transparent p-2">
            <p className="max-w-[170px] truncate font-mono text-[8px] uppercase text-white/55">{safeCard.photoSource}</p>
            <span className="rounded-full px-2 py-1 font-mono text-[8px] uppercase text-black" style={{ backgroundColor: accent }}>
              {safeCard.primaryPlatform || "all"}
            </span>
          </div>
        </div>

        <div className="mt-2 grid grid-cols-4 gap-1">
          {safeCard.signatureStats.map((stat) => (
            <div className="rounded-md border border-white/10 bg-black/25 px-1.5 py-1.5" key={stat.label}>
              <p className="truncate font-mono text-[7px] uppercase text-muted-foreground">{stat.label}</p>
              <p className="mt-0.5 truncate text-xs font-semibold">{stat.value}</p>
            </div>
          ))}
        </div>

        <div className="mt-2 grid grid-cols-3 gap-1">
          {safeCard.metrics.map((metric) => (
            <FlexCardMetricTile
              accent={accent}
              active={selectedMetric?.name === metric.name}
              key={metric.name}
              metric={metric}
              onSelect={() => setSelectedMetric(metric)}
            />
          ))}
        </div>

        <div className="mt-2 min-h-[46px] rounded-lg border border-white/10 bg-black/25 p-2">
          {selectedMetric ? (
            <>
              <div className="flex items-center justify-between gap-2">
                <p className="text-[11px] font-semibold">{selectedMetric.name}</p>
                <span className="font-mono text-[9px] uppercase" style={{ color: accent }}>
                  {selectedMetric.label}
                </span>
              </div>
              <p className="mt-1 line-clamp-2 text-[10px] leading-4 text-muted-foreground">{selectedMetric.detail}</p>
            </>
          ) : (
            <p className="pt-1.5 text-center font-mono text-[9px] uppercase text-muted-foreground">
              Click any stat for its scoring basis
            </p>
          )}
        </div>

        <div className="mt-2 flex flex-nowrap gap-1 overflow-hidden">
          {safeCard.badges.slice(0, 3).map((badge) => (
            <span
              className="truncate rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 text-[9px] text-muted-foreground"
              key={badge}
            >
              {badge}
            </span>
          ))}
        </div>
      </div>
    </article>
  );
}

function FlexCardMetricTile({
  active,
  accent,
  metric,
  onSelect,
}: {
  active: boolean;
  accent: string;
  metric: FlexCard["metrics"][number];
  onSelect: () => void;
}) {
  return (
    <button
      className={`rounded-lg border bg-black/25 p-2 text-left transition ${
        active ? "border-primary/60" : "border-white/10 hover:border-white/25"
      }`}
      onClick={onSelect}
      type="button"
    >
      <div className="flex items-start justify-between gap-2">
        <p className="font-mono text-[8px] uppercase text-muted-foreground">{metric.name}</p>
        <p className="text-sm font-semibold leading-none" style={{ color: accent }}>{metric.score}</p>
      </div>
      <div className="mt-1 h-1 overflow-hidden rounded-full bg-white/10">
        <div
          className="h-full rounded-full"
          style={{ backgroundColor: accent, width: `${Math.max(5, Math.min(100, metric.score))}%` }}
        />
      </div>
    </button>
  );
}

const fallbackFlexCard: FlexCard = {
  title: "Pattern Builder",
  trait: "Core Builder",
  tagline: "Sync a profile to generate a scored CP/DSA card.",
  handle: "unsynced profile",
  primaryPlatform: "all",
  photoUrl: "",
  photoSource: "generated",
  photoAlt: "Pattern Builder flex card visual",
  accentColor: "#2fd9f4",
  overallScore: 0,
  rankLabel: "Rookie card",
  metrics: [
    { name: "Speed", score: 0, label: "raw", detail: "No synced submissions yet" },
    { name: "Accuracy", score: 0, label: "raw", detail: "No synced submissions yet" },
    { name: "Consistency", score: 0, label: "raw", detail: "No active days yet" },
    { name: "Power", score: 0, label: "raw", detail: "No difficulty evidence yet" },
    { name: "Brains", score: 0, label: "raw", detail: "No topic evidence yet" },
    { name: "Growth", score: 0, label: "raw", detail: "No rating evidence yet" },
  ],
  badges: ["sync data needed"],
  signatureStats: [
    { label: "Rating", value: "Unrated" },
    { label: "Solved", value: "0" },
    { label: "Top Skill", value: "Pending" },
    { label: "Main Arena", value: "Profile" },
  ],
  source: "deterministic",
};

const dsaPatternChecklist = [
  { label: "Arrays", aliases: ["arrays", "array"] },
  { label: "Strings", aliases: ["strings", "string"] },
  { label: "Hash Table", aliases: ["hash table", "hashmap", "hash map"] },
  { label: "Two Pointers", aliases: ["two pointers"] },
  { label: "Sliding Window", aliases: ["sliding window"] },
  { label: "Binary Search", aliases: ["binary search"] },
  { label: "Trees", aliases: ["trees", "tree"] },
  { label: "Graphs", aliases: ["graphs", "graph"] },
  { label: "Dynamic Programming", aliases: ["dynamic programming", "dp"] },
  { label: "Heap", aliases: ["heap", "priority queue"] },
  { label: "Greedy", aliases: ["greedy"] },
  { label: "Data Structures", aliases: ["data structures", "stack", "queue", "linked list"] },
];

const cpTagChecklist = [
  { label: "Implementation", aliases: ["implementation"], weight: "3x" },
  { label: "Math", aliases: ["math", "number theory", "combinatorics"], weight: "3x" },
  { label: "Greedy", aliases: ["greedy"], weight: "3x" },
  { label: "Constructive", aliases: ["constructive algorithms", "constructive"], weight: "2x" },
  { label: "Binary Search", aliases: ["binary search"], weight: "2x" },
  { label: "Dynamic Programming", aliases: ["dynamic programming", "dp"], weight: "1x" },
  { label: "Graphs", aliases: ["graphs", "graph"], weight: "1x" },
  { label: "Data Structures", aliases: ["data structures"], weight: "1x" },
];

function LeetCodeFocusSection({ analysis }: { analysis: ProfileAnalysisResponse }) {
  const mediumHard = analysis.difficultyAnalysis.mediumSolved + analysis.difficultyAnalysis.hardSolved;
  const mediumHardShare = Math.round(ratioPercent(mediumHard, Math.max(1, analysis.overview.totalSolved)));
  const volumeScore = clampUiScore(Math.round((Math.min(analysis.overview.totalSolved, 450) / 450) * 100));
  const coverageScore = clampUiScore(Math.round(analysis.benchmark.coreCoverage));
  const dsaScore = clampUiScore(Math.round(volumeScore * 0.38 + coverageScore * 0.27 + mediumHardShare * 0.2 + analysis.consistency.score * 0.15));
  const coveredPatterns = dsaPatternChecklist.filter((topic) => topicStatus(analysis, topic.aliases).state !== "gap").length;

  return (
    <section className="grid gap-6 xl:grid-cols-[1.05fr_0.95fr]">
      <div className="rounded-xl border border-orange-300/20 bg-[linear-gradient(135deg,rgba(245,166,35,0.12),rgba(5,5,5,0.34))] p-5">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <SectionHeader icon={Brain} eyebrow="leetcode dsa readout" title="Pattern readiness" />
          <DomainScorePill color="#f5a623" label="DSA score" score={dsaScore} />
        </div>
        <div className="mt-5 grid gap-3 sm:grid-cols-4">
          <DomainStat label="Question volume" value={analysis.overview.totalSolved} detail="Primary DSA signal" color="#f5a623" />
          <DomainStat label="Medium+ hard" value={mediumHard} detail={`${mediumHardShare}% above easy`} color="#ffb454" />
          <DomainStat label="Pattern coverage" value={`${coveredPatterns}/12`} detail={`${coverageScore}% benchmark`} color="#64f4ac" />
          <DomainStat label="Practice rhythm" value={analysis.consistency.activeDays30} detail="Active days, 30d" color="#2fd9f4" />
        </div>
        <div className="mt-5 grid gap-3 md:grid-cols-[0.9fr_1.1fr]">
          <WeightageCard
            items={[
              { label: "Solved volume", value: 38, color: "#f5a623" },
              { label: "Pattern coverage", value: 27, color: "#64f4ac" },
              { label: "Medium/hard depth", value: 20, color: "#ffb454" },
              { label: "Consistency", value: 15, color: "#2fd9f4" },
            ]}
            note="LeetCode analysis intentionally gives problem amount and DSA pattern coverage more weight than contest/rating."
            title="DSA weighting"
          />
          <ModeInsightCard
            color="#f5a623"
            eyebrow="ai dsa coach"
            fallback="AI context will focus only on DSA patterns, solved volume, variety, consistency, and medium/hard conversion."
            insight={analysis.aiInsights[0]}
          />
        </div>
      </div>

      <TopicChecklistPanel
        color="#f5a623"
        items={dsaPatternChecklist.map((topic) => ({
          ...topicStatus(analysis, topic.aliases),
          label: topic.label,
          weight: "DSA",
        }))}
        title="Standard DSA variety"
        subtitle="Coverage across common interview and DSA pattern families."
      />
    </section>
  );
}

function CodeforcesFocusSection({ analysis }: { analysis: ProfileAnalysisResponse }) {
  const codeforcesRating = analysis.ratingAnalysis.byPlatform.find((item) => item.platform === "codeforces");
  const currentRating = codeforcesRating?.currentRating ?? analysis.ratingAnalysis.currentRating ?? null;
  const contestCount = codeforcesRating?.contestCount ?? 0;
  const ratingScore = currentRating ? clampUiScore(Math.round(((currentRating - 800) / 1200) * 100)) : 0;
  const accuracyScore = clampUiScore(Math.round(analysis.overview.acceptanceRate30));
  const cpTagScore = weightedCPTagCoverage(analysis);
  const cpScore = clampUiScore(Math.round(ratingScore * 0.34 + analysis.velocity.score * 0.24 + accuracyScore * 0.2 + cpTagScore * 0.12 + analysis.consistency.score * 0.1));

  return (
    <section className="grid gap-6 xl:grid-cols-[1.05fr_0.95fr]">
      <div className="rounded-xl border border-blue-300/20 bg-[linear-gradient(135deg,rgba(173,198,255,0.13),rgba(5,5,5,0.34))] p-5">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <SectionHeader icon={Target} eyebrow="codeforces cp readout" title="Contest pressure signal" />
          <DomainScorePill color="#adc6ff" label="CP score" score={cpScore} />
        </div>
        <div className="mt-5 grid gap-3 sm:grid-cols-4">
          <DomainStat label="Rating" value={currentRating ?? "Unrated"} detail={`${contestCount} rated events`} color="#adc6ff" />
          <DomainStat label="90d rating" value={analysis.ratingAnalysis.change90Days > 0 ? `+${analysis.ratingAnalysis.change90Days}` : analysis.ratingAnalysis.change90Days} detail={analysis.ratingAnalysis.momentum} color="#ddb7ff" />
          <DomainStat label="Speed" value={`${analysis.velocity.acceptedPerActiveDay30}/day`} detail="Accepted per active day" color="#2fd9f4" />
          <DomainStat label="Accuracy" value={`${analysis.overview.acceptanceRate30}%`} detail="Recent acceptance" color="#64f4ac" />
        </div>
        <div className="mt-5 grid gap-3 md:grid-cols-[0.9fr_1.1fr]">
          <WeightageCard
            items={[
              { label: "Rating/contests", value: 34, color: "#adc6ff" },
              { label: "Speed", value: 24, color: "#2fd9f4" },
              { label: "Accuracy", value: 20, color: "#64f4ac" },
              { label: "CP tags", value: 12, color: "#ffb454" },
              { label: "Consistency", value: 10, color: "#ddb7ff" },
            ]}
            note="Codeforces analysis prioritizes contest pressure: rating, speed, accuracy, and high-frequency CP tags."
            title="CP weighting"
          />
          <ModeInsightCard
            color="#adc6ff"
            eyebrow="ai cp coach"
            fallback="AI context will answer as a competitive-programming coach, prioritizing rating, contests, speed, accuracy, and upsolving."
            insight={analysis.aiInsights[0]}
          />
        </div>
      </div>

      <TopicChecklistPanel
        color="#adc6ff"
        items={cpTagChecklist.map((topic) => ({
          ...topicStatus(analysis, topic.aliases),
          label: topic.label,
          weight: topic.weight,
        }))}
        title="CP priority tags"
        subtitle="Implementation, math, and greedy are weighted highest for Codeforces-style performance."
      />
    </section>
  );
}

function DomainScorePill({
  color,
  label,
  score,
}: {
  color: string;
  label: string;
  score: number;
}) {
  return (
    <div className="rounded-xl border border-white/10 bg-black/25 px-4 py-3 text-right">
      <p className="font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-1 text-4xl font-semibold" style={{ color }}>
        {score}
      </p>
    </div>
  );
}

function DomainStat({
  color,
  detail,
  label,
  value,
}: {
  color: string;
  detail: string;
  label: string;
  value: number | string;
}) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/25 p-3">
      <p className="font-mono text-[9px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-2 text-xl font-semibold" style={{ color }}>{value}</p>
      <p className="mt-1 text-[11px] leading-4 text-muted-foreground">{detail}</p>
    </div>
  );
}

function WeightageCard({
  items,
  note,
  title,
}: {
  items: Array<{ label: string; value: number; color: string }>;
  note: string;
  title: string;
}) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/25 p-4">
      <p className="font-mono text-[10px] uppercase text-tertiary">{title}</p>
      <div className="mt-3 grid gap-2">
        {items.map((item) => (
          <div className="grid grid-cols-[105px_1fr_32px] items-center gap-2" key={item.label}>
            <span className="truncate text-xs text-muted-foreground">{item.label}</span>
            <span className="h-2 overflow-hidden rounded-full bg-white/10">
              <span className="block h-full rounded-full" style={{ width: `${item.value}%`, backgroundColor: item.color }} />
            </span>
            <span className="text-right font-mono text-[9px] text-muted-foreground">{item.value}%</span>
          </div>
        ))}
      </div>
      <p className="mt-3 text-[11px] leading-5 text-muted-foreground">{note}</p>
    </div>
  );
}

function ModeInsightCard({
  color,
  eyebrow,
  fallback,
  insight,
}: {
  color: string;
  eyebrow: string;
  fallback: string;
  insight?: AIInsight;
}) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/25 p-4">
      <div className="flex items-center justify-between gap-3">
        <p className="font-mono text-[10px] uppercase" style={{ color }}>{eyebrow}</p>
        {insight ? (
          <span className="font-mono text-[9px] text-muted-foreground">{insight.confidence}%</span>
        ) : null}
      </div>
      {insight ? (
        <>
          <h3 className="mt-2 text-sm font-semibold">{insight.title}</h3>
          <p className="mt-2 line-clamp-3 text-xs leading-5 text-muted-foreground">{insight.insight}</p>
          <p className="mt-2 border-l pl-3 text-[11px] leading-5 text-muted-foreground" style={{ borderColor: color }}>
            {insight.evidence}
          </p>
        </>
      ) : (
        <p className="mt-2 text-xs leading-5 text-muted-foreground">{fallback}</p>
      )}
    </div>
  );
}

function TopicChecklistPanel({
  color,
  items,
  subtitle,
  title,
}: {
  color: string;
  items: Array<{ label: string; solved: number; expected: number; state: string; weight: string }>;
  subtitle: string;
  title: string;
}) {
  const covered = items.filter((item) => item.state === "covered").length;
  const watched = items.filter((item) => item.state === "watch").length;
  const gaps = items.filter((item) => item.state === "gap").length;

  return (
    <div className="rounded-xl border border-white/10 bg-black/25 p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase" style={{ color }}>{title}</p>
          <h3 className="mt-1 text-xl font-semibold">{covered} covered, {gaps} gaps</h3>
          <p className="mt-2 text-xs leading-5 text-muted-foreground">{subtitle}</p>
        </div>
        <div className="rounded-lg border border-white/10 bg-white/[0.04] px-3 py-2 text-right">
          <p className="text-lg font-semibold" style={{ color }}>{covered}/{items.length}</p>
          <p className="font-mono text-[9px] uppercase text-muted-foreground">{watched} watch</p>
        </div>
      </div>
      <div className="mt-4 grid gap-2 sm:grid-cols-2">
        {items.map((item) => (
          <div className="rounded-lg border border-white/10 bg-black/25 p-3" key={item.label}>
            <div className="flex items-center justify-between gap-2">
              <p className="text-sm font-semibold">{item.label}</p>
              <span className={`rounded-full px-2 py-1 font-mono text-[8px] uppercase ${topicStateClass(item.state)}`}>
                {item.state}
              </span>
            </div>
            <div className="mt-2 flex items-center justify-between gap-3">
              <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-white/10">
                <div
                  className="h-full rounded-full"
                  style={{
                    width: `${Math.min(100, Math.max(6, ratioPercent(item.solved, Math.max(1, item.expected))))}%`,
                    backgroundColor: topicStateColor(item.state, color),
                  }}
                />
              </div>
              <span className="font-mono text-[9px] text-muted-foreground">
                {item.solved}/{item.expected || "-"}
              </span>
            </div>
            <p className="mt-2 font-mono text-[8px] uppercase text-muted-foreground">weight {item.weight}</p>
          </div>
        ))}
      </div>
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
    { label: "Easy", value: analysis.easySolved, color: "#2fd9f4" },
    { label: "Medium", value: analysis.mediumSolved, color: "#adc6ff" },
    { label: "Hard", value: analysis.hardSolved, color: "#ff6b6b" },
    { label: "Unknown", value: analysis.unknownSolved, color: "#6b7280" },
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
          {topRecommendation?.title ?? "Sync more submissions before acting"}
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
  const toneLabel = tone === "strong" ? "reliable" : tone === "weak" ? "watch" : "gap";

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
                    {toneLabel} · {topic.solved}/{topic.expectedSolved} expected
                  </p>
                </div>
                <p className="font-mono text-[11px] text-muted-foreground">{topic.score}</p>
              </div>
              <div className="mt-2 h-2 rounded-full bg-white/10">
                <div
                  className="h-full rounded-full"
                  style={{ width: `${Math.max(8, topic.score)}%`, backgroundColor: color }}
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
            {Math.round(safeBenchmark.coreCoverage)}%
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
                    {topic.importance} · {topic.actualSolved}/{topic.expectedSolved} expected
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
                  {statusLabel(topic.status)}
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
  const expectedSolved = evidenceItem?.expectedSolved ?? benchmarkItem?.expectedSolved ?? signal.topic.expectedSolved;
  const actualSolved = evidenceItem?.actualSolved ?? benchmarkItem?.actualSolved ?? signal.topic.solved;
  const status = evidenceItem?.status ?? benchmarkItem?.status ?? signal.topic.status;
  const reason = evidenceItem?.reason ?? benchmarkItem?.reason ?? signal.topic.reason;
  const solvedDelta = actualSolved - expectedSolved;
  const deltaLabel = solvedDelta > 0 ? `+${solvedDelta}` : String(solvedDelta);

  return (
    <div className="rounded-xl border border-primary/20 bg-[linear-gradient(135deg,rgba(47,217,244,0.10),rgba(5,5,5,0.30))] p-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <SectionHeader icon={SearchCheck} eyebrow={`${signal.groupTitle} evidence`} title={signal.topic.topic} />
        <span className={`rounded-full px-2 py-1 font-mono text-[10px] uppercase ${statusPillClass(status)}`}>
          {statusLabel(status)}
        </span>
      </div>

      <div className="mt-5 grid gap-4 lg:grid-cols-[0.9fr_1.1fr]">
        <div className="grid gap-3 sm:grid-cols-3 lg:grid-cols-1">
          <EvidenceMetric label="solved" value={`${actualSolved}/${expectedSolved}`} />
          <EvidenceMetric label="coverage" value={`${Math.round(coverage)}%`} />
          <EvidenceMetric label="vs expected" value={deltaLabel} />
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
                  <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
                    {platformLabels[item.platform]} · {questionMetaLabel(item)} · {formatShortDate(item.submittedAt)}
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
    source: "deterministic",
  };

  return (
    <div className="rounded-xl border border-white/10 bg-[linear-gradient(135deg,rgba(100,244,172,0.08),rgba(5,5,5,0.32))] p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <SectionHeader icon={Brain} eyebrow="profile readout" title="Strengths, risks, behavior" />
        <span className="rounded-md border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          {safeNarrative.source === "ai" ? "ai generated" : "deterministic"}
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
            Sync more evidence to populate this readout.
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
              AI readout is unavailable. Deterministic recommendations are still shown from synced data.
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
              No recommendations are available yet. Sync more profile data to generate action items.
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

function topicStatus(analysis: ProfileAnalysisResponse, aliases: string[]) {
  const signals = [
    ...analysis.topicAnalysis.strong,
    ...analysis.topicAnalysis.weak,
    ...analysis.topicAnalysis.gaps,
  ];
  const signal = signals.find((item) => topicMatches(item.topic, aliases));
  if (signal) {
    return {
      solved: signal.solved,
      expected: signal.expectedSolved,
      state: statusToTopicState(signal.status),
    };
  }

  const benchmark = analysis.benchmark.topics.find((item) => topicMatches(item.topic, aliases));
  if (benchmark) {
    return {
      solved: benchmark.actualSolved,
      expected: benchmark.expectedSolved,
      state: statusToTopicState(benchmark.status),
    };
  }

  const topTopic = analysis.platformBreakdown
    .flatMap((platform) => platform.topTopics)
    .find((item) => topicMatches(item.name, aliases));
  if (topTopic) {
    return {
      solved: topTopic.solved,
      expected: Math.max(5, topTopic.solved),
      state: topTopic.solved > 0 ? "covered" : "gap",
    };
  }

  return { solved: 0, expected: 5, state: "gap" };
}

function weightedCPTagCoverage(analysis: ProfileAnalysisResponse) {
  let earned = 0;
  let possible = 0;

  for (const topic of cpTagChecklist) {
    const weight = Number.parseInt(topic.weight, 10) || 1;
    const status = topicStatus(analysis, topic.aliases);
    possible += weight;
    if (status.state === "covered") {
      earned += weight;
    } else if (status.state === "watch") {
      earned += weight * 0.5;
    }
  }

  return ratioPercent(earned, possible);
}

function topicMatches(topic: string, aliases: string[]) {
  const normalizedTopic = normalizeTopicName(topic);
  return aliases.some((alias) => {
    const normalizedAlias = normalizeTopicName(alias);
    return normalizedTopic === normalizedAlias || normalizedTopic.includes(normalizedAlias) || normalizedAlias.includes(normalizedTopic);
  });
}

function statusToTopicState(status: string) {
  switch (status) {
    case "ahead":
    case "on_track":
      return "covered";
    case "watch":
    case "weak":
      return "watch";
    default:
      return "gap";
  }
}

function topicStateClass(state: string) {
  switch (state) {
    case "covered":
      return "border border-emerald-300/25 bg-emerald-300/10 text-emerald-200";
    case "watch":
      return "border border-yellow-300/25 bg-yellow-300/10 text-yellow-100";
    default:
      return "border border-red-300/25 bg-red-300/10 text-red-100";
  }
}

function topicStateColor(state: string, fallback: string) {
  switch (state) {
    case "covered":
      return "#64f4ac";
    case "watch":
      return "#ffb454";
    case "gap":
      return "#ff6b6b";
    default:
      return fallback;
  }
}

function ratioPercent(numerator: number, denominator: number) {
  if (denominator <= 0) {
    return 0;
  }
  return Math.round((numerator / denominator) * 100);
}

function clampUiScore(value: number) {
  return Math.max(0, Math.min(100, value));
}

function statusLabel(status: string) {
  return status.replace("_", " ");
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
