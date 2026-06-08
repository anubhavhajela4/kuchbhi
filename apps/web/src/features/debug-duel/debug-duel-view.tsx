"use client";

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import {
  Brain,
  Crown,
  Flame,
  Loader2,
  Play,
  RefreshCw,
  Shield,
  Swords,
  Trophy,
  XCircle,
  Zap,
} from "lucide-react";

import { apiBaseUrl, apiDelete, apiGet, apiPost } from "@/lib/api";
import { getAuthToken } from "@/lib/auth-session";
import type {
  DebugDuelChallenge,
  DebugDuelJoinResponse,
  DebugDuelLeaderboardEntry,
  DebugDuelMatchSnapshot,
  DebugDuelOption,
  DebugDuelPlayer,
  DebugDuelQueueEntry,
  DebugDuelRound,
  DebugDuelStateResponse,
  DebugDuelSubmitResponse,
} from "@/types/api";

type WebSocketEvent = {
  type: string;
  matchId?: string;
  eventId: string;
  ts: string;
  data?: unknown;
};

type DebugDuelStage = "lobby" | "queue" | "arena" | "result";
type OpponentMode = "auto" | "live" | "computer";

export function DebugDuelView() {
  const [stage, setStage] = useState<DebugDuelStage>("lobby");
  const [questions, setQuestions] = useState<DebugDuelChallenge[]>([]);
  const [leaderboard, setLeaderboard] = useState<DebugDuelLeaderboardEntry[]>([]);
  const [queue, setQueue] = useState<DebugDuelQueueEntry | null>(null);
  const [match, setMatch] = useState<DebugDuelMatchSnapshot | null>(null);
  const [language, setLanguage] = useState("cpp");
  const [opponentMode, setOpponentMode] = useState<OpponentMode>("auto");
  const [loading, setLoading] = useState(true);
  const [joining, setJoining] = useState(false);
  const [submittingOption, setSubmittingOption] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [socketState, setSocketState] = useState<"idle" | "connecting" | "connected" | "closed">("idle");
  const [eventLog, setEventLog] = useState<string[]>([]);
  const socketRef = useRef<WebSocket | null>(null);
  const currentUserID = useMemo(() => decodeTokenSubject(getAuthToken()), []);
  const activeMatchID = match?.match.id ?? null;

  useEffect(() => {
    let cancelled = false;

    async function load() {
      try {
        setLoading(true);
        setError(null);
        const [questionResponse, leaderboardResponse, stateResponse] = await Promise.all([
          apiGet<{ challenges: DebugDuelChallenge[] }>("/debug-duel/challenges"),
          apiGet<{ entries: DebugDuelLeaderboardEntry[] }>("/debug-duel/leaderboard"),
          apiGet<DebugDuelStateResponse>("/debug-duel/state"),
        ]);

        if (cancelled) {
          return;
        }

        setQuestions(questionResponse.challenges);
        setLeaderboard(leaderboardResponse.entries);

        if (stateResponse.match) {
          hydrateMatch(stateResponse.match);
        } else if (stateResponse.queue) {
          setQueue(stateResponse.queue);
          setStage("queue");
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "Failed to load Debug Duel");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    void load();
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (!activeMatchID) {
      if (socketRef.current) {
        socketRef.current.close();
        socketRef.current = null;
      }
      return;
    }

    const token = getAuthToken();
    if (!token) {
      return;
    }

    if (socketRef.current) {
      socketRef.current.close();
    }

    const wsBase = apiBaseUrl!.replace(/^http/, "ws");
    const socket = new WebSocket(
      `${wsBase}/debug-duel/ws/${encodeURIComponent(activeMatchID)}?access_token=${encodeURIComponent(token)}`,
    );
    socketRef.current = socket;
    setSocketState("connecting");

    socket.onopen = () => setSocketState("connected");
    socket.onclose = () => setSocketState("closed");
    socket.onerror = () => setSocketState("closed");
    socket.onmessage = (event) => {
      try {
        const payload = JSON.parse(event.data) as WebSocketEvent;
        appendEvent(readableEvent(payload.type));

        if (payload.type === "match_state_sync" || payload.type === "match_found") {
          hydrateMatch(payload.data as DebugDuelMatchSnapshot);
        }
        if (payload.type === "queue_state_sync") {
          setQueue(payload.data as DebugDuelQueueEntry);
          setStage("queue");
        }
        if (payload.type === "answer_submitted") {
          const data = payload.data as DebugDuelSubmitResponse;
          hydrateMatch(data.match);
        }
        if (payload.type === "match_finished") {
          hydrateMatch(payload.data as DebugDuelMatchSnapshot);
        }
      } catch {
        // Ignore malformed socket payloads.
      }
    };

    return () => {
      socket.close();
      socketRef.current = null;
    };
  }, [activeMatchID]);

  function hydrateMatch(snapshot: DebugDuelMatchSnapshot) {
    setMatch(snapshot);
    setQueue(null);
    setStage(snapshot.match.status === "finished" ? "result" : "arena");
  }

  function appendEvent(label: string) {
    setEventLog((current) => [label, ...current].slice(0, 6));
  }

  async function joinQueue() {
    try {
      setJoining(true);
      setError(null);
      const result = await apiPost<DebugDuelJoinResponse, { language: string; opponentMode: OpponentMode }>(
        "/debug-duel/queue",
        { language, opponentMode },
      );
      setQueue(result.queued ?? null);
      if (result.match) {
        hydrateMatch(result.match);
      } else {
        setStage("queue");
      }
      appendEvent("Entered matchmaking");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to join the queue");
    } finally {
      setJoining(false);
    }
  }

  async function leaveQueue() {
    try {
      await apiDelete("/debug-duel/queue");
      setQueue(null);
      setMatch(null);
      setStage("lobby");
      appendEvent("Left matchmaking");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to leave the queue");
    }
  }

  async function submitAnswer(round: DebugDuelRound, option: DebugDuelOption) {
    if (!match) {
      return;
    }

    try {
      setSubmittingOption(option.id);
      setError(null);
      const result = await apiPost<DebugDuelSubmitResponse, { questionId: string; selectedOptionId: string }>(
        `/debug-duel/matches/${encodeURIComponent(match.match.id)}/submit`,
        { questionId: round.questionId, selectedOptionId: option.id },
      );
      hydrateMatch(result.match);
      appendEvent(result.answer.correct ? "Correct answer" : "Wrong answer");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to submit answer");
    } finally {
      setSubmittingOption(null);
    }
  }

  const activeMatch = match?.match ?? null;
  const players = match?.players ?? [];
  const me = currentUserID ? players.find((player) => player.userId === currentUserID) : undefined;
  const opponent = players.find((player) => player.userId !== me?.userId) ?? players.find((player) => player.isComputer);

  return (
    <main className="debug-duel-grid min-h-screen bg-[#05070b] text-foreground">
      <section className="mx-auto flex min-h-screen w-full max-w-7xl flex-col gap-6 px-4 py-6 md:px-6 md:py-8">
        <header className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[linear-gradient(135deg,rgba(12,16,28,0.96),rgba(4,6,10,0.96)_45%,rgba(20,11,28,0.92))] p-6 shadow-[0_0_60px_rgba(47,217,244,0.05)] md:p-8">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">
                real-time cp quiz battle
              </p>
              <h1 className="mt-3 text-4xl font-semibold tracking-tight text-white md:text-5xl">
                Debug Duel
              </h1>
              <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground md:text-base">
                Ten CP bug and reasoning questions. First correct answer wins the round. Highest score after 10 rounds wins the duel.
              </p>
            </div>
            <div className="grid gap-3 sm:grid-cols-3">
              <MetricPill icon={<Trophy className="h-4 w-4" />} label="Format" value="10 rounds" />
              <MetricPill icon={<Zap className="h-4 w-4" />} label="Queue" value={queue ? queue.status : "idle"} />
              <MetricPill icon={<Shield className="h-4 w-4" />} label="Socket" value={socketState} />
            </div>
          </div>
        </header>

        {error ? (
          <div className="rounded-2xl border border-red-400/20 bg-red-500/10 px-4 py-3 text-sm text-red-100">
            {error}
          </div>
        ) : null}

        {loading ? (
          <LoadingPanel />
        ) : stage === "lobby" ? (
          <LobbyPanel
            eventLog={eventLog}
            joining={joining}
            language={language}
            leaderboard={leaderboard}
            onJoin={joinQueue}
            onLanguageChange={setLanguage}
            onOpponentModeChange={setOpponentMode}
            opponentMode={opponentMode}
            questions={questions}
          />
        ) : stage === "queue" ? (
          <QueuePanel queue={queue} onCancel={leaveQueue} />
        ) : stage === "arena" && match && activeMatch ? (
          <ArenaPanel
            currentUserID={currentUserID}
            eventLog={eventLog}
            match={match}
            me={me}
            onLeaveQueue={leaveQueue}
            onSubmitAnswer={submitAnswer}
            opponent={opponent}
            submittingOption={submittingOption}
          />
        ) : match ? (
          <ResultPanel
            currentUserID={currentUserID}
            match={match}
            onRematch={() => {
              setStage("lobby");
              setMatch(null);
              setQueue(null);
            }}
          />
        ) : null}
      </section>
    </main>
  );
}

function decodeTokenSubject(token: string | null): string | null {
  if (!token) {
    return null;
  }
  const [, payload] = token.split(".");
  if (!payload) {
    return null;
  }
  try {
    const normalized = payload.replace(/-/g, "+").replace(/_/g, "/");
    const decoded = JSON.parse(atob(normalized)) as { sub?: string };
    return decoded.sub ?? null;
  } catch {
    return null;
  }
}

function LobbyPanel({
  eventLog,
  joining,
  language,
  leaderboard,
  onJoin,
  onLanguageChange,
  onOpponentModeChange,
  opponentMode,
  questions,
}: {
  eventLog: string[];
  joining: boolean;
  language: string;
  leaderboard: DebugDuelLeaderboardEntry[];
  onJoin: () => void;
  onLanguageChange: (value: string) => void;
  onOpponentModeChange: (value: OpponentMode) => void;
  opponentMode: OpponentMode;
  questions: DebugDuelChallenge[];
}) {
  const modes: Array<{ value: OpponentMode; label: string; detail: string }> = [
    { value: "auto", label: "Auto fallback", detail: "Try live matchmaking, then start a bot battle." },
    { value: "live", label: "Live only", detail: "Wait for a human opponent in your rating bucket." },
    { value: "computer", label: "Computer", detail: "Start instantly against CodePulse Bot." },
  ];

  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1.2fr)_minmax(340px,0.8fr)]">
      <div className="grid gap-6">
        <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">matchmaking bay</p>
              <h2 className="mt-2 text-2xl font-semibold text-white">Start a 10-question battle</h2>
            </div>
            <button
              className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-glow transition hover:-translate-y-0.5 disabled:cursor-not-allowed disabled:opacity-60"
              disabled={joining || questions.length === 0}
              onClick={() => { void onJoin(); }}
              type="button"
            >
              {joining ? <Loader2 className="h-4 w-4 animate-spin" /> : <Play className="h-4 w-4" />}
              Play Debug Duel
            </button>
          </div>

          <div className="mt-6 grid gap-4 md:grid-cols-3">
            <CardMetric label="Rounds" value="10" detail="One point per question" />
            <CardMetric label="Question bank" value={String(questions.length)} detail="CP bug and logic prompts" />
            <CardMetric label="Win condition" value="Max score" detail="First correct answer wins each round" />
          </div>

          <div className="mt-5 grid gap-3 md:grid-cols-3">
            {modes.map((mode) => (
              <button
                className={`rounded-2xl border p-4 text-left transition ${
                  opponentMode === mode.value
                    ? "border-primary/40 bg-primary/10 text-white shadow-[0_0_30px_rgba(47,217,244,0.08)]"
                    : "border-white/10 bg-white/[0.03] text-muted-foreground hover:border-white/20 hover:text-white"
                }`}
                key={mode.value}
                onClick={() => onOpponentModeChange(mode.value)}
                type="button"
              >
                <p className="text-sm font-semibold">{mode.label}</p>
                <p className="mt-2 text-xs leading-5">{mode.detail}</p>
              </button>
            ))}
          </div>

          <div className="mt-5 grid gap-4 md:grid-cols-[minmax(0,1fr)_240px]">
            <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-4">
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">battle style</p>
              <h3 className="mt-1 text-xl font-semibold text-white">CP bug instincts under pressure</h3>
              <p className="mt-3 text-sm leading-6 text-muted-foreground">
                Questions ask for wrong lines, edge-case failures, correct outputs, invariants, and algorithm assumptions. You are not submitting code; you are racing to diagnose.
              </p>
            </div>
            <div className="rounded-2xl border border-white/10 bg-[#060910] p-4">
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">language theme</p>
              <select
                className="mt-3 w-full rounded-xl border border-white/10 bg-white/[0.04] px-3 py-3 text-sm text-foreground outline-none transition focus:border-primary/50"
                value={language}
                onChange={(event) => onLanguageChange(event.target.value)}
              >
                <option value="cpp">C++</option>
                <option value="go">Go</option>
                <option value="python">Python</option>
              </select>
              <p className="mt-3 text-xs leading-5 text-muted-foreground">
                V1 question bank is C++ heavy because most CP bugs are easiest to represent with C++ snippets.
              </p>
            </div>
          </div>
        </section>

        <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
          <div className="flex items-center justify-between gap-3">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">sample question pool</p>
              <h3 className="mt-2 text-xl font-semibold text-white">Battle prompts</h3>
            </div>
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">
              hidden answers
            </span>
          </div>
          <div className="mt-4 grid gap-3 md:grid-cols-2">
            {questions.slice(0, 6).map((item) => (
              <div key={item.id} className="rounded-2xl border border-white/10 bg-white/[0.03] p-4">
                <div className="flex items-center justify-between gap-3">
                  <h4 className="font-semibold text-white">{item.title}</h4>
                  <ChallengeBadge difficulty={item.difficulty} />
                </div>
                <p className="mt-2 line-clamp-2 text-sm leading-6 text-muted-foreground">{item.statement}</p>
                <div className="mt-3 flex flex-wrap gap-2">
                  {item.tags.slice(0, 3).map((tag) => (
                    <span key={tag} className="rounded-full border border-white/10 bg-black/30 px-2 py-1 text-[10px] uppercase tracking-[0.14em] text-muted-foreground">
                      {tag}
                    </span>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </section>
      </div>

      <aside className="grid gap-6">
        <LeaderboardPanel leaderboard={leaderboard} />
        <LiveFeedPanel eventLog={eventLog} />
      </aside>
    </div>
  );
}

function QueuePanel({ queue, onCancel }: { queue: DebugDuelQueueEntry | null; onCancel: () => void }) {
  return (
    <section className="debug-duel-appear mx-auto grid max-w-4xl gap-6 rounded-3xl border border-white/10 bg-[linear-gradient(135deg,rgba(12,16,28,0.96),rgba(8,11,18,0.98)_50%,rgba(33,16,46,0.92))] p-6 md:p-8">
      <div className="flex items-center justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">matchmaking</p>
          <h2 className="mt-2 text-3xl font-semibold text-white">Searching for a live opponent</h2>
          <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground">
            {queue ? `Queued in bucket ${queue.ratingBucket}. Auto mode starts a bot battle immediately if no player is waiting.` : "Waiting for queue state..."}
          </p>
        </div>
        <button className="inline-flex h-11 items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 text-sm font-semibold text-muted-foreground transition hover:border-white/20 hover:text-white" onClick={onCancel} type="button">
          <XCircle className="h-4 w-4" />
          Cancel
        </button>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <CardMetric label="Rating" value={queue ? String(queue.rating) : "--"} detail="Used for match buckets" />
        <CardMetric label="Language" value={queue?.language ?? "--"} detail="Question theme" />
        <CardMetric label="Expires" value={queue ? new Date(queue.expiresAt).toLocaleTimeString() : "--"} detail="Auto-cancel on timeout" />
      </div>

      <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
        <div className="flex items-center gap-4">
          <div className="flex h-16 w-16 items-center justify-center rounded-full border border-primary/30 bg-primary/10 text-primary">
            <Loader2 className="h-8 w-8 animate-spin" />
          </div>
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-tertiary">queue active</p>
            <p className="mt-1 text-sm text-muted-foreground">The match starts when a nearby player joins with the same language theme.</p>
          </div>
        </div>
      </div>
    </section>
  );
}

function ArenaPanel({
  currentUserID,
  eventLog,
  match,
  me,
  onLeaveQueue,
  onSubmitAnswer,
  opponent,
  submittingOption,
}: {
  currentUserID: string | null;
  eventLog: string[];
  match: DebugDuelMatchSnapshot;
  me: DebugDuelPlayer | undefined;
  onLeaveQueue: () => void;
  onSubmitAnswer: (round: DebugDuelRound, option: DebugDuelOption) => void;
  opponent: DebugDuelPlayer | undefined;
  submittingOption: string | null;
}) {
  const round = match.currentRound ?? null;
  const myAnswer = round && currentUserID
    ? match.answers.find((answer) => answer.roundNo === round.roundNo && answer.userId === currentUserID)
    : undefined;
  const secondsLeft = match.match.secondsRemaining;

  if (!round) {
    return (
      <LoadingPanel label="Finalizing the battle result..." />
    );
  }

  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1.25fr)_minmax(320px,0.75fr)]">
      <section className="debug-duel-appear grid gap-4 rounded-3xl border border-white/10 bg-[#09111d]/90 p-4 shadow-[0_0_80px_rgba(0,0,0,0.35)] md:p-5">
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-[0.25em] text-tertiary">round {round.roundNo} of {match.rounds.length}</p>
            <h2 className="mt-1 text-xl font-semibold text-white">{round.question.title}</h2>
          </div>
          <div className="debug-duel-timer rounded-2xl border border-primary/20 bg-primary/10 px-4 py-2 text-center text-primary">
            <p className="text-[10px] uppercase tracking-[0.25em]">match time</p>
            <p className="text-2xl font-semibold">{Math.max(0, secondsLeft)}s</p>
          </div>
        </div>

        <Scoreboard me={me} opponent={opponent} />
        <RoundRail rounds={match.rounds} currentRoundNo={round.roundNo} />

        <div className="rounded-3xl border border-white/10 bg-[#05070b] p-5">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div>
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">{round.question.questionKind.replace(/_/g, " ")}</p>
              <h3 className="mt-2 max-w-3xl text-2xl font-semibold leading-tight text-white">{round.question.statement}</h3>
            </div>
            <ChallengeBadge difficulty={round.question.difficulty} />
          </div>

          {round.question.buggyCode ? (
            <pre className="mt-5 overflow-x-auto rounded-2xl border border-white/10 bg-black/70 p-4 text-sm leading-6 text-muted-foreground">
              <code>{round.question.buggyCode}</code>
            </pre>
          ) : null}

          <div className="mt-5 grid gap-3">
            {round.question.options.map((option) => {
              const selected = myAnswer?.selectedOptionId === option.id;
              const disabled = Boolean(myAnswer) || Boolean(submittingOption);
              return (
                <button
                  className={`group rounded-2xl border p-4 text-left transition ${
                    selected
                      ? myAnswer?.correct
                        ? "border-emerald-400/30 bg-emerald-500/10 text-emerald-100"
                        : "border-red-400/30 bg-red-500/10 text-red-100"
                      : "border-white/10 bg-white/[0.03] text-muted-foreground hover:border-primary/30 hover:bg-primary/10 hover:text-white"
                  } disabled:cursor-not-allowed disabled:opacity-80`}
                  disabled={disabled}
                  key={option.id}
                  onClick={() => { void onSubmitAnswer(round, option); }}
                  type="button"
                >
                  <div className="flex items-start gap-3">
                    <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl border border-white/10 bg-black/40 font-mono text-sm text-primary">
                      {submittingOption === option.id ? <Loader2 className="h-4 w-4 animate-spin" /> : option.id}
                    </span>
                    <span className="text-sm leading-6">{option.text}</span>
                  </div>
                </button>
              );
            })}
          </div>

          {myAnswer ? (
            <div className={`mt-4 rounded-2xl border px-4 py-3 text-sm ${myAnswer.correct ? "border-emerald-400/20 bg-emerald-500/10 text-emerald-100" : "border-red-400/20 bg-red-500/10 text-red-100"}`}>
              {myAnswer.correct ? "You won this round. Loading the next question..." : "Wrong answer. In a live duel, your opponent can still steal this round."}
            </div>
          ) : null}
        </div>
      </section>

      <aside className="grid gap-4">
        <InfoCard title="Opponent radar" icon={<Swords className="h-4 w-4" />}>
          <p className="text-white">{opponent?.username ?? "Waiting..."}</p>
          <p className="mt-2">Rating {opponent?.rating ?? "--"} • Score {opponent?.score ?? 0}</p>
          <p className="mt-2">First correct answer wins each point. Wrong answers do not reveal the correct option.</p>
        </InfoCard>

        <InfoCard title="Question types" icon={<Brain className="h-4 w-4" />}>
          <p>Wrong line, correct result, edge case, invariant, complexity, and CP concept traps.</p>
        </InfoCard>

        <InfoCard title="Live feed" icon={<Flame className="h-4 w-4" />}>
          <div className="space-y-2">
            {eventLog.length > 0 ? eventLog.map((line) => (
              <div key={line} className="rounded-2xl border border-white/10 bg-black/30 px-3 py-2 text-sm text-muted-foreground">
                {line}
              </div>
            )) : (
              <p>Socket events and opponent progress appear here.</p>
            )}
          </div>
        </InfoCard>

        <button className="inline-flex h-11 items-center justify-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 text-sm font-semibold text-muted-foreground transition hover:border-white/20 hover:text-white" onClick={onLeaveQueue} type="button">
          <RefreshCw className="h-4 w-4" />
          Leave battle
        </button>
      </aside>
    </div>
  );
}

function ResultPanel({
  currentUserID,
  match,
  onRematch,
}: {
  currentUserID: string | null;
  match: DebugDuelMatchSnapshot;
  onRematch: () => void;
}) {
  const winner = match.match.winnerUserId;
  const isWinner = winner && currentUserID && winner === currentUserID;
  const sortedPlayers = [...match.players].sort((a, b) => b.score - a.score);
  return (
    <section className="debug-duel-appear mx-auto grid max-w-5xl gap-6 rounded-3xl border border-white/10 bg-[linear-gradient(135deg,rgba(12,16,28,0.96),rgba(7,9,14,0.98)_50%,rgba(31,16,43,0.92))] p-6 md:p-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">battle finished</p>
          <h2 className="mt-2 text-3xl font-semibold text-white">
            {winner ? (isWinner ? "You won the duel" : "Opponent won the duel") : "Battle ended in a draw"}
          </h2>
          <p className="mt-2 text-sm text-muted-foreground">{match.match.finishReason ?? "points_tied"}</p>
        </div>
        <button className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-glow transition hover:-translate-y-0.5" onClick={onRematch} type="button">
          <Play className="h-4 w-4" />
          Play again
        </button>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <CardMetric label="Rounds" value={`${match.rounds.length}/10`} detail="Questions played" />
        <CardMetric label="Winner score" value={String(sortedPlayers[0]?.score ?? 0)} detail={sortedPlayers[0]?.username ?? "No winner"} />
        <CardMetric label="Finish" value={match.match.finishReason ?? "points"} detail="Rating updated after result" />
      </div>

      <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(300px,0.7fr)]">
        <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
          <p className="text-xs uppercase tracking-[0.2em] text-tertiary">round history</p>
          <div className="mt-4 space-y-3">
            {match.rounds.map((round) => {
              const answers = match.answers.filter((answer) => answer.roundNo === round.roundNo);
              const winnerName = match.players.find((player) => player.userId === round.winnerUserId)?.username;
              return (
                <div key={round.questionId} className="rounded-2xl border border-white/10 bg-black/30 px-4 py-3">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-semibold text-white">Round {round.roundNo}: {round.question.title}</p>
                    <span className="rounded-full border border-primary/20 bg-primary/10 px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-primary">
                      {winnerName ?? "no point"}
                    </span>
                  </div>
                  <p className="mt-2 text-sm text-muted-foreground">
                    {answers.length > 0
                      ? answers.map((answer) => `${playerName(match.players, answer.userId)}: ${answer.correct ? "+1" : "0"}`).join(" • ")
                      : "No answers submitted"}
                  </p>
                </div>
              );
            })}
          </div>
        </div>

        <div className="grid gap-4">
          {sortedPlayers.map((player, index) => (
            <div key={player.userId} className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
              <div className="flex items-center gap-3">
                {index === 0 ? <Crown className="h-5 w-5 text-primary" /> : <Shield className="h-5 w-5 text-muted-foreground" />}
                <div>
                  <p className="font-semibold text-white">{player.username}</p>
                  <p className="text-sm text-muted-foreground">Rating {player.rating}</p>
                </div>
              </div>
              <p className="mt-4 text-4xl font-semibold text-white">{player.score}</p>
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">points</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

function Scoreboard({ me, opponent }: { me?: DebugDuelPlayer; opponent?: DebugDuelPlayer }) {
  return (
    <div className="grid gap-3 md:grid-cols-2">
      <PlayerScoreCard label="You" player={me} />
      <PlayerScoreCard label={opponent?.isComputer ? "Computer" : "Opponent"} player={opponent} />
    </div>
  );
}

function PlayerScoreCard({ label, player }: { label: string; player?: DebugDuelPlayer }) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-4">
      <div className="flex items-center justify-between gap-3">
        <div>
          <p className="text-xs uppercase tracking-[0.2em] text-tertiary">{label}</p>
          <h3 className="mt-1 text-lg font-semibold text-white">{player?.username ?? "Waiting..."}</h3>
        </div>
        <div className="rounded-2xl border border-primary/20 bg-primary/10 px-4 py-2 text-center text-primary">
          <p className="text-[10px] uppercase tracking-[0.2em]">score</p>
          <p className="text-2xl font-semibold">{player?.score ?? 0}</p>
        </div>
      </div>
    </div>
  );
}

function RoundRail({ rounds, currentRoundNo }: { rounds: DebugDuelRound[]; currentRoundNo: number }) {
  return (
    <div className="grid grid-cols-5 gap-2 md:grid-cols-10">
      {rounds.map((round) => {
        const active = round.roundNo === currentRoundNo;
        const done = Boolean(round.closedAt);
        return (
          <div
            className={`rounded-xl border px-3 py-2 text-center text-xs font-semibold transition ${
              active
                ? "border-primary/40 bg-primary/15 text-primary"
                : done
                  ? "border-emerald-400/20 bg-emerald-500/10 text-emerald-100"
                  : "border-white/10 bg-white/[0.03] text-muted-foreground"
            }`}
            key={round.questionId}
          >
            Q{round.roundNo}
          </div>
        );
      })}
    </div>
  );
}

function LeaderboardPanel({ leaderboard }: { leaderboard: DebugDuelLeaderboardEntry[] }) {
  return (
    <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
      <div className="flex items-center gap-3">
        <Trophy className="h-5 w-5 text-primary" />
        <h3 className="text-lg font-semibold text-white">Seasonal board</h3>
      </div>
      <div className="mt-4 grid gap-3">
        {leaderboard.slice(0, 5).map((entry, index) => (
          <div key={entry.userId} className="flex items-center justify-between rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3">
            <div>
              <p className="text-sm font-semibold text-white">#{index + 1} {entry.username}</p>
              <p className="text-xs text-muted-foreground">{entry.matches} matches • {entry.wins}W/{entry.losses}L</p>
            </div>
            <span className="rounded-full border border-primary/20 bg-primary/10 px-3 py-1 text-sm font-semibold text-primary">
              {entry.rating}
            </span>
          </div>
        ))}
        {leaderboard.length === 0 ? (
          <p className="text-sm text-muted-foreground">No ranked debug battles yet.</p>
        ) : null}
      </div>
    </section>
  );
}

function LiveFeedPanel({ eventLog }: { eventLog: string[] }) {
  return (
    <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
      <div className="flex items-center gap-3">
        <Flame className="h-5 w-5 text-secondary" />
        <h3 className="text-lg font-semibold text-white">Live feed</h3>
      </div>
      <div className="mt-4 space-y-2">
        {eventLog.length > 0 ? eventLog.map((line) => (
          <div key={line} className="rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3 text-sm text-muted-foreground">
            {line}
          </div>
        )) : (
          <p className="text-sm text-muted-foreground">Start matchmaking to see battle events.</p>
        )}
      </div>
    </section>
  );
}

function LoadingPanel({ label = "Loading Debug Duel..." }: { label?: string }) {
  return (
    <div className="debug-duel-appear mx-auto flex min-h-[320px] max-w-3xl items-center justify-center rounded-3xl border border-white/10 bg-white/[0.03]">
      <div className="text-center">
        <Loader2 className="mx-auto h-8 w-8 animate-spin text-primary" />
        <p className="mt-4 text-sm text-muted-foreground">{label}</p>
      </div>
    </div>
  );
}

function MetricPill({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3">
      <div className="flex items-center gap-3 text-sm text-muted-foreground">
        <span className="text-primary">{icon}</span>
        {label}
      </div>
      <p className="mt-1 text-lg font-semibold text-white">{value}</p>
    </div>
  );
}

function CardMetric({ label, value, detail }: { label: string; value: string; detail: string }) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-4">
      <p className="text-xs uppercase tracking-[0.2em] text-tertiary">{label}</p>
      <p className="mt-2 text-2xl font-semibold text-white">{value}</p>
      <p className="mt-1 text-sm text-muted-foreground">{detail}</p>
    </div>
  );
}

function ChallengeBadge({ difficulty }: { difficulty: number }) {
  const tone = difficulty >= 1800 ? "text-red-200 border-red-400/20 bg-red-500/10" : difficulty >= 1400 ? "text-amber-200 border-amber-400/20 bg-amber-500/10" : "text-emerald-200 border-emerald-400/20 bg-emerald-500/10";
  return <span className={`rounded-full border px-3 py-1 text-[11px] uppercase tracking-[0.16em] ${tone}`}>Elo {difficulty}</span>;
}

function InfoCard({ title, icon, children }: { title: string; icon: ReactNode; children: ReactNode }) {
  return (
    <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
      <div className="flex items-center gap-2 text-sm font-semibold text-white">
        <span className="text-primary">{icon}</span>
        {title}
      </div>
      <div className="mt-3 text-sm leading-6 text-muted-foreground">{children}</div>
    </div>
  );
}

function playerName(players: DebugDuelPlayer[], userID: string) {
  return players.find((player) => player.userId === userID)?.username ?? "Player";
}

function readableEvent(type: string) {
  switch (type) {
    case "match_found":
      return "Match found";
    case "match_state_sync":
      return "Battle synced";
    case "answer_submitted":
      return "Answer submitted";
    case "match_finished":
      return "Battle finished";
    case "computer_joined":
      return "CodePulse Bot joined";
    default:
      return type.replace(/_/g, " ");
  }
}
