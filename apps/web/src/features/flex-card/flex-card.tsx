"use client";

import { useState } from "react";
import { Crown, Gauge, Medal, Share2, Shield, Sparkles, Star, Target, X, Zap } from "lucide-react";

import type { FlexCard } from "@/types/api";

export function FlexCardOverlay({
  card,
  error,
  loading = false,
  onClose,
}: {
  card?: FlexCard | null;
  error?: string | null;
  loading?: boolean;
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
      <div className="max-h-[calc(100vh-1rem)] w-[min(92vw,380px)] overflow-y-auto py-2">
        {loading ? (
          <div className="mb-3 rounded-xl border border-primary/20 bg-primary/10 px-4 py-3 text-center text-sm text-muted-foreground">
            Generating your latest flex card...
          </div>
        ) : null}
        {error ? (
          <div className="mb-3 rounded-xl border border-red-400/20 bg-red-500/10 px-4 py-3 text-center text-sm text-red-200">
            {error}
          </div>
        ) : null}
        <FlexCardArtifact card={card} />
      </div>
    </div>
  );
}

function FlexCardArtifact({ card }: { card?: FlexCard | null }) {
  const safeCard = card ?? fallbackFlexCard;
  const metrics = safeCard.metrics.length ? safeCard.metrics : fallbackFlexCard.metrics;
  const signatureStats = safeCard.signatureStats.length
    ? safeCard.signatureStats
    : fallbackFlexCard.signatureStats;
  const badges = safeCard.badges.length ? safeCard.badges : fallbackFlexCard.badges;
  const [selectedMetric, setSelectedMetric] = useState<FlexCard["metrics"][number] | null>(null);
  const [photoFailed, setPhotoFailed] = useState(false);
  const highlightedMetric = selectedMetric ?? metrics[0];
  const accent = safeCard.accentColor || "#2fd9f4";
  const secondaryAccent = "#ffcf5a";
  const topSkill = signatureStats.find((stat) => stat.label.toLowerCase() === "top skill")?.value;
  const displayTitle = displayFlexCardTitle(safeCard, topSkill);
  const displayTrait = displayFlexCardTrait(safeCard);
  const initials = displayTitle
    .split(/\s+/)
    .map((part) => part[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();
  const canShowPhoto = Boolean(safeCard.photoUrl) && !photoFailed;

  return (
    <article
      className="relative mx-auto w-full overflow-hidden rounded-[24px] border border-yellow-200/30 bg-black p-2 shadow-2xl"
      style={{
        background: `linear-gradient(135deg, ${accent}55 0%, rgba(255,207,90,0.22) 28%, #070707 29%, #16100a 58%, #050505 100%)`,
        boxShadow: `0 28px 70px rgba(0,0,0,0.55), 0 0 28px ${accent}26, inset 0 0 0 1px rgba(255,255,255,0.08)`,
      }}
    >
      <div className="pointer-events-none absolute -right-12 top-10 h-40 w-40 rotate-12 rounded-3xl border border-yellow-100/10" />
      <div className="pointer-events-none absolute -left-16 bottom-16 h-44 w-44 -rotate-12 rounded-full border border-white/10" />

      <div className="relative flex flex-col rounded-[20px] border border-yellow-100/25 bg-[linear-gradient(160deg,rgba(255,255,255,0.12),rgba(255,255,255,0.025)_34%,rgba(0,0,0,0.44))] p-2.5">
        <div className="flex items-center justify-between gap-2 border-b border-yellow-100/20 pb-1.5">
          <span className="inline-flex items-center gap-1.5 rounded-full border border-yellow-100/25 bg-black/35 px-2.5 py-1 font-mono text-[9px] uppercase text-yellow-100">
            <Crown className="h-3 w-3" aria-hidden="true" />
            CodePulse XI
          </span>
          <button
            className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-black/35 px-2.5 py-1 font-mono text-[9px] uppercase text-muted-foreground transition hover:border-primary/40 hover:text-primary"
            title="Share card coming soon"
            type="button"
          >
            <Share2 className="h-3 w-3" aria-hidden="true" />
            Share
          </button>
        </div>

        <div className="mt-2.5 grid grid-cols-[72px_1fr_66px] gap-2.5">
          <div
            className="rounded-xl border border-yellow-100/25 bg-black/45 p-2 text-center"
            style={{ boxShadow: `inset 0 3px 0 ${secondaryAccent}` }}
          >
            <p className="font-mono text-[8px] uppercase text-yellow-100/75">overall</p>
            <p className="mt-1 text-3xl font-black leading-none" style={{ color: secondaryAccent }}>
              {safeCard.overallScore}
            </p>
            <p className="mt-1 font-mono text-[8px] uppercase text-muted-foreground">ovr</p>
          </div>

          <div className="min-w-0">
            <p className="truncate font-mono text-[9px] uppercase" style={{ color: accent }}>
              {safeCard.handle}
            </p>
            <h2
              className="mt-1 line-clamp-2 text-[1.32rem] font-black uppercase leading-[0.98] tracking-wide"
              title={displayTitle}
            >
              {displayTitle}
            </h2>
            <p className="mt-2 truncate rounded-full border border-white/10 bg-black/35 px-2 py-1 text-[11px] font-semibold text-white/75">
              {displayTrait}
            </p>
          </div>

          <div className="rounded-xl border border-white/10 bg-black/35 p-2 text-center">
            <Medal className="mx-auto h-4 w-4" style={{ color: accent }} aria-hidden="true" />
            <p className="mt-2 line-clamp-3 text-[10px] font-bold uppercase leading-4">
              {safeCard.rankLabel}
            </p>
          </div>
        </div>

        <div className="relative mt-2.5 h-[142px] shrink-0 overflow-hidden rounded-[18px] border border-yellow-100/25 bg-black/45 sm:h-[152px]">
          <div
            className="absolute inset-0 flex items-center justify-center text-7xl font-black text-white/15"
            style={{
              background: `radial-gradient(circle at 50% 18%, ${accent}44, transparent 32%), linear-gradient(180deg, rgba(255,255,255,0.08), rgba(0,0,0,0.18))`,
            }}
          >
            {initials || "CP"}
          </div>
          {canShowPhoto ? (
            <img
              alt={safeCard.photoAlt || displayTitle}
              className="relative h-full w-full object-cover object-center"
              onError={() => setPhotoFailed(true)}
              src={safeCard.photoUrl}
            />
          ) : null}
          <div className="absolute left-3 top-3 rounded-full border border-white/15 bg-black/55 px-2 py-1 font-mono text-[9px] uppercase text-white/70">
            {safeCard.primaryPlatform || "all"} card
          </div>
          <div className="absolute bottom-3 left-3 right-3 rounded-2xl border border-white/10 bg-black/70 p-3 backdrop-blur">
            <p className="line-clamp-2 text-xs font-semibold leading-5">{safeCard.tagline}</p>
            <p className="mt-2 truncate font-mono text-[8px] uppercase text-white/45">{safeCard.photoSource}</p>
          </div>
        </div>

        <div className="mt-2.5 grid grid-cols-4 gap-1.5">
          {signatureStats.slice(0, 4).map((stat) => (
            <div className="rounded-lg border border-white/10 bg-black/35 px-1.5 py-1.5 text-center" key={stat.label}>
              <p className="truncate font-mono text-[7px] uppercase text-muted-foreground">{stat.label}</p>
              <p className="mt-1 line-clamp-2 min-h-7 text-[11px] font-black leading-3" style={{ color: accent }} title={stat.value}>
                {stat.value}
              </p>
            </div>
          ))}
        </div>

        <div className="mt-2.5 grid grid-cols-2 gap-1.5">
          {metrics.slice(0, 6).map((metric) => (
            <FlexCardMetricTile
              accent={accent}
              active={highlightedMetric?.name === metric.name}
              key={metric.name}
              metric={metric}
              onSelect={() => setSelectedMetric(metric)}
            />
          ))}
        </div>

        <div className="mt-2.5 rounded-xl border border-yellow-100/20 bg-black/45 p-2.5">
          <div className="flex items-start justify-between gap-3">
            <div>
              <p className="font-mono text-[9px] uppercase text-muted-foreground">featured stat</p>
              <h3 className="mt-1 text-xs font-black uppercase">{highlightedMetric?.name}</h3>
            </div>
            <span
              className="rounded-full px-2 py-1 font-mono text-[9px] uppercase text-black"
              style={{ backgroundColor: secondaryAccent }}
            >
              {highlightedMetric?.label}
            </span>
          </div>
          <p className="mt-1.5 line-clamp-2 text-[11px] leading-4 text-muted-foreground">{highlightedMetric?.detail}</p>
        </div>

        <div className="mt-2.5 flex flex-wrap gap-1.5">
          {badges.slice(0, 4).map((badge) => (
            <span
              className="rounded-full border border-white/10 bg-white/[0.05] px-2 py-1 text-[9px] font-semibold text-muted-foreground"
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

const metricIcons = [Zap, Target, Shield, Star, Gauge, Sparkles];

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
  const Icon = metricIcons[Math.abs(hashString(metric.name)) % metricIcons.length];
  const score = Math.max(0, Math.min(99, metric.score));

  return (
    <button
      className={`rounded-lg border p-2 text-left transition ${
        active ? "border-yellow-100/50 bg-yellow-100/[0.08]" : "border-white/10 bg-black/35 hover:border-white/25"
      }`}
      onClick={onSelect}
      type="button"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="flex min-w-0 items-center gap-2">
          <Icon className="h-3.5 w-3.5 shrink-0" style={{ color: accent }} aria-hidden="true" />
          <span className="truncate font-mono text-[8px] uppercase text-muted-foreground">
            {metricShortName(metric.name)}
          </span>
        </span>
        <span className="text-base font-black leading-none" style={{ color: accent }}>{score}</span>
      </div>
      <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-white/10">
        <div
          className="h-full rounded-full"
          style={{ backgroundColor: accent, width: `${Math.max(5, score)}%` }}
        />
      </div>
    </button>
  );
}

function metricShortName(value: string) {
  const normalized = value.trim();
  if (normalized.length <= 7) {
    return normalized;
  }
  return normalized
    .split(/\s+/)
    .map((part) => part.slice(0, 3))
    .join(" ");
}

function displayFlexCardTitle(card: FlexCard, topSkill?: string) {
  const title = card.title.trim();
  if (title && title.toLowerCase() !== "profile card") {
    return title;
  }

  const skill = topSkill?.trim();
  if (skill && skill.toLowerCase() !== "pending") {
    return `${skill} Specialist`;
  }

  return fallbackFlexCard.title;
}

function displayFlexCardTrait(card: FlexCard) {
  const trait = card.trait.trim();
  if (trait && trait.toLowerCase() !== "metric based") {
    return trait;
  }

  const bestMetric = card.metrics.reduce<FlexCard["metrics"][number] | null>(
    (best, metric) => (!best || metric.score > best.score ? metric : best),
    null,
  );

  return bestMetric ? `${bestMetric.name} first profile` : fallbackFlexCard.trait;
}

function hashString(value: string) {
  let hash = 0;
  for (let index = 0; index < value.length; index += 1) {
    hash = (hash << 5) - hash + value.charCodeAt(index);
    hash |= 0;
  }
  return hash;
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
