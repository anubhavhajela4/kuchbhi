"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import {
  ArrowLeft,
  BookOpenCheck,
  CalendarDays,
  CheckCircle2,
  Clock3,
  ExternalLink,
  PlayCircle,
  Sparkles,
  Target,
} from "lucide-react";

import { KineticLoader } from "@/components/kinetic-loader";
import { platformColors, platformLabels } from "@/features/dashboard/constants";
import { apiGet, apiPatch } from "@/lib/api";
import { difficultyBackgroundColor, difficultyColor } from "@/lib/difficulty";
import type {
  StudyPlanCompletionResponse,
  StudyPlanHistoryDay,
  StudyPlanHistoryResponse,
  StudyPlanItem,
  StudyPlanResponse,
  StudyPlanVideo,
} from "@/types/api";

type StudyPlanTab = "today" | "history";

const emptyPlan: StudyPlanResponse = {
  generatedAt: "",
  date: "",
  focusTopic: "Pending sync",
  focusSummary: "The planner needs synced platform data before it can generate today's work.",
  microLesson: {
    coreIdea: "",
    whenToUse: "",
    commonTrap: "",
    miniExample: "",
    checklist: [],
  },
  reason: "Connect and sync Codeforces or LeetCode to generate a personalized plan.",
  keyPoints: [],
  difficultyBand: "pending",
  dataConfidence: "low",
  recentVariety: {
    windowSize: 0,
    avoidedTopics: [],
    topicMix: [],
    summary: "No recent solved history is available yet.",
  },
  selectionLogic: [],
  items: [],
  videos: [],
  coachNotes: [],
};

export function StudyPlanView() {
  const [plan, setPlan] = useState<StudyPlanResponse | null>(null);
  const [history, setHistory] = useState<StudyPlanHistoryDay[]>([]);
  const [activeTab, setActiveTab] = useState<StudyPlanTab>("today");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [updatingItemID, setUpdatingItemID] = useState<string | null>(null);

  useEffect(() => {
    async function loadPlan() {
      try {
        setLoading(true);
        setError(null);
        const [today, past] = await Promise.all([
          apiGet<StudyPlanResponse>("/study-plan/today"),
          apiGet<StudyPlanHistoryResponse>("/study-plan/history?days=7"),
        ]);
        setPlan(today);
        setHistory(past.days);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to load study plan");
        setPlan(null);
      } finally {
        setLoading(false);
      }
    }

    void loadPlan();
  }, []);

  const safePlan = plan ?? emptyPlan;
  const totalMinutes = useMemo(
    () => safePlan.items.reduce((sum, item) => sum + item.estimatedMinutes, 0),
    [safePlan.items],
  );
  const completedCount = safePlan.items.filter((item) => item.completedAt).length;

  async function toggleCompletion(item: StudyPlanItem) {
    if (!plan || updatingItemID) {
      return;
    }

    const completed = !item.completedAt;
    try {
      setUpdatingItemID(item.id);
      setActionError(null);
      const response = await apiPatch<StudyPlanCompletionResponse, { completed: boolean }>(
        `/study-plan/questions/${encodeURIComponent(item.id)}/completion`,
        { completed },
      );
      setPlan({
        ...plan,
        items: plan.items.map((current) =>
          current.id === item.id
            ? { ...current, completedAt: response.completedAt }
            : current,
        ),
      });
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "Failed to update completion");
    } finally {
      setUpdatingItemID(null);
    }
  }

  if (loading) {
    return <KineticLoader />;
  }

  if (error) {
    return (
      <main className="min-h-screen bg-background px-6 py-8 text-foreground">
        <div className="mx-auto max-w-5xl rounded-lg border border-red-400/20 bg-red-500/5 p-6">
          <p className="font-mono text-xs uppercase text-red-300">study plan failed</p>
          <h1 className="mt-3 text-3xl font-semibold">Unable to load today&apos;s plan</h1>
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
      <section className="border-b border-white/10 bg-[linear-gradient(135deg,rgba(47,217,244,0.14),rgba(5,5,5,0.96)_40%,rgba(221,183,255,0.12))] px-5 py-5">
        <div className="mx-auto grid max-w-7xl gap-5 lg:grid-cols-[minmax(0,1fr)_390px] lg:items-end">
          <div>
            <Link
              className="inline-flex items-center gap-2 text-sm text-muted-foreground transition hover:text-primary"
              href="/dashboard"
            >
              <ArrowLeft className="h-4 w-4" aria-hidden="true" />
              Dashboard
            </Link>
            <p className="mt-5 font-mono text-[11px] uppercase text-tertiary">
              daily study plan
            </p>
            <h1 className="mt-3 text-4xl font-semibold md:text-5xl">
              Today: {safePlan.focusTopic}
            </h1>
            <p className="mt-4 max-w-2xl text-sm leading-6 text-muted-foreground">
              {safePlan.reason}
            </p>
          </div>
          <HeroPlanCard completedCount={completedCount} plan={safePlan} totalMinutes={totalMinutes} />
        </div>
      </section>

      <section className="mx-auto grid max-w-7xl gap-6 px-5 py-6">
        {actionError ? (
          <div className="rounded-lg border border-red-400/20 bg-red-500/5 p-3 text-sm text-red-200">
            {actionError}
          </div>
        ) : null}

        {safePlan.items.length === 0 ? (
          <EmptyPlanPanel />
        ) : (
          <>
            <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
              <SignalCard color="#2fd9f4" label="Progress" value={`${completedCount}/${safePlan.items.length}`} detail="Questions completed today" />
              <SignalCard color="#ddb7ff" label="Difficulty band" value={safePlan.difficultyBand} detail="From analysis service" />
              <SignalCard color="#64f4ac" label="Session load" value={`${totalMinutes}m`} detail="Estimated focused time" />
              <SignalCard color="#ffb454" label="Confidence" value={safePlan.dataConfidence} detail="Based on synced evidence" />
            </div>

            <StudyPlanTabs activeTab={activeTab} historyCount={history.length} onChange={setActiveTab} />

            {activeTab === "today" ? (
              <div className="grid gap-5 xl:grid-cols-[minmax(0,1.35fr)_minmax(340px,0.85fr)] xl:items-start">
                <div className="grid gap-4">
                  <RecommendedQuestionsPanel
                    completedCount={completedCount}
                    items={safePlan.items}
                    onToggleCompletion={toggleCompletion}
                    updatingItemID={updatingItemID}
                  />
                  <VideoPanel videos={safePlan.videos} />
                </div>
                <div className="grid gap-4 xl:sticky xl:top-5">
                  <TopicBriefPanel plan={safePlan} />
                  <CoachNotesPanel notes={safePlan.coachNotes} />
                </div>
              </div>
            ) : (
              <StudyPlanHistoryPanel days={history} />
            )}
          </>
        )}
      </section>
    </main>
  );
}

function HeroPlanCard({
  completedCount,
  plan,
  totalMinutes,
}: {
  completedCount: number;
  plan: StudyPlanResponse;
  totalMinutes: number;
}) {
  return (
    <div className="study-plan-appear rounded-lg border border-white/10 bg-black/35 p-4 shadow-glow">
      <div className="grid grid-cols-3 border-b border-white/10 pb-4">
        <HeroMetric icon={CalendarDays} label="date" value={formatPlanDate(plan.date)} />
        <HeroMetric icon={Target} label="topic" value={shorten(plan.focusTopic, 14)} />
        <HeroMetric icon={Clock3} label="done" value={`${completedCount}/${plan.items.length}`} />
      </div>
      <div className="mt-4 rounded-lg border border-primary/20 bg-primary/10 p-4">
        <div className="flex items-center gap-2">
          <Sparkles className="h-4 w-4 text-primary" aria-hidden="true" />
          <p className="font-mono text-[10px] uppercase text-primary">planner basis</p>
        </div>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          {totalMinutes > 0 ? `${totalMinutes} minutes of focused practice.` : "Sync a profile to generate focused practice."}
        </p>
      </div>
    </div>
  );
}

function StudyPlanTabs({
  activeTab,
  historyCount,
  onChange,
}: {
  activeTab: StudyPlanTab;
  historyCount: number;
  onChange: (tab: StudyPlanTab) => void;
}) {
  const tabs: Array<{ value: StudyPlanTab; label: string; detail: string }> = [
    { value: "today", label: "Today", detail: "Current plan" },
    { value: "history", label: "Past days", detail: `${historyCount} saved` },
  ];

  return (
    <div className="inline-grid w-fit grid-cols-2 rounded-lg border border-white/10 bg-black/30 p-1">
      {tabs.map((tab) => (
        <button
          className={`rounded-md px-4 py-2 text-left transition ${
            activeTab === tab.value
              ? "bg-primary text-primary-foreground shadow-glow"
              : "text-muted-foreground hover:bg-white/[0.04] hover:text-foreground"
          }`}
          key={tab.value}
          onClick={() => onChange(tab.value)}
          type="button"
        >
          <span className="block text-sm font-semibold">{tab.label}</span>
          <span className="block font-mono text-[9px] uppercase opacity-75">{tab.detail}</span>
        </button>
      ))}
    </div>
  );
}

function StudyPlanHistoryPanel({ days }: { days: StudyPlanHistoryDay[] }) {
  return (
    <section className="study-plan-panel rounded-xl border border-white/10 bg-black/30 p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <SectionHeader icon={CalendarDays} eyebrow="past day questions" title="Completion history" />
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          last 7 days
        </span>
      </div>

      <div className="mt-5 grid gap-3">
        {days.length ? (
          days.map((day) => (
            <div className="rounded-lg border border-white/10 bg-black/25 p-4" key={day.date}>
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <p className="font-mono text-[10px] uppercase text-tertiary">{formatPlanDate(day.date)}</p>
                  <h3 className="mt-1 text-lg font-semibold">{day.focusTopic}</h3>
                </div>
                <span className="rounded-full border border-primary/20 bg-primary/10 px-2 py-1 font-mono text-[10px] uppercase text-primary">
                  {day.completedCount}/{day.totalCount} done
                </span>
              </div>
              <div className="mt-4 grid gap-2 md:grid-cols-3">
                {day.items.map((item) => {
                  const platformColor = platformColors[item.platform] ?? "#c8d3ff";

                  return (
                    <a
                      className={`rounded-lg border p-3 transition hover:-translate-y-0.5 ${
                        item.completed
                          ? "border-emerald-300/25 bg-emerald-300/[0.06]"
                          : "border-white/10 bg-white/[0.03] hover:border-primary/30"
                      }`}
                      href={item.url}
                      key={item.id}
                      rel="noreferrer"
                      target="_blank"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono text-[9px] uppercase" style={{ color: platformColor }}>
                          {platformLabels[item.platform] ?? item.platform}
                        </span>
                        <span className={`rounded-full px-2 py-1 font-mono text-[8px] uppercase ${
                          item.completed
                            ? "border border-emerald-300/25 bg-emerald-300/10 text-emerald-200"
                            : "border border-red-300/25 bg-red-300/10 text-red-100"
                        }`}>
                          {item.completed ? "done" : "missed"}
                        </span>
                      </div>
                      <p className="mt-2 line-clamp-2 text-sm font-semibold">{item.title}</p>
                      <p className="mt-2 font-mono text-[9px] uppercase text-muted-foreground">
                        {item.stage} · {item.topic}
                      </p>
                    </a>
                  );
                })}
              </div>
            </div>
          ))
        ) : (
          <p className="rounded-lg border border-white/10 bg-white/[0.03] p-4 text-sm leading-6 text-muted-foreground">
            Past study plans will appear here after the scheduler or daily plan page has generated snapshots for previous dates.
          </p>
        )}
      </div>
    </section>
  );
}

function HeroMetric({
  icon: Icon,
  label,
  value,
}: {
  icon: typeof CalendarDays;
  label: string;
  value: string;
}) {
  return (
    <div className="border-r border-white/10 px-3 last:border-r-0">
      <Icon className="h-4 w-4 text-primary" aria-hidden="true" />
      <p className="mt-3 font-mono text-[10px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-1 text-sm font-semibold">{value}</p>
    </div>
  );
}

function SignalCard({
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
    <div className="study-plan-panel relative min-h-32 overflow-hidden rounded-lg border border-white/10 bg-black/30 p-4">
      <div className="absolute inset-x-0 top-0 h-1" style={{ backgroundColor: color }} />
      <p className="font-mono text-[11px] uppercase text-muted-foreground">{label}</p>
      <p className="mt-3 text-3xl font-semibold capitalize" style={{ color }}>
        {value}
      </p>
      <p className="mt-2 text-sm text-muted-foreground">{detail}</p>
    </div>
  );
}

function RecommendedQuestionsPanel({
  completedCount,
  items,
  onToggleCompletion,
  updatingItemID,
}: {
  completedCount: number;
  items: StudyPlanItem[];
  onToggleCompletion: (item: StudyPlanItem) => void;
  updatingItemID: string | null;
}) {
  return (
    <section className="study-plan-panel rounded-xl border border-cyan-300/15 bg-[linear-gradient(135deg,rgba(47,217,244,0.09),rgba(5,5,5,0.28))] p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <SectionHeader icon={Target} eyebrow="recommended questions" title="Today's problem set" />
        <div className="rounded-lg border border-cyan-300/20 bg-cyan-300/10 px-3 py-2 text-right">
          <p className="font-mono text-[10px] uppercase text-cyan-100">completed</p>
          <p className="mt-1 text-lg font-semibold text-cyan-100">{completedCount}/{items.length}</p>
        </div>
      </div>
      <div className="mt-5 grid gap-3">
        {items.map((item, index) => (
          <ProblemPlanCard
            index={index}
            isUpdating={updatingItemID === item.id}
            item={item}
            key={item.id}
            onToggleCompletion={onToggleCompletion}
          />
        ))}
      </div>
    </section>
  );
}

function ProblemPlanCard({
  index,
  isUpdating,
  item,
  onToggleCompletion,
}: {
  index: number;
  isUpdating: boolean;
  item: StudyPlanItem;
  onToggleCompletion: (item: StudyPlanItem) => void;
}) {
  const color = stageColor(item.stage);
  const platformColor = platformColors[item.platform] ?? "#c8d3ff";
  const difficulty = difficultyLabel(item);
  const isDone = Boolean(item.completedAt);

  return (
    <article
      className={`study-plan-question-card group rounded-lg border bg-black/30 p-4 transition duration-300 hover:-translate-y-0.5 hover:bg-white/[0.035] ${
        isDone ? "border-emerald-300/30" : "border-white/10"
      }`}
      style={{ borderLeftColor: isDone ? "#64f4ac" : color }}
    >
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex min-w-0 items-center gap-4">
          <div
            className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg border text-sm font-semibold"
            style={{ borderColor: isDone ? "#64f4ac" : color, color: isDone ? "#64f4ac" : color }}
          >
            {isDone ? <CheckCircle2 className="h-5 w-5" aria-hidden="true" /> : index + 1}
          </div>
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <span className="rounded-full px-2 py-1 font-mono text-[10px] uppercase" style={{ backgroundColor: `${color}1f`, color }}>
                {item.stage}
              </span>
              <span
                className="rounded-full px-2 py-1 font-mono text-[10px] uppercase"
                style={{ backgroundColor: `${platformColor}1f`, color: platformColor }}
              >
                {platformLabels[item.platform] ?? item.platform}
              </span>
              <span
                className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase"
                style={{
                  backgroundColor: difficultyBackgroundColor(difficulty),
                  borderColor: `${difficultyColor(difficulty, "#ffffff")}22`,
                  color: difficultyColor(difficulty, "rgb(156 163 175)"),
                }}
              >
                {difficulty}
              </span>
            </div>
            <h2 className={`mt-2 truncate text-xl font-semibold ${isDone ? "text-muted-foreground line-through" : ""}`}>
              {item.title}
            </h2>
            <p className="mt-1 text-sm leading-6 text-muted-foreground">{item.teaches}</p>
            <div className="mt-3 flex flex-wrap gap-2">
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
                {item.topic}
              </span>
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
                {item.estimatedMinutes}m
              </span>
            </div>
          </div>
        </div>
        <div className="flex shrink-0 flex-wrap items-center gap-2">
          <button
            className={`inline-flex items-center gap-2 rounded-lg border px-3 py-2 text-sm font-semibold transition ${
              isDone
                ? "border-emerald-300/30 bg-emerald-300/10 text-emerald-200"
                : "border-white/10 bg-white/[0.04] text-muted-foreground hover:border-primary/30 hover:text-primary"
            }`}
            disabled={isUpdating}
            onClick={() => onToggleCompletion(item)}
            type="button"
          >
            <CheckCircle2 className="h-4 w-4" aria-hidden="true" />
            {isUpdating ? "Saving" : isDone ? "Done" : "Mark done"}
          </button>
          <a
            className="inline-flex items-center gap-2 rounded-lg border border-primary/25 bg-primary/10 px-3 py-2 text-sm font-semibold text-primary transition hover:border-primary/50 hover:bg-primary/15"
            href={item.url}
            rel="noreferrer"
            target="_blank"
          >
            Open
            <ExternalLink className="h-4 w-4" aria-hidden="true" />
          </a>
        </div>
      </div>
    </article>
  );
}

function TopicBriefPanel({ plan }: { plan: StudyPlanResponse }) {
  const lesson = plan.microLesson;

  return (
    <section className="study-plan-panel overflow-hidden rounded-xl border border-primary/20 bg-[linear-gradient(135deg,rgba(47,217,244,0.10),rgba(5,5,5,0.30))] p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <SectionHeader icon={BookOpenCheck} eyebrow="topic micro-lesson" title={plan.focusTopic} />
        <span className="rounded-full border border-primary/20 bg-primary/10 px-2 py-1 font-mono text-[10px] uppercase text-primary">
          focus topic
        </span>
      </div>
      <p className="mt-4 text-sm leading-6 text-muted-foreground">{plan.focusSummary}</p>
      <div className="mt-4 grid gap-3">
        <LessonLine label="Core idea" value={lesson.coreIdea} />
        <LessonLine label="Use when" value={lesson.whenToUse} />
        <LessonLine label="Trap" value={lesson.commonTrap} />
        <LessonLine label="Mini example" value={lesson.miniExample} />
      </div>
      {lesson.checklist.length ? (
        <div className="mt-4 grid gap-2">
          {lesson.checklist.map((point) => (
            <div className="flex gap-2 rounded-lg border border-white/10 bg-black/20 p-3" key={point}>
              <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
              <p className="text-xs leading-5 text-muted-foreground">{point}</p>
            </div>
          ))}
        </div>
      ) : null}
      <div className="mt-4 rounded-lg border border-amber-300/20 bg-amber-300/[0.07] p-4">
        <p className="font-mono text-[10px] uppercase text-muted-foreground">session rule</p>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          Solve in order. If the warm-up takes more than 25 minutes, review the video first and restart the core problem later.
        </p>
      </div>
    </section>
  );
}

function LessonLine({ label, value }: { label: string; value: string }) {
  if (!value) {
    return null;
  }

  return (
    <div className="rounded-lg border border-white/10 bg-black/20 p-3 transition hover:border-primary/25 hover:bg-white/[0.03]">
      <p className="font-mono text-[10px] uppercase text-tertiary">{label}</p>
      <p className="mt-1 text-sm leading-6 text-muted-foreground">{value}</p>
    </div>
  );
}

function CoachNotesPanel({ notes }: { notes: string[] }) {
  return (
    <section className="study-plan-panel rounded-xl border border-purple-300/20 bg-purple-300/[0.06] p-5">
      <SectionHeader icon={Sparkles} eyebrow="coach notes" title="Personal signals" />
      <div className="mt-4 grid gap-3">
        {notes.length ? (
          notes.map((note) => (
            <div className="rounded-lg border border-white/10 bg-black/25 p-3" key={note}>
              <p className="text-sm leading-6 text-muted-foreground">{note}</p>
            </div>
          ))
        ) : (
          <p className="rounded-lg border border-white/10 bg-black/25 p-3 text-sm leading-6 text-muted-foreground">
            AI notes are unavailable right now. The plan still uses deterministic analysis signals from synced data.
          </p>
        )}
      </div>
    </section>
  );
}

function VideoPanel({ videos }: { videos: StudyPlanVideo[] }) {
  return (
    <section className="study-plan-panel rounded-xl border border-rose-300/15 bg-[linear-gradient(135deg,rgba(244,114,182,0.08),rgba(5,5,5,0.28))] p-5">
      <SectionHeader icon={PlayCircle} eyebrow="recommended videos" title="Watch before practice" />
      <div className="mt-4 grid gap-3 md:grid-cols-3">
        {videos.length ? (
          videos.map((video) => (
            <a
              className="study-plan-video-card group rounded-lg border border-white/10 bg-white/[0.03] p-4 transition duration-300 hover:-translate-y-0.5 hover:border-rose-300/35 hover:bg-rose-300/[0.06]"
              href={video.url}
              key={`${video.channel}-${video.title}`}
              rel="noreferrer"
              target="_blank"
            >
              <div className="flex items-center gap-2">
                <PlayCircle className="h-4 w-4 text-rose-200 transition group-hover:scale-110" aria-hidden="true" />
                <p className="font-mono text-[10px] uppercase text-rose-100">{video.channel}</p>
              </div>
              <h3 className="mt-3 text-base font-semibold">{video.title}</h3>
              <p className="mt-3 text-xs leading-5 text-muted-foreground">{video.reason}</p>
            </a>
          ))
        ) : (
          <p className="rounded-lg border border-white/10 bg-white/[0.03] p-4 text-sm text-muted-foreground md:col-span-3">
            Videos will appear after the planner identifies a focus topic.
          </p>
        )}
      </div>
    </section>
  );
}

function EmptyPlanPanel() {
  return (
    <div className="rounded-lg border border-white/10 bg-black/30 p-6">
      <SectionHeader icon={Target} eyebrow="no plan yet" title="Sync a profile first" />
      <p className="mt-4 max-w-2xl text-sm leading-6 text-muted-foreground">
        The study plan needs LeetCode or Codeforces activity so it can detect weak topics, choose a difficulty band, and pick useful daily questions.
      </p>
      <Link
        className="mt-5 inline-flex items-center gap-2 rounded-lg border border-primary/25 bg-primary/10 px-4 py-2 text-sm font-semibold text-primary transition hover:border-primary/50"
        href="/dashboard"
      >
        Go to dashboard
        <ExternalLink className="h-4 w-4" aria-hidden="true" />
      </Link>
    </div>
  );
}

function SectionHeader({
  eyebrow,
  icon: Icon,
  title,
}: {
  eyebrow: string;
  icon: typeof BookOpenCheck;
  title: string;
}) {
  return (
    <div className="flex items-start gap-3">
      <div className="flex h-9 w-9 items-center justify-center rounded-lg border border-primary/20 bg-primary/10 text-primary">
        <Icon className="h-4 w-4" aria-hidden="true" />
      </div>
      <div>
        <p className="font-mono text-[11px] uppercase text-tertiary">{eyebrow}</p>
        <h2 className="mt-1 text-xl font-semibold">{title}</h2>
      </div>
    </div>
  );
}

function stageColor(stage: string) {
  switch (stage.toLowerCase()) {
    case "warm-up":
      return "#64f4ac";
    case "core":
      return "#2fd9f4";
    case "stretch":
      return "#ddb7ff";
    default:
      return "#c8d3ff";
  }
}

function difficultyLabel(item: StudyPlanItem) {
  if (item.platform === "codeforces" && item.rating) {
    return `${item.rating} rated`;
  }
  if (item.rating && item.difficulty !== String(item.rating)) {
    return `${item.difficulty} · ${item.rating}`;
  }
  return item.difficulty;
}

function formatPlanDate(value: string) {
  if (!value) {
    return "today";
  }
  const parsed = new Date(`${value}T00:00:00`);
  if (Number.isNaN(parsed.getTime())) {
    return value;
  }
  return parsed.toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

function shorten(value: string, maxLength: number) {
  if (value.length <= maxLength) {
    return value;
  }
  return `${value.slice(0, Math.max(0, maxLength - 1))}...`;
}
