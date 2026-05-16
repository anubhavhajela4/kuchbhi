"use client";

import { useState } from "react";
import { Share2, Trophy, X } from "lucide-react";

import type { FlexCard } from "@/types/api";

export function FlexCardOverlay({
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
  title: "Profile Card",
  trait: "Metric Based",
  tagline: "Sync a profile to generate a scored CP/DSA card.",
  handle: "unsynced profile",
  primaryPlatform: "all",
  photoUrl: "",
  photoSource: "generated",
  photoAlt: "Profile flex card visual",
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
