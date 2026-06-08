"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowRight,
  Bolt,
  CheckCircle2,
  Clock3,
  Crown,
  Flame,
  Flag,
  Loader2,
  Play,
  RefreshCw,
  Shield,
  Swords,
  Trophy,
  XCircle,
} from "lucide-react";

import { apiBaseUrl, apiDelete, apiGet, apiPost } from "@/lib/api";
import { getAuthToken } from "@/lib/auth-session";
import type {
  DebugDuelChallenge,
  DebugDuelJoinResponse,
  DebugDuelLeaderboardEntry,
  DebugDuelMatch,
  DebugDuelMatchSnapshot,
  DebugDuelPlayer,
  DebugDuelStateResponse,
  DebugDuelSubmitResponse,
  DebugDuelVisibleTest,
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

const starterCode = `// Fix the boundary bug so both sample cases pass.
int search(vector<int>& a, int target) {
  int low = 0, high = (int)a.size();
  while (low < high) {
    int mid = (low + high) / 2;
    if (a[mid] < target) low = mid + 1;
    else high = mid;
  }
  return low;
}`;

export function DebugDuelView() {
  const [stage, setStage] = useState<DebugDuelStage>("lobby");
  const [challenges, setChallenges] = useState<DebugDuelChallenge[]>([]);
  const [leaderboard, setLeaderboard] = useState<DebugDuelLeaderboardEntry[]>([]);
  const [activeChallengeID, setActiveChallengeID] = useState<string | null>(null);
  const [queue, setQueue] = useState<DebugDuelJoinResponse["queued"] | null>(null);
  const [match, setMatch] = useState<DebugDuelMatchSnapshot | null>(null);
  const [editorValue, setEditorValue] = useState(starterCode);
  const [language, setLanguage] = useState("cpp");
  const [opponentMode, setOpponentMode] = useState<OpponentMode>("auto");
  const [loading, setLoading] = useState(true);
  const [joining, setJoining] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [socketState, setSocketState] = useState<"idle" | "connecting" | "connected" | "closed">("idle");
  const [eventLog, setEventLog] = useState<string[]>([]);
  const [visibleTestCount, setVisibleTestCount] = useState({ passed: 0, total: 0 });
  const [ratingDelta, setRatingDelta] = useState<number | null>(null);
  const socketRef = useRef<WebSocket | null>(null);
  const currentUserID = useMemo(() => decodeTokenSubject(getAuthToken()), []);

  const selectedChallenge = useMemo(() => {
    return challenges.find((challenge) => challenge.id === activeChallengeID) ?? challenges[0] ?? null;
  }, [activeChallengeID, challenges]);

  useEffect(() => {
    let cancelled = false;

    async function load() {
      try {
        setLoading(true);
        setError(null);
        const [challengeResponse, leaderboardResponse, stateResponse] = await Promise.all([
          apiGet<{ challenges: DebugDuelChallenge[] }>("/debug-duel/challenges"),
          apiGet<{ entries: DebugDuelLeaderboardEntry[] }>("/debug-duel/leaderboard"),
          apiGet<DebugDuelStateResponse>("/debug-duel/state"),
        ]);

        if (cancelled) {
          return;
        }

        setChallenges(challengeResponse.challenges);
        setLeaderboard(leaderboardResponse.entries);

        if (stateResponse.match) {
          hydrateMatch(stateResponse.match);
          setStage(stateResponse.match.match.status === "finished" ? "result" : "arena");
        } else if (stateResponse.queue) {
          setQueue(stateResponse.queue);
          setStage("queue");
        }

        const firstChallenge = challengeResponse.challenges[0];
        if (firstChallenge) {
          setActiveChallengeID((current) => current ?? firstChallenge.id);
          setEditorValue((current) => current === starterCode ? firstChallenge.buggyCode : current);
          setLanguage((current) => current || firstChallenge.language || "cpp");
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
    if (!match) {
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
      `${wsBase}/debug-duel/ws/${encodeURIComponent(match.match.id)}?access_token=${encodeURIComponent(token)}`,
    );
    socketRef.current = socket;
    setSocketState("connecting");

    socket.onopen = () => setSocketState("connected");
    socket.onclose = () => setSocketState("closed");
    socket.onerror = () => setSocketState("closed");
    socket.onmessage = (event) => {
      try {
        const payload = JSON.parse(event.data) as WebSocketEvent;
        appendEvent(payload.type);

        if (payload.type === "match_state_sync" || payload.type === "match_found") {
          hydrateMatch(payload.data as DebugDuelMatchSnapshot);
          setStage("arena");
        }
        if (payload.type === "queue_state_sync") {
          setQueue(payload.data as DebugDuelJoinResponse["queued"]);
          setStage("queue");
        }
        if (payload.type === "timer_update") {
          const data = payload.data as { secondsLeft?: number } | undefined;
          if (data?.secondsLeft != null) {
            setMatch((current) => current ? { ...current, secondsLeft: data.secondsLeft ?? current.secondsLeft } : current);
          }
        }
        if (payload.type === "opponent_solved") {
          appendEvent("opponent solved");
        }
        if (payload.type === "match_finished") {
          hydrateMatch(payload.data as DebugDuelMatchSnapshot);
          setStage("result");
          setRatingDelta(16);
        }
      } catch {
        // ignore malformed event payloads
      }
    };

    return () => {
      socket.close();
      socketRef.current = null;
    };
  }, [match]);

  function hydrateMatch(snapshot: DebugDuelMatchSnapshot) {
    setMatch(snapshot);
    setStage(snapshot.match.status === "finished" ? "result" : "arena");
    setActiveChallengeID(snapshot.challenge.id);
    setLanguage(snapshot.challenge.language);
    setEditorValue(snapshot.challenge.buggyCode);
    setVisibleTestCount({
      passed: snapshot.submissions.at(-1)?.visiblePassed ?? 0,
      total: snapshot.submissions.at(-1)?.visibleTotal ?? snapshot.challenge.visibleTests.length,
    });
  }

  function appendEvent(label: string) {
    setEventLog((current) => [label, ...current].slice(0, 6));
  }

  async function joinQueue() {
    if (!selectedChallenge) {
      setError("No published challenges are available yet.");
      return;
    }

    try {
      setJoining(true);
      setError(null);
      const result = await apiPost<DebugDuelJoinResponse, { language: string; opponentMode: OpponentMode }>(
        "/debug-duel/queue",
        { language, opponentMode },
      );
      setQueue(result.queued ?? null);
      setStage(result.match ? "arena" : "queue");
      if (result.match) {
        hydrateMatch(result.match);
      }
      appendEvent("queued for match");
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
      setStage("lobby");
      appendEvent("left queue");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to leave the queue");
    }
  }

  async function submitCode() {
    if (!match) {
      return;
    }

    try {
      setSubmitting(true);
      setError(null);
      const result = await apiPost<DebugDuelSubmitResponse, { language: string; sourceCode: string }>(
        `/debug-duel/matches/${encodeURIComponent(match.match.id)}/submit`,
        { language, sourceCode: editorValue },
      );
      setMatch(result.match);
      setVisibleTestCount({ passed: result.submission.visiblePassed, total: result.submission.visibleTotal });
      if (result.match.match.status === "finished") {
        setStage("result");
        setRatingDelta(18);
      }
      appendEvent(`submission ${result.submission.verdict}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to submit code");
    } finally {
      setSubmitting(false);
    }
  }

  const activeMatch = match?.match ?? null;
  const challenge = match?.challenge ?? selectedChallenge;
  const opponent = activeMatch
    ? activeMatch.players.find((player) => currentUserID ? player.userId !== currentUserID : player.isComputer) ??
      activeMatch.players.find((player) => player.userId !== activeMatch.players[0]?.userId) ??
      undefined
    : undefined;

  return (
    <main className="debug-duel-grid min-h-screen bg-[#05070b] text-foreground">
      <section className="mx-auto flex min-h-screen w-full max-w-7xl flex-col gap-6 px-4 py-6 md:px-6 md:py-8">
        <header className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[linear-gradient(135deg,rgba(12,16,28,0.96),rgba(4,6,10,0.96)_45%,rgba(20,11,28,0.92))] p-6 shadow-[0_0_60px_rgba(47,217,244,0.05)] md:p-8">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">
                live competitive debugging
              </p>
              <h1 className="mt-3 text-4xl font-semibold tracking-tight text-white md:text-5xl">
                Debug Duel
              </h1>
              <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground md:text-base">
                Fix the hidden bug set faster than your opponent. Visible samples are live, hidden tests are server-side, and every submit is another swing at the rating ladder.
              </p>
            </div>
            <div className="grid gap-3 sm:grid-cols-3">
              <MetricPill icon={<Trophy className="h-4 w-4" />} label="Season" value="Ranked" />
              <MetricPill icon={<Bolt className="h-4 w-4" />} label="Queue" value={queue ? queue.status : "idle"} />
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
            challenge={challenge}
            challenges={challenges}
            leaderboard={leaderboard}
            language={language}
            onChallengeChange={(id) => {
              setActiveChallengeID(id);
              const next = challenges.find((candidate) => candidate.id === id);
              if (next) {
                setEditorValue(next.buggyCode);
                setLanguage(next.language);
              }
            }}
            onJoin={joinQueue}
            joining={joining}
            onLanguageChange={setLanguage}
            opponentMode={opponentMode}
            onOpponentModeChange={setOpponentMode}
            eventLog={eventLog}
          />
        ) : stage === "queue" ? (
          <QueuePanel queue={queue} onCancel={leaveQueue} />
        ) : stage === "arena" && match && challenge ? (
          <ArenaPanel
            activeMatch={activeMatch}
            challenge={challenge}
            editorValue={editorValue}
            eventLog={eventLog}
            language={language}
            opponent={opponent}
            onEditorChange={setEditorValue}
            onSubmit={submitCode}
            onLeaveQueue={leaveQueue}
            submitting={submitting}
            visibleTestCount={visibleTestCount}
          />
        ) : match ? (
          <ResultPanel match={match} ratingDelta={ratingDelta} onRematch={() => {
            setStage("lobby");
            setMatch(null);
            setRatingDelta(null);
          }} />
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
  challenge,
  challenges,
  leaderboard,
  language,
  onChallengeChange,
  onJoin,
  joining,
  onLanguageChange,
  opponentMode,
  onOpponentModeChange,
  eventLog,
}: {
  challenge: DebugDuelChallenge | null;
  challenges: DebugDuelChallenge[];
  leaderboard: DebugDuelLeaderboardEntry[];
  language: string;
  onChallengeChange: (id: string) => void;
  onJoin: () => void;
  joining: boolean;
  onLanguageChange: (value: string) => void;
  opponentMode: OpponentMode;
  onOpponentModeChange: (value: OpponentMode) => void;
  eventLog: string[];
}) {
  const modes: Array<{ value: OpponentMode; label: string; detail: string }> = [
    { value: "auto", label: "Auto fallback", detail: "Try a live player, then start a bot duel." },
    { value: "live", label: "Live only", detail: "Wait in queue for a nearby human player." },
    { value: "computer", label: "Computer", detail: "Start instantly against CodePulse Bot." },
  ];

  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1.2fr)_minmax(340px,0.8fr)]">
      <div className="grid gap-6">
        <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">matchmaking bay</p>
              <h2 className="mt-2 text-2xl font-semibold text-white">Enter the queue</h2>
            </div>
            <button
              className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-glow transition hover:-translate-y-0.5 disabled:cursor-not-allowed disabled:opacity-60"
              disabled={joining || !challenge}
              onClick={() => { void onJoin(); }}
              type="button"
            >
              {joining ? <Loader2 className="h-4 w-4 animate-spin" /> : <Play className="h-4 w-4" />}
              Play Debug Duel
            </button>
          </div>

          <div className="mt-6 grid gap-4 md:grid-cols-2">
            <CardMetric label="Match format" value="1v1 ranked" detail="Short, repeatable sessions" />
            <CardMetric label="Session length" value={`${challenge ? Math.round(challenge.timeLimitMs / 1000) : 180}s`} detail="Timer-driven race" />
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
              <div className="flex items-center justify-between gap-3">
                <div>
                  <p className="text-xs uppercase tracking-[0.2em] text-tertiary">selected challenge</p>
                  <h3 className="mt-1 text-xl font-semibold text-white">{challenge?.title ?? "No challenge loaded"}</h3>
                </div>
                {challenge ? <ChallengeBadge difficulty={challenge.difficulty} /> : null}
              </div>
              <p className="mt-3 text-sm leading-6 text-muted-foreground">
                {challenge?.statement ?? "Refresh after the backend migration lands to load published challenges."}
              </p>
              {challenge ? (
                <div className="mt-4 flex flex-wrap gap-2">
                  {challenge.tags.map((tag) => (
                    <span key={tag} className="rounded-full border border-white/10 bg-white/[0.03] px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">
                      {tag}
                    </span>
                  ))}
                </div>
              ) : null}
            </div>
            <div className="rounded-2xl border border-white/10 bg-[#060910] p-4">
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">language</p>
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
                V1 uses a lightweight server-side bug checker, so the language choice is mostly for display and future sandbox compatibility.
              </p>
            </div>
          </div>
        </section>

        <section className="debug-duel-appear glass-panel rounded-3xl border border-white/10 bg-[#08101c]/80 p-6">
          <div className="flex items-center justify-between gap-3">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">challenge board</p>
              <h3 className="mt-2 text-xl font-semibold text-white">Pick your bug arena</h3>
            </div>
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">
              {challenges.length} live challenges
            </span>
          </div>
          <div className="mt-4 grid gap-3 md:grid-cols-2">
            {challenges.map((item) => (
              <button
                key={item.id}
                className={`rounded-2xl border p-4 text-left transition ${item.id === challenge?.id ? "border-primary/40 bg-primary/10" : "border-white/10 bg-white/[0.03] hover:border-white/20 hover:bg-white/[0.05]"}`}
                onClick={() => onChallengeChange(item.id)}
                type="button"
              >
                <div className="flex items-center justify-between gap-3">
                  <h4 className="font-semibold text-white">{item.title}</h4>
                  <ChallengeBadge difficulty={item.difficulty} />
                </div>
                <p className="mt-2 line-clamp-2 text-sm leading-6 text-muted-foreground">{item.statement}</p>
              </button>
            ))}
          </div>
        </section>
      </div>

      <aside className="grid gap-6">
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
          </div>
        </section>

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
              <p className="text-sm text-muted-foreground">Start the queue to see socket events, countdown updates, and match results.</p>
            )}
          </div>
        </section>
      </aside>
    </div>
  );
}

function QueuePanel({ queue, onCancel }: { queue: DebugDuelJoinResponse["queued"] | null; onCancel: () => void }) {
  return (
    <section className="debug-duel-appear mx-auto grid max-w-4xl gap-6 rounded-3xl border border-white/10 bg-[linear-gradient(135deg,rgba(12,16,28,0.96),rgba(8,11,18,0.98)_50%,rgba(33,16,46,0.92))] p-6 md:p-8">
      <div className="flex items-center justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">matchmaking</p>
          <h2 className="mt-2 text-3xl font-semibold text-white">Searching for an equal fight</h2>
          <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground">{queue ? `Queued in bucket ${queue.ratingBucket}. The matcher will widen nearby buckets if wait time grows.` : "Waiting for queue state..."}</p>
        </div>
        <button className="inline-flex h-11 items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 text-sm font-semibold text-muted-foreground transition hover:border-white/20 hover:text-white" onClick={onCancel} type="button">
          <XCircle className="h-4 w-4" />
          Cancel
        </button>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <CardMetric label="Rating" value={queue ? String(queue.rating) : "--"} detail="Used for match buckets" />
        <CardMetric label="Language" value={queue?.language ?? "--"} detail="Editor + future sandbox" />
        <CardMetric label="Expires" value={queue ? new Date(queue.expiresAt).toLocaleTimeString() : "--"} detail="Auto-cancel on timeout" />
      </div>

      <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
        <div className="flex items-center gap-4">
          <div className="flex h-16 w-16 items-center justify-center rounded-full border border-primary/30 bg-primary/10 text-primary">
            <Loader2 className="h-8 w-8 animate-spin" />
          </div>
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-tertiary">queue active</p>
            <p className="mt-1 text-sm text-muted-foreground">A match appears as soon as a nearby player is online.</p>
          </div>
        </div>
      </div>
    </section>
  );
}

function ArenaPanel({
  activeMatch,
  challenge,
  editorValue,
  eventLog,
  language,
  opponent,
  onEditorChange,
  onSubmit,
  onLeaveQueue,
  submitting,
  visibleTestCount,
}: {
  activeMatch: DebugDuelMatch | null;
  challenge: DebugDuelChallenge;
  editorValue: string;
  eventLog: string[];
  language: string;
  opponent: DebugDuelPlayer | undefined;
  onEditorChange: (value: string) => void;
  onSubmit: () => void;
  onLeaveQueue: () => void;
  submitting: boolean;
  visibleTestCount: { passed: number; total: number };
}) {
  const secondsLeft = activeMatch?.secondsRemaining ?? Math.ceil((activeMatch?.timerSeconds ?? 0) / 1);
  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1.35fr)_minmax(320px,0.8fr)]">
      <section className="debug-duel-appear grid gap-4 rounded-3xl border border-white/10 bg-[#09111d]/90 p-4 shadow-[0_0_80px_rgba(0,0,0,0.35)] md:p-5">
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-white/10 bg-white/[0.03] px-4 py-3">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-[0.25em] text-tertiary">debug arena</p>
            <h2 className="mt-1 text-xl font-semibold text-white">{challenge.title}</h2>
          </div>
          <div className="debug-duel-timer rounded-2xl border border-primary/20 bg-primary/10 px-4 py-2 text-center text-primary">
            <p className="text-[10px] uppercase tracking-[0.25em]">time left</p>
            <p className="text-2xl font-semibold">{Math.max(0, secondsLeft)}s</p>
          </div>
        </div>

        <div className="grid gap-4 lg:grid-cols-[minmax(0,1.2fr)_minmax(280px,0.75fr)]">
          <div className="rounded-3xl border border-white/10 bg-[#05070b] p-4">
            <div className="flex items-center justify-between gap-3">
              <div>
                <p className="text-xs uppercase tracking-[0.2em] text-tertiary">code editor</p>
                <h3 className="mt-1 text-lg font-semibold text-white">Patch the bug fast</h3>
              </div>
              <span className="rounded-full border border-white/10 bg-white/[0.03] px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">
                {language}
              </span>
            </div>
            <textarea
              className="mt-4 min-h-[420px] w-full rounded-2xl border border-white/10 bg-black/70 p-4 font-mono text-[13px] leading-6 text-foreground outline-none transition placeholder:text-muted-foreground focus:border-primary/50"
              spellCheck={false}
              value={editorValue}
              onChange={(event) => onEditorChange(event.target.value)}
            />
            <div className="mt-4 flex flex-wrap gap-3">
              <button className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-glow transition hover:-translate-y-0.5 disabled:cursor-not-allowed disabled:opacity-60" disabled={submitting} onClick={onSubmit} type="button">
                {submitting ? <Loader2 className="h-4 w-4 animate-spin" /> : <ArrowRight className="h-4 w-4" />}
                Submit code
              </button>
              <button className="inline-flex h-11 items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 text-sm font-semibold text-muted-foreground transition hover:border-white/20 hover:text-white" onClick={onLeaveQueue} type="button">
                <RefreshCw className="h-4 w-4" />
                Leave queue
              </button>
            </div>
          </div>

          <div className="grid gap-4">
            <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-4">
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">opponent radar</p>
              <h3 className="mt-2 text-lg font-semibold text-white">{opponent?.username ?? "Waiting..."}</h3>
              <p className="mt-2 text-sm text-muted-foreground">
                {opponent ? `Rating ${opponent.rating}. They need the same bug set, same timer, same pressure.` : "Your opponent snapshot appears once the match is live."}
              </p>
            </div>

            <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-4">
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">visible tests</p>
              <div className="mt-3 space-y-3">
                {challenge.visibleTests.map((test) => (
                  <VisibleTestCard key={test.name} test={test} />
                ))}
              </div>
              <div className="mt-4 flex items-center justify-between rounded-2xl border border-white/10 bg-black/40 px-4 py-3">
                <div>
                  <p className="text-xs uppercase tracking-[0.2em] text-tertiary">current pass rate</p>
                  <p className="text-2xl font-semibold text-white">{visibleTestCount.passed}/{visibleTestCount.total}</p>
                </div>
                <CheckCircle2 className="h-6 w-6 text-success" />
              </div>
            </div>

            <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-4">
              <p className="text-xs uppercase tracking-[0.2em] text-tertiary">match feed</p>
              <div className="mt-3 space-y-2">
                {eventLog.length > 0 ? eventLog.map((line) => (
                  <div key={line} className="rounded-2xl border border-white/10 bg-black/30 px-3 py-2 text-sm text-muted-foreground">
                    {line}
                  </div>
                )) : (
                  <p className="text-sm text-muted-foreground">Socket events and opponent progress appear here.</p>
                )}
              </div>
            </div>
          </div>
        </div>
      </section>

      <aside className="grid gap-4">
        <InfoCard title="Challenge briefing" icon={<Swords className="h-4 w-4" />}>
          <p>{challenge.statement}</p>
          <div className="mt-4 flex flex-wrap gap-2">
            {challenge.tags.map((tag) => (
              <span key={tag} className="rounded-full border border-white/10 bg-white/[0.03] px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">
                {tag}
              </span>
            ))}
          </div>
        </InfoCard>

        <InfoCard title="Race pressure" icon={<Clock3 className="h-4 w-4" />}>
          <p>Short timer, unlimited submits, hidden tests only on the server. The faster fix wins the rating swing.</p>
        </InfoCard>

        <InfoCard title="Scoring model" icon={<Flag className="h-4 w-4" />}>
          <p>Visible samples give quick feedback. Hidden checks stay server-side, so accepted means the required bug pattern was fixed without leaking answer tokens.</p>
        </InfoCard>
      </aside>
    </div>
  );
}

function ResultPanel({
  match,
  ratingDelta,
  onRematch,
}: {
  match: DebugDuelMatchSnapshot;
  ratingDelta: number | null;
  onRematch: () => void;
}) {
  const winner = match.match.winnerUserId;
  return (
    <section className="debug-duel-appear mx-auto grid max-w-5xl gap-6 rounded-3xl border border-white/10 bg-[linear-gradient(135deg,rgba(12,16,28,0.96),rgba(7,9,14,0.98)_50%,rgba(31,16,43,0.92))] p-6 md:p-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-[0.3em] text-tertiary">match finished</p>
          <h2 className="mt-2 text-3xl font-semibold text-white">{winner ? "Victory secured" : "Time expired"}</h2>
          <p className="mt-2 text-sm text-muted-foreground">{match.match.finishReason ?? "timer_expired"}</p>
        </div>
        <div className={`rounded-2xl border px-4 py-3 text-center ${winner ? "border-success/30 bg-success/10 text-success" : "border-red-400/20 bg-red-500/10 text-red-100"}`}>
          <p className="text-[10px] uppercase tracking-[0.2em]">rating change</p>
          <p className="text-3xl font-semibold">{ratingDelta ?? 0 >= 0 ? "+" : ""}{ratingDelta ?? 0}</p>
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <CardMetric label="Visible tests" value={`${match.submissions.at(-1)?.visiblePassed ?? 0}/${match.challenge.visibleTests.length}`} detail="Sample test performance" />
        <CardMetric label="Hidden checks" value={`${match.submissions.at(-1)?.hiddenPassed ?? 0}/${match.submissions.at(-1)?.hiddenTotal ?? 0}`} detail="Server-side score" />
        <CardMetric label="Timer pressure" value={`${match.match.secondsRemaining}s`} detail="Time remaining at finish" />
      </div>

      <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(300px,0.7fr)]">
        <div className="rounded-3xl border border-white/10 bg-white/[0.03] p-5">
          <p className="text-xs uppercase tracking-[0.2em] text-tertiary">submissions</p>
          <div className="mt-4 space-y-3">
            {match.submissions.map((submission) => (
              <div key={submission.id} className="rounded-2xl border border-white/10 bg-black/30 px-4 py-3">
                <div className="flex items-center justify-between gap-3">
                  <p className="font-semibold text-white">Attempt {submission.attemptNo}</p>
                  <span className="rounded-full border border-primary/20 bg-primary/10 px-3 py-1 text-[11px] uppercase tracking-[0.16em] text-primary">
                    {submission.verdict}
                  </span>
                </div>
                <p className="mt-2 text-sm text-muted-foreground">Visible {submission.visiblePassed}/{submission.visibleTotal} • Hidden {submission.hiddenPassed}/{submission.hiddenTotal}</p>
              </div>
            ))}
          </div>
        </div>

        <div className="grid gap-4">
          <InfoCard title="Match summary" icon={<Crown className="h-4 w-4" />}>
            <p>Two players, one buggy snippet, unlimited iterations. The sharper diagnosis won the duel.</p>
          </InfoCard>
          <InfoCard title="Next step" icon={<ArrowRight className="h-4 w-4" />}>
            <button className="inline-flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-glow transition hover:-translate-y-0.5" onClick={onRematch} type="button">
              Play again
            </button>
          </InfoCard>
        </div>
      </div>
    </section>
  );
}

function LoadingPanel() {
  return (
    <div className="debug-duel-appear mx-auto flex min-h-[320px] max-w-3xl items-center justify-center rounded-3xl border border-white/10 bg-white/[0.03]">
      <div className="text-center">
        <Loader2 className="mx-auto h-8 w-8 animate-spin text-primary" />
        <p className="mt-4 text-sm text-muted-foreground">Loading challenges and duel state...</p>
      </div>
    </div>
  );
}

function MetricPill({ icon, label, value }: { icon: React.ReactNode; label: string; value: string }) {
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

function VisibleTestCard({ test }: { test: DebugDuelVisibleTest }) {
  return (
    <div className="rounded-2xl border border-white/10 bg-black/30 p-3">
      <div className="flex items-center justify-between gap-3">
        <p className="font-semibold text-white">{test.name}</p>
        <span className="rounded-full border border-white/10 bg-white/[0.03] px-2 py-1 text-[11px] uppercase tracking-[0.14em] text-muted-foreground">
          sample
        </span>
      </div>
      <p className="mt-2 text-xs text-muted-foreground">Input: {test.input}</p>
      <p className="mt-1 text-xs text-muted-foreground">Expected: {test.expected}</p>
    </div>
  );
}

function InfoCard({ title, icon, children }: { title: string; icon: React.ReactNode; children: React.ReactNode }) {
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
