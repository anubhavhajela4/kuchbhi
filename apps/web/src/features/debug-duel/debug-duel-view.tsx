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
  const [socketState, setSocketState] = useState<
    "idle" | "connecting" | "connected" | "closed"
  >("idle");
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
        const [questionResponse, leaderboardResponse, stateResponse] =
          await Promise.all([
            apiGet<{ challenges: DebugDuelChallenge[] }>(
              "/debug-duel/challenges",
            ),
            apiGet<{ entries: DebugDuelLeaderboardEntry[] }>(
              "/debug-duel/leaderboard",
            ),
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
          setError(
            err instanceof Error ? err.message : "Failed to load Debug Duel",
          );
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
      socketRef.current?.close();
      socketRef.current = null;
      setSocketState("idle");
      return;
    }

    const token = getAuthToken();
    if (!token) {
      return;
    }

    socketRef.current?.close();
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

        if (
          payload.type === "match_state_sync" ||
          payload.type === "match_found"
        ) {
          hydrateMatch(payload.data as DebugDuelMatchSnapshot);
        } else if (payload.type === "queue_state_sync") {
          setQueue(payload.data as DebugDuelQueueEntry);
          setStage("queue");
        } else if (payload.type === "answer_submitted") {
          const data = payload.data as DebugDuelSubmitResponse;
          hydrateMatch(data.match);
        } else if (payload.type === "match_finished") {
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
    const normalizedSnapshot = {
      ...snapshot,
      players: snapshot.players ?? [],
      rounds: snapshot.rounds ?? [],
      answers: snapshot.answers ?? [],
      scores: snapshot.scores ?? {},
      match: {
        ...snapshot.match,
        players: snapshot.match.players ?? [],
        rounds: snapshot.match.rounds ?? [],
        answers: snapshot.match.answers ?? [],
      },
    };
    setMatch(normalizedSnapshot);
    setQueue(null);
    setStage(
      normalizedSnapshot.match.status === "finished" ? "result" : "arena",
    );
  }

  function appendEvent(label: string) {
    setEventLog((current) => [label, ...current].slice(0, 6));
  }

  async function joinQueue() {
    try {
      setJoining(true);
      setError(null);
      const result = await apiPost<
        DebugDuelJoinResponse,
        { language: string; opponentMode: OpponentMode }
      >("/debug-duel/queue", { language, opponentMode });

      setQueue(result.queued ?? null);
      if (result.match) {
        hydrateMatch(result.match);
      } else {
        setStage("queue");
      }
      appendEvent("Entered matchmaking");
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to join the queue",
      );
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
      const result = await apiPost<
        DebugDuelSubmitResponse,
        { questionId: string; selectedOptionId: string }
      >(`/debug-duel/matches/${encodeURIComponent(match.match.id)}/submit`, {
        questionId: round.questionId,
        selectedOptionId: option.id,
      });

      hydrateMatch(result.match);
      appendEvent(result.answer.correct ? "Correct answer" : "Wrong answer");
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to submit answer",
      );
    } finally {
      setSubmittingOption(null);
    }
  }

  const players = match?.players ?? [];
  const me = currentUserID
    ? players.find((player) => player.userId === currentUserID)
    : undefined;
  const opponent =
    players.find((player) => player.userId !== me?.userId) ??
    players.find((player) => player.isComputer);

  return (
    <main className="debug-duel-grid min-h-screen bg-[#05070b] text-foreground">
      <section className="mx-auto flex min-h-screen w-full max-w-7xl flex-col gap-6 px-4 py-6 md:px-6 md:py-8">
        <header className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[linear-gradient(135deg,rgba(12,16,28,0.96),rgba(4,6,10,0.96)_45%,rgba(20,11,28,0.92))] p-6 shadow-[0_0_60px_rgba(47,217,244,0.05)] md:p-8">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">
                real-time competitive programming battle
              </p>
              <h1 className="mt-3 text-4xl font-semibold tracking-tight text-white md:text-5xl">
                Debug Duel
              </h1>
              <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground md:text-base">
                Race through bug, edge-case, output, and algorithm questions.
                First correct answer wins each round.
              </p>
            </div>
            <div className="grid gap-3 sm:grid-cols-3">
              <MetricPill
                icon={<Trophy className="h-4 w-4" />}
                label="Format"
                value="10 rounds"
              />
              <MetricPill
                icon={<Zap className="h-4 w-4" />}
                label="Queue"
                value={queue?.status ?? "idle"}
              />
              <MetricPill
                icon={<Shield className="h-4 w-4" />}
                label="Socket"
                value={socketState}
              />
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
        ) : stage === "arena" && match ? (
          <ArenaPanel
            currentUserID={currentUserID}
            eventLog={eventLog}
            match={match}
            me={me}
            onLeave={leaveQueue}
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
  const modes: Array<{
    value: OpponentMode;
    label: string;
    detail: string;
  }> = [
    {
      value: "auto",
      label: "Auto fallback",
      detail: "Try a live opponent, then fall back to the computer.",
    },
    {
      value: "live",
      label: "Live only",
      detail: "Wait for a human player in your rating bucket.",
    },
    {
      value: "computer",
      label: "Computer",
      detail: "Start immediately against CodePulse Bot.",
    },
  ];

  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1.2fr)_minmax(340px,0.8fr)]">
      <div className="grid gap-6">
        <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">
                matchmaking bay
              </p>
              <h2 className="mt-2 text-2xl font-semibold text-white">
                Start a 10-question battle
              </h2>
            </div>
            <button
              className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-glow transition hover:-translate-y-0.5 disabled:cursor-not-allowed disabled:opacity-60"
              disabled={joining || questions.length === 0}
              onClick={() => void onJoin()}
              type="button"
            >
              {joining ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Play className="h-4 w-4" />
              )}
              Play Debug Duel
            </button>
          </div>

          <div className="mt-6 grid gap-4 md:grid-cols-3">
            <CardMetric
              label="Rounds"
              value="10"
              detail="One point per question"
            />
            <CardMetric
              label="Question bank"
              value={String(questions.length)}
              detail="Bug and reasoning prompts"
            />
            <CardMetric
              label="Win condition"
              value="Max score"
              detail="First correct answer wins"
            />
          </div>

          <div className="mt-5 grid gap-3 md:grid-cols-3">
            {modes.map((mode) => (
              <button
                className={`rounded-2xl border p-4 text-left transition ${
                  opponentMode === mode.value
                    ? "border-primary/40 bg-primary/10 text-white"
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
            <InfoCard
              title="Battle style"
              icon={<Brain className="h-4 w-4" />}
            >
              Diagnose wrong lines, edge cases, outputs, invariants, and
              complexity traps. Choose an answer before your opponent does.
            </InfoCard>
            <div className="rounded-2xl border border-white/10 bg-[#060910] p-4">
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">
                language theme
              </p>
              <select
                className="mt-3 w-full rounded-xl border border-white/10 bg-white/[0.04] px-3 py-3 text-sm text-foreground outline-none focus:border-primary/50"
                onChange={(event) => onLanguageChange(event.target.value)}
                value={language}
              >
                <option value="cpp">C++</option>
                <option value="go">Go</option>
                <option value="python">Python</option>
              </select>
            </div>
          </div>
        </section>

        <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">
            sample question pool
          </p>
          <h3 className="mt-2 text-xl font-semibold text-white">
            Battle prompts
          </h3>
          <div className="mt-4 grid gap-3 md:grid-cols-2">
            {questions.slice(0, 6).map((question) => (
              <div
                className="rounded-2xl border border-white/10 bg-white/[0.03] p-4"
                key={question.id}
              >
                <div className="flex items-center justify-between gap-3">
                  <h4 className="font-semibold text-white">{question.title}</h4>
                  <ChallengeBadge difficulty={question.difficulty} />
                </div>
                <p className="mt-2 line-clamp-2 text-sm leading-6 text-muted-foreground">
                  {question.statement}
                </p>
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

function QueuePanel({
  queue,
  onCancel,
}: {
  queue: DebugDuelQueueEntry | null;
  onCancel: () => void;
}) {
  return (
    <section className="debug-duel-appear mx-auto grid max-w-4xl gap-6 rounded-3xl border border-white/10 bg-[#08101c]/90 p-6 md:p-8">
      <div className="flex items-center justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">
            matchmaking
          </p>
          <h2 className="mt-2 text-3xl font-semibold text-white">
            Searching for an opponent
          </h2>
          <p className="mt-3 text-sm text-muted-foreground">
            {queue
              ? `Queued in rating bucket ${queue.ratingBucket}.`
              : "Waiting for queue state..."}
          </p>
        </div>
        <button
          className="inline-flex h-11 items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 text-sm font-semibold text-muted-foreground hover:text-white"
          onClick={onCancel}
          type="button"
        >
          <XCircle className="h-4 w-4" />
          Cancel
        </button>
      </div>
      <div className="grid gap-4 md:grid-cols-3">
        <CardMetric
          label="Rating"
          value={queue ? String(queue.rating) : "--"}
          detail="Used for matchmaking"
        />
        <CardMetric
          label="Language"
          value={queue?.language ?? "--"}
          detail="Question theme"
        />
        <CardMetric
          label="Wait"
          value={`${queue?.estimatedWaitSeconds ?? 0}s`}
          detail="Estimated match time"
        />
      </div>
      <Loader2 className="mx-auto h-10 w-10 animate-spin text-primary" />
    </section>
  );
}

function ArenaPanel({
  currentUserID,
  eventLog,
  match,
  me,
  onLeave,
  onSubmitAnswer,
  opponent,
  submittingOption,
}: {
  currentUserID: string | null;
  eventLog: string[];
  match: DebugDuelMatchSnapshot;
  me?: DebugDuelPlayer;
  onLeave: () => void;
  onSubmitAnswer: (round: DebugDuelRound, option: DebugDuelOption) => void;
  opponent?: DebugDuelPlayer;
  submittingOption: string | null;
}) {
  const round = match.currentRound;
  const [secondsLeft, setSecondsLeft] = useState(match.secondsLeft);
  const myAnswer =
    round && currentUserID
      ? (match.answers ?? []).find(
          (answer) =>
            answer.roundNo === round.roundNo &&
            answer.userId === currentUserID,
        )
      : undefined;

  useEffect(() => {
    setSecondsLeft(match.secondsLeft);
  }, [match.secondsLeft, round?.roundNo]);

  useEffect(() => {
    const timer = window.setInterval(() => {
      setSecondsLeft((current) => Math.max(0, current - 1));
    }, 1000);
    return () => window.clearInterval(timer);
  }, []);

  if (!round) {
    return <RoundTransitionPanel />;
  }

  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1.25fr)_minmax(320px,0.75fr)]">
      <section className="debug-duel-appear grid gap-4 rounded-3xl border border-white/10 bg-[#09111d]/90 p-4 md:p-5">
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-[0.25em] text-tertiary">
              round {round.roundNo} of {(match.rounds ?? []).length}
            </p>
            <h2 className="mt-1 text-xl font-semibold text-white">
              {round.question.title}
            </h2>
          </div>
          <div className="rounded-2xl border border-primary/20 bg-primary/10 px-4 py-2 text-center text-primary">
            <p className="text-[10px] uppercase tracking-[0.25em]">
              match time
            </p>
            <p className="text-2xl font-semibold">
              {secondsLeft}s
            </p>
          </div>
        </div>

        <Scoreboard me={me} opponent={opponent} />
        <RoundRail
          rounds={match.rounds ?? []}
          currentRoundNo={round.roundNo}
        />

        <div className="rounded-3xl border border-white/10 bg-[#05070b] p-5">
          <p className="text-xs uppercase tracking-[0.2em] text-tertiary">
            {round.question.questionKind.replace(/_/g, " ")}
          </p>
          <h3 className="mt-2 text-2xl font-semibold leading-tight text-white">
            {round.question.statement}
          </h3>

          {round.question.buggyCode ? (
            <pre className="mt-5 overflow-x-auto rounded-2xl border border-white/10 bg-black/70 p-4 text-sm leading-6 text-muted-foreground">
              <code>{round.question.buggyCode}</code>
            </pre>
          ) : null}

          <div className="mt-5 grid gap-3">
            {(round.question.options ?? []).map((option) => {
              const selected = myAnswer?.selectedOptionId === option.id;
              return (
                <button
                  className={`rounded-2xl border p-4 text-left transition ${
                    selected
                      ? myAnswer?.correct
                        ? "border-emerald-400/30 bg-emerald-500/10 text-emerald-100"
                        : "border-red-400/30 bg-red-500/10 text-red-100"
                      : "border-white/10 bg-white/[0.03] text-muted-foreground hover:border-primary/30 hover:bg-primary/10 hover:text-white"
                  } disabled:cursor-not-allowed disabled:opacity-80`}
                  disabled={Boolean(myAnswer) || Boolean(submittingOption)}
                  key={option.id}
                  onClick={() => void onSubmitAnswer(round, option)}
                  type="button"
                >
                  <div className="flex items-start gap-3">
                    <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl border border-white/10 bg-black/40 font-mono text-sm text-primary">
                      {submittingOption === option.id ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        option.id
                      )}
                    </span>
                    <span className="text-sm leading-6">{option.text}</span>
                  </div>
                </button>
              );
            })}
          </div>

          {myAnswer ? (
            <div
              className={`mt-4 rounded-2xl border px-4 py-3 text-sm ${
                myAnswer.correct
                  ? "border-emerald-400/20 bg-emerald-500/10 text-emerald-100"
                  : "border-red-400/20 bg-red-500/10 text-red-100"
              }`}
            >
              {myAnswer.correct
                ? "Correct. The next round will open shortly."
                : "Wrong answer. Your opponent can still take this round."}
            </div>
          ) : null}
        </div>
      </section>

      <aside className="grid gap-4">
        <InfoCard
          title="Opponent radar"
          icon={<Swords className="h-4 w-4" />}
        >
          <p className="text-white">{opponent?.username ?? "Waiting..."}</p>
          <p className="mt-2">
            Rating {opponent?.rating ?? "--"} | Score {opponent?.score ?? 0}
          </p>
        </InfoCard>
        <InfoCard
          title="Question types"
          icon={<Brain className="h-4 w-4" />}
        >
          Wrong line, correct output, edge case, invariant, complexity, and
          algorithm-concept traps.
        </InfoCard>
        <LiveFeedPanel eventLog={eventLog} />
        <button
          className="inline-flex h-11 items-center justify-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 text-sm font-semibold text-muted-foreground hover:text-white"
          onClick={onLeave}
          type="button"
        >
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
  const isWinner = Boolean(winner && currentUserID && winner === currentUserID);
  const players = match.players ?? [];
  const rounds = match.rounds ?? [];
  const answers = match.answers ?? [];
  const sortedPlayers = [...players].sort((a, b) => b.score - a.score);

  return (
    <section className="debug-duel-appear mx-auto grid max-w-5xl gap-6 rounded-3xl border border-white/10 bg-[#08101c]/90 p-6 md:p-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">
            battle finished
          </p>
          <h2 className="mt-2 text-3xl font-semibold text-white">
            {winner
              ? isWinner
                ? "You won the duel"
                : "Opponent won the duel"
              : "Battle ended in a draw"}
          </h2>
          <p className="mt-2 text-sm text-muted-foreground">
            {match.match.finishReason ?? "points_tied"}
          </p>
        </div>
        <button
          className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground"
          onClick={onRematch}
          type="button"
        >
          <Play className="h-4 w-4" />
          Play again
        </button>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <CardMetric
          label="Rounds"
          value={`${rounds.length}/10`}
          detail="Questions played"
        />
        <CardMetric
          label="Winner score"
          value={String(sortedPlayers[0]?.score ?? 0)}
          detail={sortedPlayers[0]?.username ?? "No winner"}
        />
        <CardMetric
          label="Finish"
          value={match.match.finishReason ?? "points"}
          detail="Final match state"
        />
      </div>

      <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(300px,0.7fr)]">
        <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
          <p className="text-xs uppercase tracking-[0.2em] text-tertiary">
            round history
          </p>
          <div className="mt-4 space-y-3">
            {rounds.map((round) => {
              const roundAnswers = answers.filter(
                (answer) => answer.roundNo === round.roundNo,
              );
              const winnerName = players.find(
                (player) => player.userId === round.winnerUserId,
              )?.username;
              return (
                <div
                  className="rounded-2xl border border-white/10 bg-black/30 px-4 py-3"
                  key={round.questionId}
                >
                  <p className="font-semibold text-white">
                    Round {round.roundNo}: {round.question.title}
                  </p>
                  <p className="mt-2 text-sm text-muted-foreground">
                    {roundAnswers.length
                      ? roundAnswers
                          .map(
                            (answer) =>
                              `${playerName(players, answer.userId)}: ${
                                answer.correct ? "+1" : "0"
                              }`,
                          )
                          .join(" | ")
                      : winnerName ?? "No answer submitted"}
                  </p>
                </div>
              );
            })}
          </div>
        </div>

        <div className="grid gap-4">
          {sortedPlayers.map((player, index) => (
            <div
              className="rounded-3xl border border-white/10 bg-white/[0.03] p-5"
              key={player.userId}
            >
              <div className="flex items-center gap-3">
                {index === 0 ? (
                  <Crown className="h-5 w-5 text-primary" />
                ) : (
                  <Shield className="h-5 w-5 text-muted-foreground" />
                )}
                <div>
                  <p className="font-semibold text-white">{player.username}</p>
                  <p className="text-sm text-muted-foreground">
                    Rating {player.rating}
                  </p>
                </div>
              </div>
              <p className="mt-4 text-4xl font-semibold text-white">
                {player.score}
              </p>
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">
                points
              </p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

function Scoreboard({
  me,
  opponent,
}: {
  me?: DebugDuelPlayer;
  opponent?: DebugDuelPlayer;
}) {
  return (
    <div className="grid gap-3 md:grid-cols-2">
      <PlayerScoreCard label="You" player={me} />
      <PlayerScoreCard
        label={opponent?.isComputer ? "Computer" : "Opponent"}
        player={opponent}
      />
    </div>
  );
}

function PlayerScoreCard({
  label,
  player,
}: {
  label: string;
  player?: DebugDuelPlayer;
}) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-4">
      <p className="text-xs uppercase tracking-[0.2em] text-tertiary">
        {label}
      </p>
      <div className="mt-1 flex items-center justify-between">
        <h3 className="text-lg font-semibold text-white">
          {player?.username ?? "Waiting..."}
        </h3>
        <p className="text-2xl font-semibold text-primary">
          {player?.score ?? 0}
        </p>
      </div>
    </div>
  );
}

function RoundRail({
  rounds,
  currentRoundNo,
}: {
  rounds: DebugDuelRound[];
  currentRoundNo: number;
}) {
  return (
    <div className="grid grid-cols-5 gap-2 md:grid-cols-10">
      {rounds.map((round) => (
        <div
          className={`rounded-xl border px-3 py-2 text-center text-xs font-semibold ${
            round.roundNo === currentRoundNo
              ? "border-primary/40 bg-primary/15 text-primary"
              : round.closedAt
                ? "border-emerald-400/20 bg-emerald-500/10 text-emerald-100"
                : "border-white/10 bg-white/[0.03] text-muted-foreground"
          }`}
          key={round.questionId}
        >
          Q{round.roundNo}
        </div>
      ))}
    </div>
  );
}

function LeaderboardPanel({
  leaderboard,
}: {
  leaderboard: DebugDuelLeaderboardEntry[];
}) {
  return (
    <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
      <div className="flex items-center gap-3">
        <Trophy className="h-5 w-5 text-primary" />
        <h3 className="text-lg font-semibold text-white">Seasonal board</h3>
      </div>
      <div className="mt-4 grid gap-3">
        {leaderboard.slice(0, 5).map((entry, index) => (
          <div
            className="flex items-center justify-between rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3"
            key={entry.userId}
          >
            <div>
              <p className="text-sm font-semibold text-white">
                #{index + 1} {entry.username}
              </p>
              <p className="text-xs text-muted-foreground">
                {entry.matches} matches | {entry.wins}W/{entry.losses}L
              </p>
            </div>
            <span className="text-sm font-semibold text-primary">
              {entry.rating}
            </span>
          </div>
        ))}
        {leaderboard.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            No ranked battles yet.
          </p>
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
        {eventLog.length ? (
          eventLog.map((line, index) => (
            <div
              className="rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3 text-sm text-muted-foreground"
              key={`${line}-${index}`}
            >
              {line}
            </div>
          ))
        ) : (
          <p className="text-sm text-muted-foreground">
            Match events will appear here.
          </p>
        )}
      </div>
    </section>
  );
}

function LoadingPanel({
  label = "Loading Debug Duel...",
}: {
  label?: string;
}) {
  return (
    <div className="mx-auto flex min-h-[320px] w-full max-w-3xl items-center justify-center rounded-3xl border border-white/10 bg-white/[0.03]">
      <div className="text-center">
        <Loader2 className="mx-auto h-8 w-8 animate-spin text-primary" />
        <p className="mt-4 text-sm text-muted-foreground">{label}</p>
      </div>
    </div>
  );
}

function RoundTransitionPanel() {
  return (
    <div className="mx-auto flex min-h-[420px] w-full max-w-4xl items-center justify-center rounded-3xl border border-white/10 bg-[#09111d]/90 p-6">
      <div className="text-center">
        <Loader2 className="mx-auto h-8 w-8 animate-spin text-primary" />
        <h2 className="mt-4 text-xl font-semibold text-white">
          Preparing the next round
        </h2>
        <p className="mt-2 text-sm text-muted-foreground">
          Scores are locked in. The next question is loading.
        </p>
      </div>
    </div>
  );
}

function MetricPill({
  icon,
  label,
  value,
}: {
  icon: ReactNode;
  label: string;
  value: string;
}) {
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

function CardMetric({
  label,
  value,
  detail,
}: {
  label: string;
  value: string;
  detail: string;
}) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-4">
      <p className="text-xs uppercase tracking-[0.2em] text-tertiary">
        {label}
      </p>
      <p className="mt-2 text-2xl font-semibold text-white">{value}</p>
      <p className="mt-1 text-sm text-muted-foreground">{detail}</p>
    </div>
  );
}

function ChallengeBadge({ difficulty }: { difficulty: number }) {
  return (
    <span className="rounded-full border border-primary/20 bg-primary/10 px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-primary">
      Elo {difficulty}
    </span>
  );
}

function InfoCard({
  title,
  icon,
  children,
}: {
  title: string;
  icon: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
      <div className="flex items-center gap-2 text-sm font-semibold text-white">
        <span className="text-primary">{icon}</span>
        {title}
      </div>
      <div className="mt-3 text-sm leading-6 text-muted-foreground">
        {children}
      </div>
    </div>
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
