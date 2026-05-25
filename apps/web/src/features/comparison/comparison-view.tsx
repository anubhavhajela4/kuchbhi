"use client";

import { Activity, Crown, Sparkles } from "lucide-react";
import { ComparisonResponse, MetricComparison } from "@/types/comparison";
import { ComparisonRadarChart } from "./radar-chart";
import { cn } from "@/lib/utils";
import { difficultyBackgroundColor, difficultyColor } from "@/lib/difficulty";

interface ComparisonViewProps {
  data: ComparisonResponse;
}

function findMetric(data: ComparisonResponse, names: string[]): MetricComparison | undefined {
  const metricComparisons = Array.isArray(data.metricComparisons) ? data.metricComparisons : [];
  return metricComparisons.find((metric) =>
    names.some((name) => metric.metricName.toLowerCase().includes(name.toLowerCase()))
  );
}

function getInitials(name: string): string {
  const trimmed = name.trim();
  if (!trimmed) {
    return "NA";
  }

  return trimmed.slice(0, 2).toUpperCase();
}

function formatDelta(metric: MetricComparison | undefined): string {
  if (!metric) {
    return "-";
  }

  const diff = metric.userAValue - metric.userBValue;
  if (Math.abs(diff) < 0.001) {
    return "Even";
  }

  const value = Math.abs(diff);
  if (metric.userAFormatted.includes("%") || metric.userBFormatted.includes("%")) {
    return `${diff > 0 ? "+" : "-"}${value.toFixed(1)}%`;
  }

  return `${diff > 0 ? "+" : "-"}${Math.round(value)}`;
}

function buildBars(seed: number): number[] {
  const bars = [28, 45, 33, 62, 48, 71, 36, 54, 42, 68, 59, 74, 51, 64, 46];
  const offset = Math.max(0, Math.min(20, Math.round(seed / 10)));
  return bars.map((bar, index) => {
    const swing = index % 2 === 0 ? offset : -Math.round(offset / 2);
    return Math.max(16, Math.min(100, bar + swing));
  });
}

export function ComparisonView({ data }: ComparisonViewProps) {
  const metricComparisons = Array.isArray(data.metricComparisons) ? data.metricComparisons : [];
  const aiInsights = Array.isArray(data.aiInsights) ? data.aiInsights : [];

  const isWinnerA = data.totalScore.winner === "A";
  const isWinnerB = data.totalScore.winner === "B";
  const isTie = data.totalScore.winner === "Tie";

  const totalPointsMetric = findMetric(data, ["total points", "total solved"]);
  const peakMetric = findMetric(data, ["peak", "max rating"]);
  const consistencyMetric = findMetric(data, ["consistency", "acceptance"]);
  const gradeMetric = findMetric(data, ["grade"]);
  const rankMetric = findMetric(data, ["rank"]);

  const easyMetric = findMetric(data, ["easy"]);
  const mediumMetric = findMetric(data, ["medium"]);
  const hardMetric = findMetric(data, ["hard"]);
  const activeMetric = findMetric(data, ["active days", "activity"]);

  const scoreA = data.totalScore.userA || 0;
  const scoreB = data.totalScore.userB || 0;
  const predictedEdge = Math.abs(scoreA - scoreB);

  const barsA = buildBars(scoreA);
  const barsB = buildBars(scoreB);

  const overviewRows = [
    { label: "Total Points", metric: totalPointsMetric },
    { label: "Peak Performance", metric: peakMetric },
    { label: "Consistency", metric: consistencyMetric },
    { label: "Consistency Grade", metric: gradeMetric },
    { label: "Global Rank", metric: rankMetric },
  ];

  return (
    <div className="space-y-8">
      <section className="relative overflow-hidden rounded-2xl border border-white/10 bg-[#0b0f18]/80 px-4 py-8 backdrop-blur-xl md:px-8">
        <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_center,rgba(173,198,255,0.08),transparent_62%)]" />

        <svg
          className="pointer-events-none absolute inset-x-0 top-4 z-[1] hidden h-[260px] w-full md:block"
          viewBox="0 0 1000 260"
          preserveAspectRatio="none"
          aria-hidden="true"
        >
          <defs>
            <linearGradient id="leftToCenter" x1="0%" y1="0%" x2="100%" y2="0%">
              <stop offset="0%" stopColor="rgba(59,130,246,0.7)" />
              <stop offset="100%" stopColor="rgba(173,198,255,0.2)" />
            </linearGradient>
            <linearGradient id="rightToCenter" x1="0%" y1="0%" x2="100%" y2="0%">
              <stop offset="0%" stopColor="rgba(168,85,247,0.7)" />
              <stop offset="100%" stopColor="rgba(221,183,255,0.2)" />
            </linearGradient>
          </defs>

          <path d="M225 20 C330 20, 395 52, 500 80" fill="none" stroke="url(#leftToCenter)" strokeWidth="2" strokeLinecap="round" className="compare-flow-primary compare-flow-top" />
          <path d="M225 128 C330 128, 395 100, 500 80" fill="none" stroke="url(#leftToCenter)" strokeWidth="2" strokeLinecap="round" className="compare-flow-primary compare-flow-bottom" />
          <path d="M775 20 C670 20, 605 52, 500 80" fill="none" stroke="url(#rightToCenter)" strokeWidth="2" strokeLinecap="round" className="compare-flow-secondary compare-flow-top" />
          <path d="M775 128 C670 128, 605 100, 500 80" fill="none" stroke="url(#rightToCenter)" strokeWidth="2" strokeLinecap="round" className="compare-flow-secondary compare-flow-bottom" />
        </svg>

        <div className="relative z-10 grid grid-cols-1 items-center gap-8 md:grid-cols-[1fr_auto_1fr]">
          <div className={cn("flex flex-col items-center gap-4 text-center", !isWinnerA && !isTie && "opacity-80")}>
            <div className="relative">
              <div className="absolute -inset-4 rounded-3xl bg-primary/20 blur-2xl" />
              <div className="relative flex h-28 w-28 items-center justify-center rounded-2xl border-2 border-primary bg-[#111727] text-2xl font-semibold text-primary shadow-[0_0_36px_rgba(173,198,255,0.28)]">
                {getInitials(data.userA)}
              </div>
            </div>
            <div>
              <p className="text-xl font-semibold text-primary">{data.userA}</p>
              <p className="mt-1 text-[10px] tracking-[0.16em] text-primary/80 uppercase">Score {scoreA}</p>
            </div>
          </div>

          <div className="relative mx-auto flex flex-col items-center">
            <div className="compare-void-core relative flex h-28 w-28 items-center justify-center rounded-full border border-white/10">
              <div className="compare-void-halo absolute -inset-3 rounded-full" />
              <div className="compare-void-inner absolute inset-[8px] rounded-full" />
              <span className="relative z-10 text-xl font-semibold tracking-wider text-white/90">VS</span>
            </div>
            <p className="mt-3 text-[9px] tracking-[0.15em] text-tertiary uppercase">Predicted Edge</p>
            <p className="font-semibold text-white">{predictedEdge} pts</p>
          </div>

          <div className={cn("flex flex-col items-center gap-4 text-center", !isWinnerB && !isTie && "opacity-80")}>
            <div className="relative">
              <div className="absolute -inset-4 rounded-3xl bg-secondary/20 blur-2xl" />
              <div className="relative flex h-28 w-28 items-center justify-center rounded-2xl border-2 border-secondary bg-[#111727] text-2xl font-semibold text-secondary shadow-[0_0_36px_rgba(221,183,255,0.26)]">
                {getInitials(data.userB)}
              </div>
            </div>
            <div>
              <p className="text-xl font-semibold text-secondary">{data.userB}</p>
              <p className="mt-1 text-[10px] tracking-[0.16em] text-secondary/80 uppercase">Score {scoreB}</p>
            </div>
          </div>
        </div>

        <div className="relative z-10 mx-auto mt-7 max-w-2xl rounded-xl border border-white/10 bg-[#0f1524]/80 p-3 text-center">
          <p className="text-[10px] tracking-[0.18em] text-muted-foreground uppercase">Outcome</p>
          <p className="mt-1 text-sm text-white md:text-base">
            {isTie
              ? "This duel is currently even across measured metrics."
              : isWinnerA
              ? `${data.userA} currently leads the matchup.`
              : `${data.userB} currently leads the matchup.`}
          </p>
        </div>
      </section>

      <section className="overflow-hidden rounded-2xl border border-white/10 bg-[#0a0f18]/80 backdrop-blur-xl">
        <div className="border-b border-white/10 px-5 py-4">
          <h3 className="text-[11px] font-semibold tracking-[0.18em] text-muted-foreground uppercase">Overview</h3>
        </div>

        <div className="divide-y divide-white/10">
          {overviewRows.map((row) => (
            <div key={row.label} className="grid grid-cols-1 items-center gap-2 px-5 py-4 md:grid-cols-[1fr_220px_1fr] md:gap-4">
              <p className="text-center text-lg font-semibold text-primary">{row.metric?.userAFormatted ?? "-"}</p>
              <p className="text-center text-xs text-muted-foreground">{row.label}</p>
              <div className="flex items-center justify-center gap-2">
                <p className="text-lg font-semibold text-secondary">{row.metric?.userBFormatted ?? "-"}</p>
                <span className="rounded border border-white/15 bg-white/5 px-2 py-0.5 text-[10px] text-tertiary">
                  {formatDelta(row.metric)}
                </span>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className="overflow-hidden rounded-2xl border border-white/10 bg-[#0a0f18]/80 backdrop-blur-xl">
        <div className="border-b border-white/10 px-5 py-4">
          <h3 className="text-[11px] font-semibold tracking-[0.18em] text-muted-foreground uppercase">Detailed Metric Breakdown</h3>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full min-w-[720px] border-collapse text-sm">
            <thead>
              <tr className="bg-[#0f1626] text-[10px] tracking-[0.16em] text-muted-foreground uppercase">
                <th className="px-5 py-3 text-left">Metric</th>
                <th className="px-5 py-3 text-center">{data.userA}</th>
                <th className="px-5 py-3 text-center">{data.userB}</th>
                <th className="px-5 py-3 text-center">Difference</th>
                <th className="px-5 py-3 text-right">Advantage</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/10">
              {metricComparisons.map((metric) => {
                const isA = metric.winner === "A";
                const isB = metric.winner === "B";
                const isMetricTie = metric.winner === "Tie";

                return (
                  <tr key={metric.metricName} className="bg-transparent transition-colors hover:bg-white/5">
                    <td className="px-5 py-3 text-white">
                      <p>{metric.metricName}</p>
                      {metric.explanation && <p className="mt-1 text-xs text-muted-foreground">{metric.explanation}</p>}
                    </td>
                    <td className={cn("px-5 py-3 text-center font-semibold", isA ? "text-primary" : "text-white/70")}>{metric.userAFormatted}</td>
                    <td className={cn("px-5 py-3 text-center font-semibold", isB ? "text-secondary" : "text-white/70")}>{metric.userBFormatted}</td>
                    <td className="px-5 py-3 text-center text-xs text-tertiary">{formatDelta(metric)}</td>
                    <td className="px-5 py-3 text-right text-xs">
                      {isMetricTie ? (
                        <span className="rounded border border-white/15 bg-white/5 px-2 py-1 text-muted-foreground">Even</span>
                      ) : (
                        <span
                          className={cn(
                            "rounded border px-2 py-1 font-semibold uppercase",
                            isA
                              ? "border-primary/30 bg-primary/10 text-primary"
                              : "border-secondary/30 bg-secondary/10 text-secondary"
                          )}
                        >
                          {isA ? data.userA : data.userB}
                        </span>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>

      <section className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <div className="rounded-2xl border border-primary/20 bg-[#0b1220]/80 p-5 backdrop-blur-xl">
          <div className="mb-5 flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Activity className="h-4 w-4 text-primary" />
              <h3 className="text-[11px] font-semibold tracking-[0.18em] text-muted-foreground uppercase">Recent Activity</h3>
            </div>
            <p className="text-xs text-primary">{data.userA}</p>
          </div>

          <div className="mb-4 grid grid-cols-3 gap-3 text-xs">
            <div>
              <p className="text-[10px] text-muted-foreground uppercase">Solved</p>
              <p className="text-base font-semibold text-white">{totalPointsMetric?.userAFormatted ?? "-"}</p>
            </div>
            <div>
              <p className="text-[10px] text-muted-foreground uppercase">Active Days</p>
              <p className="text-base font-semibold text-white">{activeMetric?.userAFormatted ?? "-"}</p>
            </div>
            <div>
              <p className="text-[10px] text-muted-foreground uppercase">Acceptance</p>
              <p className="text-base font-semibold text-white">{consistencyMetric?.userAFormatted ?? "-"}</p>
            </div>
          </div>

          <div className="flex h-16 items-end gap-1">
            {barsA.map((value, index) => (
              <div
                key={`a-${index}`}
                className="flex-1 rounded-t-sm bg-gradient-to-t from-primary to-primary/30"
                style={{ height: `${value}%` }}
              />
            ))}
          </div>
        </div>

        <div className="rounded-2xl border border-secondary/20 bg-[#101023]/80 p-5 backdrop-blur-xl">
          <div className="mb-5 flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Activity className="h-4 w-4 text-secondary" />
              <h3 className="text-[11px] font-semibold tracking-[0.18em] text-muted-foreground uppercase">Recent Activity</h3>
            </div>
            <p className="text-xs text-secondary">{data.userB}</p>
          </div>

          <div className="mb-4 grid grid-cols-3 gap-3 text-xs">
            <div>
              <p className="text-[10px] text-muted-foreground uppercase">Solved</p>
              <p className="text-base font-semibold text-white">{totalPointsMetric?.userBFormatted ?? "-"}</p>
            </div>
            <div>
              <p className="text-[10px] text-muted-foreground uppercase">Active Days</p>
              <p className="text-base font-semibold text-white">{activeMetric?.userBFormatted ?? "-"}</p>
            </div>
            <div>
              <p className="text-[10px] text-muted-foreground uppercase">Acceptance</p>
              <p className="text-base font-semibold text-white">{consistencyMetric?.userBFormatted ?? "-"}</p>
            </div>
          </div>

          <div className="flex h-16 items-end gap-1">
            {barsB.map((value, index) => (
              <div
                key={`b-${index}`}
                className="flex-1 rounded-t-sm bg-gradient-to-t from-secondary to-secondary/30"
                style={{ height: `${value}%` }}
              />
            ))}
          </div>
        </div>
      </section>

      <section className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <div className="rounded-2xl border border-white/10 bg-[#0a0f18]/80 p-5 backdrop-blur-xl">
          <div className="mb-6 flex items-center justify-between">
            <h3 className="text-[11px] font-semibold tracking-[0.18em] text-muted-foreground uppercase">Shared Capability Analysis</h3>
            <div className="flex gap-4 text-[10px] uppercase">
              <span className="inline-flex items-center gap-1.5 text-primary">
                <span className="h-2 w-2 rounded-sm bg-primary" />
                {data.userA}
              </span>
              <span className="inline-flex items-center gap-1.5 text-secondary">
                <span className="h-2 w-2 rounded-sm bg-secondary" />
                {data.userB}
              </span>
            </div>
          </div>

          <ComparisonRadarChart userA={data.userA} userB={data.userB} scores={data.categoryScores} />
        </div>

        <div className="space-y-4 rounded-2xl border border-white/10 bg-[#0a0f18]/80 p-5 backdrop-blur-xl">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-tertiary" />
            <h3 className="text-[11px] font-semibold tracking-[0.18em] text-muted-foreground uppercase">AI Insights</h3>
          </div>

          {data.winnerHighlights && (
            <div className="rounded-xl border border-tertiary/30 bg-tertiary/10 p-3 text-xs text-white">
              <p className="mb-1 inline-flex items-center gap-1 text-[10px] tracking-[0.15em] text-tertiary uppercase">
                <Crown className="h-3.5 w-3.5" /> Winner Highlight
              </p>
              <p>{data.winnerHighlights}</p>
            </div>
          )}

          {aiInsights.length > 0 ? (
            <div className="space-y-3">
              {aiInsights.slice(0, 3).map((insight) => (
                <div key={insight.title} className="rounded-xl border border-white/10 bg-[#10172a] p-3">
                  <p className="text-xs font-semibold text-primary">{insight.title}</p>
                  <p className="mt-1 text-xs text-muted-foreground">{insight.insight}</p>
                  <p className="mt-2 text-[10px] text-tertiary">{insight.evidence}</p>
                </div>
              ))}
            </div>
          ) : (
            <p className="text-xs text-muted-foreground">No AI insight items available for this comparison.</p>
          )}

          {data.narrative && (
            <div className="rounded-xl border border-primary/30 bg-primary/10 p-3 text-xs text-white">
              <p className="mb-1 text-[10px] tracking-[0.15em] text-primary uppercase">Narrative Report</p>
              <p>{data.narrative}</p>
            </div>
          )}

          <div className="grid grid-cols-3 gap-2 border-t border-white/10 pt-3 text-[10px] uppercase">
            <div
              className="rounded-lg border border-white/10 p-2"
              style={{ backgroundColor: difficultyBackgroundColor("Easy"), borderColor: `${difficultyColor("Easy")}33` }}
            >
              <p style={{ color: difficultyColor("Easy") }}>Easy</p>
              <p className="mt-1 text-white">
                {easyMetric?.userAFormatted ?? "-"} / {easyMetric?.userBFormatted ?? "-"}
              </p>
            </div>
            <div
              className="rounded-lg border border-white/10 p-2"
              style={{ backgroundColor: difficultyBackgroundColor("Medium"), borderColor: `${difficultyColor("Medium")}33` }}
            >
              <p style={{ color: difficultyColor("Medium") }}>Medium</p>
              <p className="mt-1 text-white">
                {mediumMetric?.userAFormatted ?? "-"} / {mediumMetric?.userBFormatted ?? "-"}
              </p>
            </div>
            <div
              className="rounded-lg border border-white/10 p-2"
              style={{ backgroundColor: difficultyBackgroundColor("Hard"), borderColor: `${difficultyColor("Hard")}33` }}
            >
              <p style={{ color: difficultyColor("Hard") }}>Hard</p>
              <p className="mt-1 text-white">
                {hardMetric?.userAFormatted ?? "-"} / {hardMetric?.userBFormatted ?? "-"}
              </p>
            </div>
          </div>
        </div>
      </section>

      <section className="rounded-2xl border border-white/10 bg-[#090e17]/70 p-4 text-center text-[10px] tracking-[0.15em] text-muted-foreground uppercase">
        Precision performance analytics for competitive programming profiles
      </section>
    </div>
  );
}
