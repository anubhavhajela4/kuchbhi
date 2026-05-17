"use client";

import { Swords, Zap, Award, Flame, Star, Lightbulb, MessageSquare, Crown } from "lucide-react";
import { ComparisonResponse } from "@/types/comparison";
import { ComparisonRadarChart } from "./radar-chart";
import { cn } from "@/lib/utils";

interface ComparisonViewProps {
  data: ComparisonResponse;
}

export function ComparisonView({ data }: ComparisonViewProps) {
  const isWinnerA = data.totalScore.winner === "A";
  const isWinnerB = data.totalScore.winner === "B";
  const isTie = data.totalScore.winner === "Tie";

  // Safely extract metrics for quick summary
  const getMetricValues = (namePattern: string) => {
    const metric = data.metricComparisons.find((m) =>
      m.metricName.toLowerCase().includes(namePattern.toLowerCase())
    );
    return {
      valA: metric ? metric.userAValue : 0,
      valB: metric ? metric.userBValue : 0,
      formattedA: metric ? metric.userAFormatted : "0",
      formattedB: metric ? metric.userBFormatted : "0",
    };
  };

  const rating = getMetricValues("Current Rating");
  const maxRating = getMetricValues("Max Rating");
  const solved = getMetricValues("Total Solved");
  const easy = getMetricValues("Easy Solved");
  const medium = getMetricValues("Medium Solved");
  const hard = getMetricValues("Hard Solved");
  const acceptance = getMetricValues("Acceptance Rate");
  const activeDays = getMetricValues("Active Days");

  // Calculate battle margin/progress bar
  const scoreA = data.totalScore.userA || 0;
  const scoreB = data.totalScore.userB || 0;
  const totalPoints = scoreA + scoreB;
  const progressA = totalPoints > 0 ? (scoreA / totalPoints) * 100 : 50;
  const progressB = 100 - progressA;

  // Initials for avatar fallbacks
  const getInitials = (name: string) => name.substring(0, 2).toUpperCase();

  return (
    <div className="w-full max-w-6xl mx-auto space-y-8 animate-in fade-in slide-in-from-bottom-8 duration-700">
      
      {/* Winner Banner / Battle Result */}
      <section className="relative overflow-hidden rounded-xl border border-primary/20 bg-gradient-to-r from-primary/5 via-[#0e0e0e]/90 to-secondary/5 p-6 md:p-8 backdrop-blur-xl">
        <div className="absolute top-3 right-4 flex items-center gap-1.5 px-3 py-1 bg-primary/10 border border-primary/20 rounded-full z-20">
          <span className="w-1.5 h-1.5 rounded-full bg-primary animate-pulse"></span>
          <span className="font-mono text-[9px] font-bold text-primary tracking-widest uppercase">AI SCOUTING ENGINE ENABLED</span>
        </div>
        <div className="flex flex-col md:flex-row items-center justify-around gap-8 relative z-10">
          
          {/* Challenger A */}
          <div className={cn(
            "text-center space-y-3 p-6 rounded-xl bg-[#0a0a0a]/40 border backdrop-blur-md transition-all duration-300 w-full md:w-64 relative",
            isWinnerA ? "border-primary shadow-[0_0_30px_rgba(173,198,255,0.2)] scale-[1.03]" : "border-white/5 opacity-60"
          )}>
            {isWinnerA && (
              <div className="absolute -top-3 -right-3 w-8 h-8 rounded-full bg-gradient-to-br from-yellow-400 to-amber-500 flex items-center justify-center border border-yellow-300 shadow-[0_0_15px_rgba(251,191,36,0.6)] animate-bounce">
                <Crown className="w-4 h-4 text-black font-bold fill-yellow-950" />
              </div>
            )}
            <div className={cn(
              "w-20 h-20 mx-auto rounded-full overflow-hidden border-2 flex items-center justify-center font-display font-bold text-2xl bg-gradient-to-br",
              isWinnerA ? "border-primary from-primary/30 to-primary/5 text-primary" : "border-white/10 from-white/10 to-transparent text-white/40"
            )}>
              {getInitials(data.userA)}
            </div>
            <div>
              <h2 className="font-display text-xl font-bold text-white tracking-tight">{data.userA}</h2>
              <p className="font-mono text-xs text-primary/70 mt-1">SCORE: {scoreA}</p>
            </div>
            {isWinnerA && (
              <div className="inline-block px-3 py-0.5 bg-primary text-primary-foreground rounded-full text-[10px] font-bold tracking-wider uppercase font-mono">
                WINNER
              </div>
            )}
          </div>

          {/* Mid Battle Result Text */}
          <div className="text-center space-y-2 max-w-xs w-full">
            <p className="font-mono text-xs text-white/40 tracking-widest uppercase">BATTLE RESULT</p>
            <h3 className="text-lg font-bold text-tertiary">
              {isTie ? (
                "It's a dead heat!"
              ) : isWinnerA ? (
                `${data.userA} leads by ${scoreA - scoreB} pts`
              ) : (
                `${data.userB} leads by ${scoreB - scoreA} pts`
              )}
            </h3>
            
            <div className="w-full h-1.5 bg-[#201f1f] rounded-full overflow-hidden flex mt-4 border border-white/5">
              <div className="h-full bg-primary transition-all duration-500" style={{ width: `${progressA}%` }}></div>
              <div className="h-full bg-secondary transition-all duration-500" style={{ width: `${progressB}%` }}></div>
            </div>

            {data.winnerHighlights && !isTie && (
              <div className="mt-4 p-3 bg-tertiary/10 border border-tertiary/20 rounded-lg text-center backdrop-blur-md animate-in fade-in slide-in-from-top-4 duration-500">
                <p className="text-[9px] font-mono font-bold text-tertiary tracking-widest uppercase mb-1 flex items-center justify-center gap-1">
                  <Crown className="w-3.5 h-3.5 text-yellow-400 fill-yellow-400 shrink-0" /> CHAMPION INTEL
                </p>
                <p className="text-[11px] text-white/80 leading-relaxed italic">
                  {data.winnerHighlights}
                </p>
              </div>
            )}
          </div>

          {/* Challenger B */}
          <div className={cn(
            "text-center space-y-3 p-6 rounded-xl bg-[#0a0a0a]/40 border backdrop-blur-md transition-all duration-300 w-full md:w-64 relative",
            isWinnerB ? "border-secondary shadow-[0_0_30px_rgba(221,183,255,0.2)] scale-[1.03]" : "border-white/5 opacity-60"
          )}>
            {isWinnerB && (
              <div className="absolute -top-3 -left-3 w-8 h-8 rounded-full bg-gradient-to-br from-yellow-400 to-amber-500 flex items-center justify-center border border-yellow-300 shadow-[0_0_15px_rgba(251,191,36,0.6)] animate-bounce">
                <Crown className="w-4 h-4 text-black font-bold fill-yellow-950" />
              </div>
            )}
            <div className={cn(
              "w-20 h-20 mx-auto rounded-full overflow-hidden border-2 flex items-center justify-center font-display font-bold text-2xl bg-gradient-to-br",
              isWinnerB ? "border-secondary from-secondary/30 to-secondary/5 text-secondary" : "border-white/10 from-white/10 to-transparent text-white/40"
            )}>
              {getInitials(data.userB)}
            </div>
            <div>
              <h2 className="font-display text-xl font-bold text-white tracking-tight">{data.userB}</h2>
              <p className="font-mono text-xs text-secondary/70 mt-1">SCORE: {scoreB}</p>
            </div>
            {isWinnerB && (
              <div className="inline-block px-3 py-0.5 bg-secondary text-secondary-foreground rounded-full text-[10px] font-bold tracking-wider uppercase font-mono">
                WINNER
              </div>
            )}
          </div>

        </div>

        {/* Dynamic decorative backdrop glows */}
        <div className="absolute -top-20 -left-20 w-48 h-48 bg-primary/10 blur-[100px] rounded-full pointer-events-none" />
        <div className="absolute -bottom-20 -right-20 w-48 h-48 bg-secondary/10 blur-[100px] rounded-full pointer-events-none" />
      </section>

      {/* Quick Summary Cards */}
      <section className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 p-5 rounded-xl flex justify-between items-center transition-all duration-300 hover:border-white/10">
          <div>
            <p className="text-[10px] font-mono font-semibold tracking-wider text-muted-foreground uppercase mb-1">CURRENT RATING</p>
            <p className="font-mono text-xl font-bold text-primary">
              {rating.formattedA !== "0" ? rating.formattedA : "Unrated"}
              <span className="text-xs text-muted-foreground ml-2 font-normal">vs {rating.formattedB !== "0" ? rating.formattedB : "Unrated"}</span>
            </p>
          </div>
          <Swords className="w-8 h-8 text-primary/30" />
        </div>

        <div className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 p-5 rounded-xl flex justify-between items-center transition-all duration-300 hover:border-white/10">
          <div>
            <p className="text-[10px] font-mono font-semibold tracking-wider text-muted-foreground uppercase mb-1">MAX RATING</p>
            <p className="font-mono text-xl font-bold text-primary">
              {maxRating.formattedA !== "0" ? maxRating.formattedA : "Unrated"}
              <span className="text-xs text-muted-foreground ml-2 font-normal">vs {maxRating.formattedB !== "0" ? maxRating.formattedB : "Unrated"}</span>
            </p>
          </div>
          <Award className="w-8 h-8 text-primary/30" />
        </div>

        <div className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 p-5 rounded-xl flex justify-between items-center border-l-2 border-l-primary transition-all duration-300 hover:border-white/10">
          <div>
            <p className="text-[10px] font-mono font-semibold tracking-wider text-muted-foreground uppercase mb-1">TOTAL SOLVED</p>
            <p className="font-mono text-xl font-bold text-primary">
              {solved.formattedA}
              <span className="text-xs text-muted-foreground ml-2 font-normal">vs {solved.formattedB}</span>
            </p>
          </div>
          <Star className="w-8 h-8 text-primary/30" />
        </div>
      </section>

      {/* Main Comparison Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        
        {/* Core Metric Battle Table */}
        <div className="lg:col-span-2 bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 rounded-xl overflow-hidden shadow-xl">
          <div className="p-4 border-b border-white/5 bg-[#131313]/50 flex justify-between items-center">
            <h3 className="text-xs font-mono font-bold tracking-wider text-white">CORE METRIC BATTLE</h3>
            <div className="flex gap-4 text-[10px] font-mono font-bold tracking-wider">
              <span className="text-primary uppercase">{data.userA}</span>
              <span className="text-muted-foreground">VS</span>
              <span className="text-secondary uppercase">{data.userB}</span>
            </div>
          </div>
          
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="bg-[#0e0e0e]">
                  <th className="px-4 py-2 text-[10px] font-mono tracking-widest text-muted-foreground border-b border-white/5 uppercase">Category</th>
                  <th className="px-4 py-2 text-[10px] font-mono tracking-widest text-muted-foreground border-b border-white/5 text-center uppercase">{data.userA}</th>
                  <th className="px-4 py-2 text-[10px] font-mono tracking-widest text-muted-foreground border-b border-white/5 text-center uppercase">{data.userB}</th>
                  <th className="px-4 py-2 text-[10px] font-mono tracking-widest text-muted-foreground border-b border-white/5 text-right uppercase">Winner</th>
                </tr>
              </thead>
              <tbody className="text-xs">
                {data.metricComparisons.map((metric, i) => {
                  const isA = metric.winner === "A";
                  const isB = metric.winner === "B";
                  const isTie = metric.winner === "Tie";

                  return (
                    <tr key={i} className="hover:bg-white/5 transition-colors border-b border-white/5 last:border-b-0">
                      <td className="px-4 py-3">
                        <div className="text-white/90 font-semibold">{metric.metricName}</div>
                        {metric.explanation && (
                          <p className="text-[10px] text-muted-foreground mt-0.5 max-w-sm md:max-w-md leading-relaxed">
                            {metric.explanation}
                          </p>
                        )}
                      </td>
                      <td className={cn(
                        "px-4 py-3 text-center font-mono font-semibold",
                        isA ? "text-primary" : "text-white/40"
                      )}>
                        {metric.userAFormatted}
                      </td>
                      <td className={cn(
                        "px-4 py-3 text-center font-mono font-semibold",
                        isB ? "text-secondary" : "text-white/40"
                      )}>
                        {metric.userBFormatted}
                      </td>
                      <td className={cn(
                        "px-4 py-3 text-right font-mono font-bold",
                        isA ? "text-tertiary" : isB ? "text-secondary" : "text-white/40"
                      )}>
                        {isTie ? "TIE" : isA ? data.userA : data.userB}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>

        {/* Side Panel: Difficulty Split */}
        <div className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 rounded-xl p-5 flex flex-col justify-between shadow-xl">
          <h3 className="text-xs font-mono font-bold tracking-wider text-white mb-6 uppercase">DIFFICULTY COMPARATIVE SPLIT</h3>
          
          <div className="flex-1 flex flex-col justify-center gap-6">
            
            {/* Easy Solves */}
            <div className="space-y-1.5">
              <div className="flex justify-between text-[10px] font-mono font-bold tracking-wider text-muted-foreground">
                <span>EASY</span>
                <span>{easy.formattedA} / {easy.formattedB}</span>
              </div>
              <div className="h-2 bg-[#201f1f] rounded-full overflow-hidden flex border border-white/5">
                <div className="h-full bg-tertiary" style={{ width: `${easy.valA + easy.valB > 0 ? (easy.valA / (easy.valA + easy.valB)) * 100 : 50}%` }}></div>
                <div className="h-full bg-tertiary/20" style={{ width: `${easy.valA + easy.valB > 0 ? (easy.valB / (easy.valA + easy.valB)) * 100 : 50}%` }}></div>
              </div>
            </div>

            {/* Medium Solves */}
            <div className="space-y-1.5">
              <div className="flex justify-between text-[10px] font-mono font-bold tracking-wider text-muted-foreground">
                <span>MEDIUM</span>
                <span>{medium.formattedA} / {medium.formattedB}</span>
              </div>
              <div className="h-2 bg-[#201f1f] rounded-full overflow-hidden flex border border-white/5">
                <div className="h-full bg-primary" style={{ width: `${medium.valA + medium.valB > 0 ? (medium.valA / (medium.valA + medium.valB)) * 100 : 50}%` }}></div>
                <div className="h-full bg-primary/20" style={{ width: `${medium.valA + medium.valB > 0 ? (medium.valB / (medium.valA + medium.valB)) * 100 : 50}%` }}></div>
              </div>
            </div>

            {/* Hard Solves */}
            <div className="space-y-1.5">
              <div className="flex justify-between text-[10px] font-mono font-bold tracking-wider text-muted-foreground">
                <span>HARD</span>
                <span>{hard.formattedA} / {hard.formattedB}</span>
              </div>
              <div className="h-2 bg-[#201f1f] rounded-full overflow-hidden flex border border-white/5">
                <div className="h-full bg-secondary" style={{ width: `${hard.valA + hard.valB > 0 ? (hard.valA / (hard.valA + hard.valB)) * 100 : 50}%` }}></div>
                <div className="h-full bg-secondary/20" style={{ width: `${hard.valA + hard.valB > 0 ? (hard.valB / (hard.valA + hard.valB)) * 100 : 50}%` }}></div>
              </div>
            </div>

          </div>

          {/* AI Insight Snippet */}
          {data.aiInsights && data.aiInsights.length > 0 && (
            <div className="mt-6 p-3 bg-[#131313]/60 rounded border border-white/5 text-[11px] text-muted-foreground italic flex items-start gap-2">
              <Lightbulb className="w-4 h-4 text-tertiary shrink-0 mt-0.5" />
              <span>{data.aiInsights[0].insight}</span>
            </div>
          )}

        </div>

      </div>

      {/* Radar & Achievements Section */}
      <section className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        
        {/* Skill strength Radar Chart */}
        <div className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 rounded-xl p-5 shadow-xl flex flex-col justify-between">
          <div className="flex justify-between items-center mb-6">
            <h3 className="text-xs font-mono font-bold tracking-wider text-white uppercase">SKILL STRENGTH RADAR</h3>
            <div className="flex gap-4 font-mono text-[10px] font-bold">
              <div className="flex items-center gap-1.5">
                <div className="w-2 h-2 rounded-full bg-primary"></div>
                <span className="text-muted-foreground uppercase">{data.userA}</span>
              </div>
              <div className="flex items-center gap-1.5">
                <div className="w-2 h-2 rounded-full bg-secondary"></div>
                <span className="text-muted-foreground uppercase">{data.userB}</span>
              </div>
            </div>
          </div>
          
          <ComparisonRadarChart userA={data.userA} userB={data.userB} scores={data.categoryScores} />
        </div>

        {/* Achievements / Badges & Milestones */}
        <div className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 rounded-xl p-5 shadow-xl">
          <h3 className="text-xs font-mono font-bold tracking-wider text-white mb-6 uppercase">BADGES & MILESTONES</h3>
          
          <div className="space-y-4">
            
            {/* Grandmaster Badge */}
            <div className="p-4 bg-[#131313]/40 rounded border border-white/5 flex items-center gap-4 transition-colors hover:bg-white/5">
              <div className="w-10 h-10 rounded bg-tertiary/10 flex items-center justify-center border border-tertiary/20">
                <Award className="w-5 h-5 text-tertiary" />
              </div>
              <div className="flex-1">
                <h4 className="text-sm font-semibold text-white">Elite Performer</h4>
                <p className="text-xs text-muted-foreground">Rating higher than 1800 on a platform.</p>
              </div>
              <div className="flex -space-x-2">
                {rating.valA >= 1800 && (
                  <div className="w-6 h-6 rounded-full border border-[#131313] bg-primary/20 flex items-center justify-center text-[9px] font-bold text-primary uppercase" title={data.userA}>
                    {getInitials(data.userA)}
                  </div>
                )}
                {rating.valB >= 1800 && (
                  <div className="w-6 h-6 rounded-full border border-[#131313] bg-secondary/20 flex items-center justify-center text-[9px] font-bold text-secondary uppercase" title={data.userB}>
                    {getInitials(data.userB)}
                  </div>
                )}
              </div>
            </div>

            {/* Speed Demon / High Accuracy */}
            <div className="p-4 bg-[#131313]/40 rounded border border-white/5 flex items-center gap-4 transition-colors hover:bg-white/5">
              <div className="w-10 h-10 rounded bg-primary/10 flex items-center justify-center border border-primary/20">
                <Zap className="w-5 h-5 text-primary" />
              </div>
              <div className="flex-1">
                <h4 className="text-sm font-semibold text-white">High Efficiency</h4>
                <p className="text-xs text-muted-foreground">Acceptance rate higher than 70%.</p>
              </div>
              <div className="flex -space-x-2">
                {acceptance.valA >= 70 && (
                  <div className="w-6 h-6 rounded-full border border-[#131313] bg-primary/20 flex items-center justify-center text-[9px] font-bold text-primary uppercase" title={data.userA}>
                    {getInitials(data.userA)}
                  </div>
                )}
                {acceptance.valB >= 70 && (
                  <div className="w-6 h-6 rounded-full border border-[#131313] bg-secondary/20 flex items-center justify-center text-[9px] font-bold text-secondary uppercase" title={data.userB}>
                    {getInitials(data.userB)}
                  </div>
                )}
              </div>
            </div>

            {/* Consistency / Streak Badge */}
            <div className="p-4 bg-[#131313]/40 rounded border border-white/5 flex items-center gap-4 transition-colors hover:bg-white/5">
              <div className="w-10 h-10 rounded bg-secondary/10 flex items-center justify-center border border-secondary/20">
                <Flame className="w-5 h-5 text-secondary animate-pulse" />
              </div>
              <div className="flex-1">
                <h4 className="text-sm font-semibold text-white">Consistency Champ</h4>
                <p className="text-xs text-muted-foreground">Active days count higher than 15 in the last month.</p>
              </div>
              <div className="flex -space-x-2">
                {activeDays.valA >= 15 && (
                  <div className="w-6 h-6 rounded-full border border-[#131313] bg-primary/20 flex items-center justify-center text-[9px] font-bold text-primary uppercase" title={data.userA}>
                    {getInitials(data.userA)}
                  </div>
                )}
                {activeDays.valB >= 15 && (
                  <div className="w-6 h-6 rounded-full border border-[#131313] bg-secondary/20 flex items-center justify-center text-[9px] font-bold text-secondary uppercase" title={data.userB}>
                    {getInitials(data.userB)}
                  </div>
                )}
              </div>
            </div>

          </div>
        </div>

      </section>

      {/* AI Insights Full Block */}
      {data.aiInsights && data.aiInsights.length > 0 && (
        <section className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 rounded-xl p-5 shadow-xl relative overflow-hidden">
          <div className="absolute top-0 left-0 w-1 h-full bg-gradient-to-b from-primary via-tertiary to-secondary" />
          <h3 className="text-xs font-mono font-bold tracking-wider text-white flex items-center gap-2 mb-6 uppercase">
            <MessageSquare className="w-4 h-4 text-primary shrink-0" /> AI COACH NARRATIVE CLASH
          </h3>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            {data.aiInsights.map((insight, i) => (
              <div key={i} className="space-y-2 p-3 bg-[#131313]/40 rounded border border-white/5">
                <h4 className="text-xs font-mono font-bold text-primary uppercase tracking-wide">{insight.title}</h4>
                <p className="text-muted-foreground text-xs leading-relaxed">{insight.insight}</p>
                <div className="text-[10px] font-mono font-bold text-tertiary bg-tertiary/10 inline-block px-2 py-0.5 rounded uppercase mt-2">
                  {insight.evidence}
                </div>
              </div>
            ))}
          </div>
        </section>
      )}

      {/* AI Scouting Narrative Report */}
      {data.narrative && (
        <section className="bg-gradient-to-br from-[#0e0e0e]/95 via-[#0c0c0c]/95 to-[#131313]/90 border border-primary/20 rounded-xl p-6 shadow-2xl relative overflow-hidden">
          <div className="absolute top-0 left-0 w-full h-[2px] bg-gradient-to-r from-primary via-tertiary to-secondary" />
          <h3 className="text-xs font-mono font-bold tracking-wider text-white flex items-center gap-2 mb-4 uppercase">
            <Swords className="w-4 h-4 text-primary animate-pulse" /> TACTICAL MATCHUP STRENGTHS & WEAKNESSES REPORT
          </h3>
          <p className="text-xs md:text-sm text-white/80 leading-relaxed max-w-4xl">
            {data.narrative}
          </p>
          <div className="mt-4 flex items-center gap-2 text-[10px] font-mono text-muted-foreground">
            <span className="w-2 h-2 rounded-full bg-tertiary animate-pulse"></span>
            <span>SCENARIO METRIC MATCHUPS GENERATED AND REVIEWED BY DEEP AI ANALYSIS</span>
          </div>
        </section>
      )}

    </div>
  );
}
