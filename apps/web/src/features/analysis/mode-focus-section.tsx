"use client";

import { Brain, Target } from "lucide-react";

import type {
  AIInsight,
  ModeFocusAnalysis,
  ModeFocusChecklistItem,
  ModeFocusStat,
  ModeFocusWeight,
  ProfileAnalysisResponse,
} from "@/types/api";

export function LeetCodeFocusSection({ analysis }: { analysis: ProfileAnalysisResponse }) {
  return (
    <ModeFocusSection
      analysis={analysis}
      color="#f5a623"
      eyebrow="leetcode dsa readout"
      insightEyebrow="ai dsa coach"
      insightFallback="AI context will use the backend DSA metrics and synced LeetCode evidence when available."
      subtitle="Coverage across common interview and DSA pattern families."
      title="Pattern readiness"
      weightTitle="DSA weighting"
    />
  );
}

export function CodeforcesFocusSection({ analysis }: { analysis: ProfileAnalysisResponse }) {
  return (
    <ModeFocusSection
      analysis={analysis}
      color="#adc6ff"
      eyebrow="codeforces cp readout"
      insightEyebrow="ai cp coach"
      insightFallback="AI context will use the backend CP metrics and synced Codeforces evidence when available."
      subtitle="Backend-selected topic signals for this platform mode."
      title="Contest pressure signal"
      weightTitle="CP weighting"
    />
  );
}

function ModeFocusSection({
  analysis,
  color,
  eyebrow,
  insightEyebrow,
  insightFallback,
  subtitle,
  title,
  weightTitle,
}: {
  analysis: ProfileAnalysisResponse;
  color: string;
  eyebrow: string;
  insightEyebrow: string;
  insightFallback: string;
  subtitle: string;
  title: string;
  weightTitle: string;
}) {
  const focus = analysis.modeFocus ?? emptyModeFocus(analysis.mode);

  return (
    <section className="grid gap-6 xl:grid-cols-[1.05fr_0.95fr]">
      <div
        className="rounded-xl border p-5"
        style={{
          borderColor: `${color}33`,
          background: `linear-gradient(135deg, ${color}20, rgba(5,5,5,0.34))`,
        }}
      >
        <div className="flex flex-wrap items-start justify-between gap-4">
          <FocusSectionHeader color={color} icon={analysis.mode === "leetcode" ? Brain : Target} eyebrow={eyebrow} title={title} />
          <DomainScorePill color={color} label={focus.mode === "leetcode" ? "DSA score" : "CP score"} score={focus.score} />
        </div>
        <div className="mt-5 grid gap-3 sm:grid-cols-4">
          {focus.stats.map((stat) => (
            <DomainStat
              color={statColor(stat.id, color)}
              detail={statDetail(stat)}
              key={stat.id}
              label={statLabel(stat.id)}
              value={stat.value}
            />
          ))}
        </div>
        <div className="mt-5 grid gap-3 md:grid-cols-[0.9fr_1.1fr]">
          <WeightageCard color={color} items={focus.weights} title={weightTitle} />
          <ModeInsightCard color={color} eyebrow={insightEyebrow} fallback={insightFallback} insight={analysis.aiInsights[0]} />
        </div>
      </div>

      <TopicChecklistPanel color={color} items={focus.checklist} subtitle={subtitle} title="Topic coverage" />
    </section>
  );
}

function FocusSectionHeader({
  color,
  eyebrow,
  icon: Icon,
  title,
}: {
  color: string;
  eyebrow: string;
  icon: typeof Brain;
  title: string;
}) {
  return (
    <div className="flex items-start gap-3">
      <div className="flex h-9 w-9 items-center justify-center rounded-md border bg-black/25" style={{ borderColor: `${color}40`, color }}>
        <Icon className="h-4 w-4" aria-hidden="true" />
      </div>
      <div>
        <p className="font-mono text-[11px] uppercase" style={{ color }}>{eyebrow}</p>
        <h2 className="mt-1 text-xl font-semibold">{title}</h2>
      </div>
    </div>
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
  color,
  items,
  title,
}: {
  color: string;
  items: ModeFocusWeight[];
  title: string;
}) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/25 p-4">
      <p className="font-mono text-[10px] uppercase" style={{ color }}>{title}</p>
      <div className="mt-3 grid gap-2">
        {items.map((item) => (
          <div className="grid grid-cols-[105px_1fr_32px] items-center gap-2" key={item.id}>
            <span className="truncate text-xs text-muted-foreground">{weightLabel(item.id)}</span>
            <span className="h-2 overflow-hidden rounded-full bg-white/10">
              <span
                className="block h-full rounded-full"
                style={{ width: `${item.weight}%`, backgroundColor: weightColor(item.id, color) }}
              />
            </span>
            <span className="text-right font-mono text-[9px] text-muted-foreground">{item.weight}%</span>
          </div>
        ))}
      </div>
      <p className="mt-3 text-[11px] leading-5 text-muted-foreground">
        Rendered from backend weights, so the frontend only displays the scoring model.
      </p>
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
  items: ModeFocusChecklistItem[];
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
        {items.map((item) => {
          const coverage = ratioPercent(item.solved, Math.max(1, item.expected));

          return (
            <div className="rounded-lg border border-white/10 bg-black/25 p-3" key={item.id}>
              <div className="flex items-center justify-between gap-2">
                <p className="text-sm font-semibold">{item.label}</p>
                <span className={`rounded-full px-2 py-1 font-mono text-[8px] uppercase ${topicStateClass(item.state)}`}>
                  {topicStateLabel(item.state)}
                </span>
              </div>
              <div className="mt-2 flex items-center justify-between gap-3">
                <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-white/10">
                  <div
                    className="h-full rounded-full"
                    style={{
                      width: `${Math.min(100, Math.max(6, coverage))}%`,
                      backgroundColor: topicStateColor(item.state, color),
                    }}
                  />
                </div>
                <span className="font-mono text-[9px] text-muted-foreground">
                  {formatTopicCoverage(coverage)}
                </span>
              </div>
              <p className="mt-2 font-mono text-[8px] uppercase text-muted-foreground">weight {item.weight}x</p>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function emptyModeFocus(mode: string): ModeFocusAnalysis {
  return {
    mode,
    score: 0,
    stats: [],
    weights: [],
    checklist: [],
  };
}

function statLabel(id: string) {
  const labels: Record<string, string> = {
    accuracy: "Accuracy",
    medium_hard: "Medium+ hard",
    pattern_coverage: "Pattern coverage",
    practice_rhythm: "Practice rhythm",
    question_volume: "Question volume",
    rating: "Rating",
    rating_90d: "90d rating",
    speed: "Speed",
  };
  return labels[id] ?? humanizeID(id);
}

function statDetail(stat: ModeFocusStat) {
  return humanizeID(stat.context);
}

function statColor(id: string, fallback: string) {
  const colors: Record<string, string> = {
    accuracy: "#64f4ac",
    medium_hard: "#ffb454",
    pattern_coverage: "#64f4ac",
    practice_rhythm: "#2fd9f4",
    question_volume: "#f5a623",
    rating: "#adc6ff",
    rating_90d: "#ddb7ff",
    speed: "#2fd9f4",
  };
  return colors[id] ?? fallback;
}

function weightLabel(id: string) {
  const labels: Record<string, string> = {
    accuracy: "Accuracy",
    consistency: "Consistency",
    cp_tags: "CP tags",
    medium_hard_depth: "Medium/hard",
    pattern_coverage: "Pattern coverage",
    rating_contests: "Rating/contests",
    solved_volume: "Solved volume",
    speed: "Speed",
  };
  return labels[id] ?? humanizeID(id);
}

function weightColor(id: string, fallback: string) {
  const colors: Record<string, string> = {
    accuracy: "#64f4ac",
    consistency: "#ddb7ff",
    cp_tags: "#ffb454",
    medium_hard_depth: "#ffb454",
    pattern_coverage: "#64f4ac",
    rating_contests: "#adc6ff",
    solved_volume: "#f5a623",
    speed: "#2fd9f4",
  };
  return colors[id] ?? fallback;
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

function topicStateLabel(state: string) {
  switch (state) {
    case "covered":
      return "Strong";
    case "watch":
      return "Mid";
    default:
      return "Weak";
  }
}

function formatTopicCoverage(value: number) {
  if (value >= 100) {
    return "100%+";
  }
  return `${Math.max(0, Math.round(value))}%`;
}

function ratioPercent(numerator: number, denominator: number) {
  if (denominator <= 0) {
    return 0;
  }
  return Math.round((numerator / denominator) * 100);
}

function humanizeID(value: string) {
  return value.replace(/_/g, " ");
}
