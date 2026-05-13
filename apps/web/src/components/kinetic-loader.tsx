"use client";

import { useEffect, useState } from "react";

// ---------------------------------------------------------------------------
// Kinetic loader – inspired by the "LOADING Kinetic" Behance animation.
// Black bg · bold glitch-sliced LOADING text · HUD chrome · progress bar.
// All animation is pure CSS keyframes injected once via a <style> tag.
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
  @keyframes kl-fade-out {
    0%   { opacity: 1; }
    80%  { opacity: 1; }
    100% { opacity: 0; }
  }
`;

const GLITCH_CHARS = "!<>-_\\/[]{}—=+*^?#ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";

function useGlitchText(target: string, active: boolean): string {
  const [display, setDisplay] = useState(target);

  useEffect(() => {
    if (!active) {
      setDisplay(target);
      return;
    }

    let iteration = 0;
    const total = target.length * 3;

    const id = setInterval(() => {
      setDisplay(
        target
          .split("")
          .map((char, i) => {
            if (i < Math.floor(iteration / 3)) return char;
            if (char === " ") return " ";
            return GLITCH_CHARS[Math.floor(Math.random() * GLITCH_CHARS.length)];
          })
          .join(""),
      );

      iteration++;
      if (iteration > total) clearInterval(id);
    }, 40);

    return () => clearInterval(id);
  }, [active, target]);

  return display;
}

// Sub-label that ticks through chars like a status update
function useCyclingStatus(): string {
  const statuses = [
    "FETCHING_PROFILE_DATA",
    "NORMALIZING_SUBMISSIONS",
    "COMPUTING_TOPIC_WEIGHTS",
    "BUILDING_RATING_GRAPH",
    "RUNNING_ANALYSIS_ENGINE",
    "GENERATING_DAILY_PLAN",
    "READY",
  ];
  const [idx, setIdx] = useState(0);

  useEffect(() => {
    const id = setInterval(() => {
      setIdx((prev) => (prev + 1) % statuses.length);
    }, 520);
    return () => clearInterval(id);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return statuses[idx]!;
}

export function KineticLoader() {
  const status = useCyclingStatus();
  const glitchedStatus = useGlitchText(status, true);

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
          // Fade out handled via parent removing component; add a subtle entry
          animation: "kl-fade-out 0.3s ease forwards",
          animationPlayState: "paused", // controlled externally
        }}
      >
        {/* Scan-line sweep */}
        <div
          aria-hidden
          style={{
            position: "absolute",
            inset: 0,
            pointerEvents: "none",
            overflow: "hidden",
          }}
        >
          <div
            style={{
              position: "absolute",
              left: 0,
              right: 0,
              height: "30%",
              background:
                "linear-gradient(180deg, transparent 0%, rgba(47,217,244,0.04) 50%, transparent 100%)",
              animation: "kl-scanline 2.4s linear infinite",
            }}
          />
          {/* Noise grid overlay */}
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
        <span
          aria-hidden
          style={{
            position: "absolute",
            top: 28,
            left: 32,
            fontFamily: "monospace",
            fontSize: 11,
            letterSpacing: "0.18em",
            color: "rgba(47,217,244,0.6)",
            textTransform: "uppercase",
          }}
        >
          [ FILE_01 ]
        </span>

        {/* HUD — top-right */}
        <span
          aria-hidden
          style={{
            position: "absolute",
            top: 28,
            right: 32,
            fontFamily: "monospace",
            fontSize: 11,
            letterSpacing: "0.18em",
            color: "rgba(47,217,244,0.6)",
            textTransform: "uppercase",
          }}
        >
          CPJ-2026·INIT
        </span>

        {/* Corner crosshairs */}
        {(
          [
            { top: 20, left: 20 },
            { top: 20, right: 20 },
            { bottom: 20, left: 20 },
            { bottom: 20, right: 20 },
          ] as React.CSSProperties[]
        ).map((pos, i) => (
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
              transform:
                i === 1
                  ? "rotate(90deg)"
                  : i === 2
                    ? "rotate(270deg)"
                    : i === 3
                      ? "rotate(180deg)"
                      : "none",
            }}
          >
            <path d="M0 5V0H5" stroke="#2FD9F4" strokeWidth="1.5" />
          </svg>
        ))}

        {/* ── Main LOADING word mark ── */}
        <div
          style={{
            position: "relative",
            userSelect: "none",
          }}
        >
          {/* Outline ghost layer (behind) */}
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
            LOADING
          </div>

          {/* Base white text */}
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
            LOADING

            {/* Glitch slice — layer A */}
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
              LOADING
            </div>

            {/* Glitch slice — layer B */}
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
              LOADING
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
            marginTop: 28,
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
              background:
                "linear-gradient(90deg, rgba(47,217,244,0.6), rgba(150,130,255,0.9))",
              animation: "kl-bar-fill 1.8s cubic-bezier(0.4,0,0.2,1) forwards",
              borderRadius: 2,
            }}
          />
        </div>

        {/* HUD — bottom-left */}
        <span
          aria-hidden
          style={{
            position: "absolute",
            bottom: 28,
            left: 32,
            fontFamily: "monospace",
            fontSize: 11,
            letterSpacing: "0.18em",
            color: "rgba(255,255,255,0.3)",
            textTransform: "uppercase",
          }}
        >
          PLEASE WAIT...
        </span>

        {/* HUD — bottom-right */}
        <span
          aria-hidden
          style={{
            position: "absolute",
            bottom: 28,
            right: 32,
            fontFamily: "monospace",
            fontSize: 11,
            letterSpacing: "0.18em",
            color: "rgba(47,217,244,0.45)",
          }}
        >
          SV0001A·CPJ
        </span>
      </div>
    </>
  );
}
