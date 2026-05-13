"use client";

import { type CSSProperties, useEffect, useState } from "react";

// ---------------------------------------------------------------------------
// Kinetic loader – inspired by the "LOADING Kinetic" Behance animation.
// · Main word cycles through 7-letter coding verbs with glitch slices
// · Status line cycles through engine phases
// · Coding fun-fact rotates below the progress bar
// ---------------------------------------------------------------------------

const CSS = `
  @keyframes kl-blink {
    0%, 49% { opacity: 1; }
    50%, 100% { opacity: 0; }
  }
  @keyframes kl-glitch-main {
    0%   { clip-path: inset(0 0 100% 0); transform: none; }
    5%   { clip-path: inset(18% 0 65% 0); transform: translate(-3px, 0) skewX(-1deg); }
    10%  { clip-path: inset(55% 0 22% 0); transform: translate(4px, 0) skewX(2deg); }
    15%  { clip-path: inset(0 0 100% 0); transform: none; }
    20%  { clip-path: inset(38% 0 44% 0); transform: translate(-2px, 0); }
    25%  { clip-path: inset(0 0 100% 0); transform: none; }
    100% { clip-path: inset(0 0 100% 0); transform: none; }
  }
  @keyframes kl-glitch-alt {
    0%   { clip-path: inset(100% 0 0 0); transform: none; opacity: 0; }
    5%   { clip-path: inset(60% 0 18% 0); transform: translate(5px, 0) skewX(3deg); opacity: 1; }
    10%  { clip-path: inset(10% 0 72% 0); transform: translate(-4px, 0); opacity: 1; }
    15%  { clip-path: inset(100% 0 0 0); transform: none; opacity: 0; }
    20%  { clip-path: inset(48% 0 34% 0); transform: translate(3px, 0) skewX(-2deg); opacity: 1; }
    25%  { clip-path: inset(100% 0 0 0); transform: none; opacity: 0; }
    100% { clip-path: inset(100% 0 0 0); transform: none; opacity: 0; }
  }
  @keyframes kl-outline-pulse {
    0%, 100% { opacity: 0.15; }
    50%       { opacity: 0.45; }
  }
  @keyframes kl-bar-fill {
    from { width: 0%; }
    to   { width: 100%; }
  }
  @keyframes kl-scanline {
    from { transform: translateY(-100%); }
    to   { transform: translateY(200%); }
  }
  @keyframes kl-fact-in {
    from { opacity: 0; transform: translateY(6px); }
    to   { opacity: 1; transform: translateY(0); }
  }
  @keyframes kl-fact-out {
    from { opacity: 1; transform: translateY(0); }
    to   { opacity: 0; transform: translateY(-6px); }
  }
`;

// ── Data ────────────────────────────────────────────────────────────────────

// All exactly 7 characters — keeps the glitch geometry consistent
const HEADLINE_WORDS = [
  "LOADING",
  "PARSING",
  "HACKING",
  "SOLVING",
  "RANKING",
  "COMPILE",
  "ANALYSE",
  "RUNNING",
] as const;

const FUN_FACTS = [
  {
    tag: "HISTORY",
    text: "The first 'computer bug' was a real one — a moth found inside a Harvard relay in 1947.",
  },
  {
    tag: "CP · CODEFORCES",
    text: "A Codeforces rating above 2400 puts you in the top 0.3 % of all competitive programmers worldwide.",
  },
  {
    tag: "ALGORITHMS",
    text: "Dijkstra invented his famous shortest-path algorithm in roughly 20 minutes — with no computer, just pen and paper.",
  },
  {
    tag: "ETYMOLOGY",
    text: "The word 'algorithm' comes from Al-Khwarizmi, a 9th-century Persian mathematician whose name was Latinised into 'algorismus'.",
  },
  {
    tag: "CP · LEETCODE",
    text: "Most FAANG engineers who ace interviews focus on the same ~150 LeetCode problems, not all 3 000+.",
  },
  {
    tag: "PYTHON",
    text: "Python is named after Monty Python's Flying Circus, not the snake. Guido van Rossum was a fan.",
  },
  {
    tag: "COMPLEXITY",
    text: "P vs NP is the biggest unsolved problem in CS. A $1 000 000 Millennium Prize awaits whoever cracks it.",
  },
  {
    tag: "BUG CULTURE",
    text: "'99 little bugs in the code… patch one down, compile around… 127 little bugs in the code.' — classic dev folklore.",
  },
  {
    tag: "TURING",
    text: "The Halting Problem — proved unsolvable by Alan Turing in 1936 — means no program can always tell if another program will run forever.",
  },
  {
    tag: "CP · CODECHEF",
    text: "CodeChef's Long Challenge contests run for 10 days, making them the most relaxed format in competitive programming.",
  },
];

const STATUSES = [
  "FETCHING_PROFILE_DATA",
  "NORMALIZING_SUBMISSIONS",
  "COMPUTING_TOPIC_WEIGHTS",
  "BUILDING_RATING_GRAPH",
  "RUNNING_ANALYSIS_ENGINE",
  "GENERATING_DAILY_PLAN",
  "READY",
];

const GLITCH_CHARS = "!<>-_\\/[]{}—=+*^?#ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";

// ── Hooks ───────────────────────────────────────────────────────────────────

function useGlitchText(target: string): string {
  const [display, setDisplay] = useState(target);

  useEffect(() => {
    let iteration = 0;
    const total = target.length * 3;

    const id = setInterval(() => {
      setDisplay(
        target
          .split("")
          .map((char, i) => {
            if (i < Math.floor(iteration / 3)) return char;
            if (char === " ") return " ";
            return GLITCH_CHARS[Math.floor(Math.random() * GLITCH_CHARS.length)]!;
          })
          .join(""),
      );
      iteration++;
      if (iteration > total) clearInterval(id);
    }, 38);

    return () => clearInterval(id);
  }, [target]);

  return display;
}

/** Cycles through an array at a fixed interval, returning [current, index]. */
function useCycling<T>(items: readonly T[], intervalMs: number): T {
  const [idx, setIdx] = useState(0);
  useEffect(() => {
    const id = setInterval(() => setIdx((p) => (p + 1) % items.length), intervalMs);
    return () => clearInterval(id);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [intervalMs]);
  return items[idx]!;
}

/** Shuffles facts randomly — each fact appears once per full cycle before repeating. */
function useFact() {
  // Start with sequential order (deterministic on server + client → no hydration mismatch).
  // Shuffle happens in useEffect which only runs on the client.
  const [deck, setDeck] = useState<number[]>(FUN_FACTS.map((_, i) => i));
  const [deckPos, setDeckPos] = useState(0);
  const [phase, setPhase] = useState<"in" | "out">("in");

  // Shuffle once on mount (client only)
  useEffect(() => {
    setDeck(shuffle(FUN_FACTS.map((_, i) => i)));
  }, []);

  const factIdx = deck[deckPos % deck.length]!;

  useEffect(() => {
    const showId = setTimeout(() => {
      setPhase("out");
      const swapId = setTimeout(() => {
        setDeckPos((prev) => {
          const next = prev + 1;
          if (next >= deck.length) {
            setDeck(shuffle(FUN_FACTS.map((_, i) => i)));
            return 0;
          }
          return next;
        });
        setPhase("in");
      }, 400);
      return () => clearTimeout(swapId);
    }, 4000);
    return () => clearTimeout(showId);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [factIdx]);

  return { fact: FUN_FACTS[factIdx]!, phase };
}

/** Fisher-Yates shuffle — returns a new shuffled array. */
function shuffle<T>(arr: T[]): T[] {
  const a = [...arr];
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j]!, a[i]!];
  }
  return a;
}

// ── Component ────────────────────────────────────────────────────────────────

export function KineticLoader() {
  const headline = useCycling(HEADLINE_WORDS, 2200);
  const status   = useCycling(STATUSES, 520);
  const glitchedStatus = useGlitchText(status);
  const { fact, phase } = useFact();

  return (
    <>
      <style>{CSS}</style>

      {/* Full-screen overlay */}
      <div
        style={{
          position: "fixed",
          inset: 0,
          zIndex: 9999,
          background: "#000",
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          justifyContent: "center",
          overflow: "hidden",
        }}
      >
        {/* Scan-line sweep */}
        <div aria-hidden style={{ position: "absolute", inset: 0, pointerEvents: "none", overflow: "hidden" }}>
          <div
            style={{
              position: "absolute",
              left: 0,
              right: 0,
              height: "30%",
              background: "linear-gradient(180deg, transparent 0%, rgba(47,217,244,0.04) 50%, transparent 100%)",
              animation: "kl-scanline 2.4s linear infinite",
            }}
          />
          {/* Horizontal noise grid */}
          <div
            style={{
              position: "absolute",
              inset: 0,
              backgroundImage:
                "repeating-linear-gradient(0deg, rgba(255,255,255,0.015) 0px, rgba(255,255,255,0.015) 1px, transparent 1px, transparent 4px)",
            }}
          />
        </div>

        {/* HUD — top-left */}
        <span aria-hidden style={hudStyle("top", "left")}>[ FILE_01 ]</span>

        {/* HUD — top-right */}
        <span aria-hidden style={hudStyle("top", "right")}>CPJ-2026·INIT</span>

        {/* Corner crosshairs */}
        {([
          { top: 20, left: 20 },
          { top: 20, right: 20 },
          { bottom: 20, left: 20 },
          { bottom: 20, right: 20 },
        ] as CSSProperties[]).map((pos, i) => (
          <svg
            aria-hidden
            key={i}
            width={16}
            height={16}
            viewBox="0 0 16 16"
            fill="none"
            style={{
              position: "absolute",
              ...pos,
              opacity: 0.3,
              transform: i === 1 ? "rotate(90deg)" : i === 2 ? "rotate(270deg)" : i === 3 ? "rotate(180deg)" : "none",
            }}
          >
            <path d="M0 5V0H5" stroke="#2FD9F4" strokeWidth="1.5" />
          </svg>
        ))}

        {/* ── Main glitch headline ── */}
        <div style={{ position: "relative", userSelect: "none" }}>
          {/* Outline ghost */}
          <div
            aria-hidden
            style={{
              position: "absolute",
              inset: 0,
              fontFamily: "monospace",
              fontSize: "clamp(60px, 12vw, 120px)",
              fontWeight: 900,
              letterSpacing: "-0.02em",
              color: "transparent",
              WebkitTextStroke: "1px rgba(47,217,244,0.5)",
              transform: "translate(3px, 3px)",
              animation: "kl-outline-pulse 1.8s ease-in-out infinite",
              pointerEvents: "none",
            }}
          >
            {headline}
          </div>

          {/* Base white word */}
          <div
            style={{
              fontFamily: "monospace",
              fontSize: "clamp(60px, 12vw, 120px)",
              fontWeight: 900,
              letterSpacing: "-0.02em",
              color: "#fff",
              position: "relative",
            }}
          >
            {headline}

            {/* Glitch slice A — cyan */}
            <div
              aria-hidden
              style={{
                position: "absolute",
                inset: 0,
                color: "rgba(47,217,244,0.9)",
                animation: "kl-glitch-main 3s steps(1) infinite",
                pointerEvents: "none",
              }}
            >
              {headline}
            </div>

            {/* Glitch slice B — purple */}
            <div
              aria-hidden
              style={{
                position: "absolute",
                inset: 0,
                color: "rgba(200,180,255,0.85)",
                animation: "kl-glitch-alt 3s steps(1) infinite",
                pointerEvents: "none",
              }}
            >
              {headline}
            </div>
          </div>
        </div>

        {/* Status line */}
        <p
          style={{
            fontFamily: "monospace",
            fontSize: 11,
            letterSpacing: "0.2em",
            color: "rgba(255,255,255,0.45)",
            marginTop: 20,
            textTransform: "uppercase",
            minWidth: 280,
            textAlign: "center",
          }}
        >
          {glitchedStatus}
          <span style={{ animation: "kl-blink 0.8s step-end infinite" }}>_</span>
        </p>

        {/* Progress bar */}
        <div
          style={{
            marginTop: 24,
            width: "clamp(240px, 40vw, 400px)",
            height: 2,
            background: "rgba(255,255,255,0.08)",
            borderRadius: 2,
            overflow: "hidden",
          }}
        >
          <div
            style={{
              height: "100%",
              background: "linear-gradient(90deg, rgba(47,217,244,0.6), rgba(150,130,255,0.9))",
              animation: "kl-bar-fill 1.8s cubic-bezier(0.4,0,0.2,1) forwards",
              borderRadius: 2,
            }}
          />
        </div>

        {/* ── Fun fact card ── */}
        <div
          style={{
            marginTop: 32,
            width: "clamp(280px, 46vw, 480px)",
            border: "1px solid rgba(47,217,244,0.15)",
            borderRadius: 6,
            padding: "14px 18px",
            background: "rgba(47,217,244,0.04)",
            animation: phase === "in" ? "kl-fact-in 0.4s ease forwards" : "kl-fact-out 0.4s ease forwards",
          }}
        >
          <p
            style={{
              fontFamily: "monospace",
              fontSize: 9,
              letterSpacing: "0.22em",
              color: "rgba(47,217,244,0.7)",
              textTransform: "uppercase",
              marginBottom: 8,
            }}
          >
            {"// DID YOU KNOW · "}{fact.tag}
          </p>
          <p
            style={{
              fontFamily: "monospace",
              fontSize: 12,
              lineHeight: 1.7,
              color: "rgba(255,255,255,0.55)",
            }}
          >
            {fact.text}
          </p>
        </div>

        {/* HUD — bottom-left */}
        <span aria-hidden style={{ ...hudStyle("bottom", "left"), color: "rgba(255,255,255,0.3)" }}>
          PLEASE WAIT...
        </span>

        {/* HUD — bottom-right */}
        <span aria-hidden style={hudStyle("bottom", "right")}>SV0001A·CPJ</span>
      </div>
    </>
  );
}

// ── Helpers ──────────────────────────────────────────────────────────────────

function hudStyle(
  v: "top" | "bottom",
  h: "left" | "right",
): React.CSSProperties {
  return {
    position: "absolute",
    [v]: 28,
    [h]: 32,
    fontFamily: "monospace",
    fontSize: 11,
    letterSpacing: "0.18em",
    color: "rgba(47,217,244,0.6)",
    textTransform: "uppercase",
  };
}
