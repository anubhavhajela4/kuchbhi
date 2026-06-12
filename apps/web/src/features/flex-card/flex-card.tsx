"use client";

import { useEffect, useRef, useState } from "react";
import { toPng } from "html-to-image";
import { Crown, Share2, X } from "lucide-react";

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
  useEffect(() => {
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";

    return () => {
      document.body.style.overflow = previousOverflow;
    };
  }, []);

  return (
    <div className="fixed inset-0 z-50 overflow-hidden bg-black/90 p-2 text-foreground backdrop-blur-xl">
      <p className="absolute left-4 top-3 z-10 font-mono text-[10px] uppercase tracking-[0.28em] text-tertiary">
        codepulse flex card
      </p>
      <button
        aria-label="Close flex card"
        className="absolute right-4 top-3 z-10 flex h-9 w-9 items-center justify-center rounded-lg border border-white/10 bg-white/[0.04] text-muted-foreground transition hover:border-primary/40 hover:text-foreground"
        onClick={onClose}
        type="button"
      >
        <X className="h-4 w-4" aria-hidden="true" />
      </button>

      {loading ? (
        <div className="absolute left-1/2 top-3 z-10 -translate-x-1/2 rounded-full border border-primary/20 bg-primary/10 px-4 py-1.5 text-xs text-muted-foreground">
          Generating latest card...
        </div>
      ) : null}

      {error ? (
        <div className="absolute left-1/2 top-11 z-10 -translate-x-1/2 rounded-full border border-red-400/20 bg-red-500/10 px-4 py-1.5 text-xs text-red-200">
          {error}
        </div>
      ) : null}

      <div className="mx-auto grid h-full max-w-5xl items-start justify-items-center pt-1">
        <FlexCardArtifact card={card} />
      </div>
    </div>
  );
}

function FlexCardArtifact({ card }: { card?: FlexCard | null }) {
  const safeCard = card ?? fallbackFlexCard;
  const metrics = normalizedMetrics(
    safeCard.metrics.length ? safeCard.metrics : fallbackFlexCard.metrics,
  );
  const signatureStats = safeCard.signatureStats.length
    ? safeCard.signatureStats
    : fallbackFlexCard.signatureStats;
  const badges = safeCard.badges.length ? safeCard.badges : fallbackFlexCard.badges;
  const cardRef = useRef<HTMLElement | null>(null);
  const [photoFailed, setPhotoFailed] = useState(false);
  const [shareMessage, setShareMessage] = useState<string | null>(null);
  const [sharing, setSharing] = useState(false);
  const accent = safeCard.accentColor || "#2fd9f4";
  const deepBlue = "#06125e";
  const topSkill = signatureStats.find((stat) => stat.label.toLowerCase() === "top skill")?.value;
  const displayTitle = displayFlexCardTitle(safeCard, topSkill, metrics);
  const displayName = displayFlexCardName(safeCard, displayTitle);
  const displayTrait = displayFlexCardTrait(safeCard);
  const rating = statValue(signatureStats, "rating", "Unrated");
  const solved = statValue(signatureStats, "solved", "0");
  const mainArena = statValue(signatureStats, "main arena", safeCard.primaryPlatform || "all");
  const badge = flexCardBadge(safeCard, badges, rating);
  const formScore = Math.max(0, Math.min(100, Math.round(safeCard.formScore ?? 0)));
  const canShowSyncedPhoto =
    Boolean(safeCard.photoUrl) && !photoFailed && !isGeneratedFlexPhoto(safeCard);
  const profilePhotoUrl = canShowSyncedPhoto
    ? safeCard.photoUrl
    : fallbackProfilePhoto(safeCard.handle || displayTitle);

  async function handleShareCard() {
    if (!cardRef.current || sharing) {
      return;
    }

    setSharing(true);
    setShareMessage(null);

    try {
      const blob = await renderCardPng(cardRef.current, fallbackProfilePhoto(displayName));
      const fileName = `${slugify(displayName)}-codepulse-flex-card.png`;
      const file = new File([blob], fileName, { type: "image/png" });
      const shareData: ShareData = {
        files: [file],
        text: "My CodePulse flex card",
        title: "CodePulse flex card",
      };

      if (navigator.canShare?.(shareData)) {
        await navigator.share(shareData);
        setShareMessage("Shared as PNG.");
        return;
      }

      downloadBlob(blob, fileName);
      setShareMessage("PNG downloaded. Share it from downloads.");
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") {
        return;
      }

      const message = err instanceof Error ? err.message : "Could not create PNG.";
      setShareMessage(message);
    } finally {
      setSharing(false);
    }
  }

  return (
    <div className="relative">
    <article
      ref={cardRef}
      className="relative isolate overflow-visible shadow-2xl"
      style={{
        height: "min(calc(100vh - 4.8rem), 790px)",
        width: "min(92vw, 520px, calc((100vh - 4.8rem) * 0.66))",
        filter: `drop-shadow(0 26px 42px rgba(0,0,0,0.65)) drop-shadow(0 0 24px ${accent}22)`,
      }}
    >
      <CardFrameSvg accent={accent} deepBlue={deepBlue} />
      <div className="pointer-events-none absolute bottom-8 left-1/2 z-10 -translate-x-1/2 text-[#ffe77a]/85">
        <Crown className="h-5 w-5" aria-hidden="true" />
      </div>

      <div className="relative z-10 grid h-full min-h-0 grid-rows-[minmax(0,1fr)_auto_auto] px-10 pb-12 pt-12">
      <section className="relative min-h-0 overflow-hidden">
        <div className="absolute left-0 top-8 z-10 w-24 text-center text-[#ffe77a]">
          <p className="mb-1 font-mono text-[12px] font-black uppercase tracking-[0.2em] text-[#ffe77a]">
            ovr
          </p>
          <p className="text-[clamp(2.7rem,7.2vh,4.4rem)] font-black leading-none">
            {safeCard.overallScore}
          </p>
          <div className="mx-auto my-1.5 h-px w-14 bg-[#ffe77a]/90" />
          <p className="text-[clamp(1.3rem,3.6vh,2rem)] font-black leading-none">
            {compactStat(rating)}
          </p>
          <p className="mt-1 font-mono text-[8px] uppercase tracking-[0.12em] text-[#ffe77a]/75">
            rating
          </p>
          <p className="mt-1.5 line-clamp-2 text-xs font-black uppercase leading-tight text-[#ffe77a]/90">
            {safeCard.rankLabel}
          </p>
        </div>

        <div className="absolute right-8 top-40 z-20 flex items-center gap-2 rounded-full border border-[#ffe77a]/50 bg-black/30 px-3 py-1 font-mono text-[9px] uppercase tracking-[0.14em] text-[#ffe77a]">
          <Crown className="h-3.5 w-3.5" aria-hidden="true" />
          form {formScore}
        </div>

        <div className="absolute bottom-0 right-3 top-[9%] w-[61%] overflow-hidden rounded-t-[34px]">
          <div className="absolute inset-x-0 bottom-0 h-1/3 bg-gradient-to-t from-[#071150] via-[#071150]/70 to-transparent" />
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img
            alt={canShowSyncedPhoto ? safeCard.photoAlt || displayTitle : "Fallback profile image"}
            className="h-full w-full object-cover object-center drop-shadow-[0_20px_24px_rgba(0,0,0,0.55)]"
            crossOrigin="anonymous"
            onError={() => {
              if (canShowSyncedPhoto) {
                setPhotoFailed(true);
              }
            }}
            src={profilePhotoUrl}
          />
        </div>
      </section>

      <section className="relative z-30 mx-2 border-y-2 border-[#ffe77a]/90 py-3 text-[#ffe77a]">
        <div className="flex items-center gap-2">
          <span
            className="rounded bg-red-700 px-2 py-1 text-sm font-black uppercase text-white"
            title={badge.title}
          >
            {badge.label}
          </span>
          <h2 className="min-w-0 flex-1 truncate text-[clamp(1.45rem,4.3vh,2.45rem)] font-black uppercase leading-none tracking-tight">
            {displayName}
          </h2>
          <span className="shrink-0 font-mono text-[10px] uppercase text-[#ffe77a]/80">
            {platformCode(safeCard.primaryPlatform)}
          </span>
        </div>
        <p className="mt-2 line-clamp-1 bg-black/22 px-3 py-1 text-center text-xs font-bold text-[#fff7bd]">
          {cardSubtitle(displayTitle, displayTrait)}
        </p>
      </section>

      <section className="relative z-20 px-4 pb-7 pt-3 text-[#ffe77a]">
        <div className="mb-3 grid grid-cols-3 gap-2 text-center">
          <CardMiniStat label="solved" value={solved} />
          <CardMiniStat label="arena" value={mainArena} />
          <CardMiniStat label="form" value={`${formScore}`} />
        </div>

        <div className="grid grid-cols-[minmax(0,0.93fr)_auto_minmax(0,1.07fr)] gap-4">
          <div className="grid grid-cols-2 gap-x-7 gap-y-2">
            {metrics.slice(0, 6).map((metric) => (
              <div
                className="grid grid-cols-[1.0rem_2.15rem] items-baseline gap-1"
                key={metric.name}
                title={metric.name}
              >
                <span className="text-[15px] font-black leading-none">{metric.score}</span>
                <span className="font-mono text-[12px] font-semibold uppercase text-[#ffe77a]/80">
                  {metricAbbreviation(metric.name)}
                </span>
              </div>
            ))}
          </div>

          <div className="h-full w-px self-stretch bg-[#ffe77a]/80" />

          <div className="grid gap-1.5">
            {metrics.slice(0, 6).map((metric) => (
              <div
                className="grid grid-cols-[2.1rem_minmax(3.5rem,1fr)_2.65rem] items-center gap-1"
                key={metric.name}
                title={metric.name}
              >
                <span className="font-mono text-[10px] uppercase text-[#ffe77a]/90">
                  {metricAbbreviation(metric.name)}
                </span>
                <div className="h-2.5 overflow-hidden bg-[#fff4bd]">
                  <div
                    className="h-full"
                    style={{
                      backgroundColor: "#ffd400",
                      width: `${Math.max(7, metric.score)}%`,
                    }}
                  />
                </div>
                <span
                  className="text-left font-mono text-[7px] uppercase text-[#ffe77a]/70"
                  title={metric.label}
                >
                  {metric.label}
                </span>
              </div>
            ))}
          </div>
        </div>
      </section>
      </div>
    </article>
    <button
      aria-label="Share flex card as PNG"
      className="absolute -right-12 bottom-20 z-20 rounded-full border border-[#ffe77a]/45 bg-black/70 p-2 text-[#ffe77a] shadow-lg transition hover:bg-[#ffe77a] hover:text-black disabled:cursor-wait disabled:opacity-60"
      data-export-ignore="true"
      disabled={sharing}
      onClick={() => {
        void handleShareCard();
      }}
      title="Share PNG"
      type="button"
    >
      {sharing ? (
        <span className="block h-4 w-4 animate-spin rounded-full border border-current border-t-transparent" />
      ) : (
        <Share2 className="h-4 w-4" aria-hidden="true" />
      )}
    </button>
    {shareMessage ? (
      <p
        className="absolute -bottom-6 left-1/2 w-max -translate-x-1/2 text-center font-mono text-[8px] uppercase tracking-[0.14em] text-[#ffe77a]/70"
        data-export-ignore="true"
      >
        {shareMessage}
      </p>
    ) : null}
    </div>
  );
}

function CardMiniStat({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-w-0 border-y border-[#ffe77a]/45 py-1">
      <p className="truncate text-sm font-black leading-none text-[#fff7bd]">{value}</p>
      <p className="mt-1 font-mono text-[8px] uppercase tracking-[0.14em] text-[#ffe77a]/65">
        {label}
      </p>
    </div>
  );
}

function CardFrameSvg({
  accent,
  deepBlue,
}: {
  accent: string;
  deepBlue: string;
}) {
  const framePath =
    "M260 10 L279 46 C296 73 333 70 351 35 C416 37 455 72 506 137 L512 145 L512 594 C512 665 488 707 437 724 L331 760 L260 793 L189 760 L83 724 C32 707 8 665 8 594 L8 145 L14 137 C65 72 104 37 169 35 C187 70 224 73 241 46 Z";

  return (
    <svg
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 -z-10 h-full w-full"
      preserveAspectRatio="none"
      viewBox="0 0 520 800"
    >
      <defs>
        <linearGradient id="flex-card-fill" x1="0" x2="1" y1="0" y2="1">
          <stop offset="0%" stopColor="#071a6f" />
          <stop offset="45%" stopColor={deepBlue} />
          <stop offset="100%" stopColor="#02072c" />
        </linearGradient>
        <linearGradient id="flex-card-gold" x1="0" x2="1" y1="0" y2="1">
          <stop offset="0%" stopColor="#fff2a8" />
          <stop offset="48%" stopColor="#d8a93f" />
          <stop offset="100%" stopColor="#8f651c" />
        </linearGradient>
        <radialGradient id="flex-card-glow" cx="52%" cy="30%" r="62%">
          <stop offset="0%" stopColor={accent} stopOpacity="0.34" />
          <stop offset="46%" stopColor="#0d2b82" stopOpacity="0.28" />
          <stop offset="100%" stopColor="#02072c" stopOpacity="0" />
        </radialGradient>
        <pattern id="flex-card-stars" height="130" patternUnits="userSpaceOnUse" width="130">
          <circle cx="18" cy="24" fill="#ffe77a" opacity="0.75" r="1.2" />
          <circle cx="74" cy="18" fill="#fff4b8" opacity="0.52" r="0.9" />
          <circle cx="112" cy="58" fill="#ffe77a" opacity="0.65" r="1.4" />
          <circle cx="42" cy="96" fill="#fff4b8" opacity="0.45" r="0.8" />
          <path d="M86 80 l8 -2 l-5 7 l2 8 l-7 -5 l-8 4 l4 -8 l-5 -7 Z" fill="#ffe77a" opacity="0.58" />
          <path d="M20 114 L54 92 L92 108" fill="none" opacity="0.16" stroke="#f8dc75" strokeWidth="1" />
        </pattern>
        <filter id="flex-card-shadow" x="-20%" y="-20%" width="140%" height="140%">
          <feDropShadow dx="0" dy="20" floodColor="#000000" floodOpacity="0.55" stdDeviation="18" />
        </filter>
      </defs>

      <path d={framePath} fill="url(#flex-card-gold)" filter="url(#flex-card-shadow)" />
      <path d={framePath} fill="url(#flex-card-fill)" stroke="#f8dc75" strokeWidth="8" />
      <path d={framePath} fill="url(#flex-card-glow)" />
      <path d={framePath} fill="url(#flex-card-stars)" opacity="0.82" />
      <path
        d="M38 148 C90 90 122 62 170 58 C188 91 226 94 250 56 L260 35 L270 56 C294 94 332 91 350 58 C398 62 430 90 482 148"
        fill="none"
        stroke="#fff4b8"
        strokeLinecap="round"
        strokeWidth="3"
      />
      <path
        d="M34 155 L34 590 C34 650 55 681 104 697 L202 730 L260 762 L318 730 L416 697 C465 681 486 650 486 590 L486 155"
        fill="none"
        stroke="#f8dc75"
        strokeOpacity="0.82"
        strokeWidth="3"
      />
    </svg>
  );
}

async function renderCardPng(node: HTMLElement, imagePlaceholder: string) {
  await document.fonts?.ready;

  const dataUrl = await toPng(node, {
    backgroundColor: "#000000",
    cacheBust: true,
    filter: (currentNode) => {
      if (
        currentNode instanceof HTMLElement &&
        currentNode.dataset.exportIgnore === "true"
      ) {
        return false;
      }

      return true;
    },
    imagePlaceholder,
    pixelRatio: 2,
  });
  const response = await fetch(dataUrl);
  const blob = await response.blob();

  if (!blob.size) {
    throw new Error("Could not create PNG.");
  }

  return blob;
}

function downloadBlob(blob: Blob, fileName: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = fileName;
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function normalizedMetrics(metrics: FlexCard["metrics"]) {
  return metrics.map((metric) => ({
    ...metric,
    score: Math.max(0, Math.min(99, Math.round(metric.score))),
  }));
}

function displayFlexCardTitle(
  card: FlexCard,
  topSkill: string | undefined,
  metrics: FlexCard["metrics"],
) {
  const title = card.title.trim();
  if (title && !isGenericFlexCardText(title)) {
    return title;
  }

  const skill = topSkill?.trim();
  if (skill && !isGenericFlexCardText(skill)) {
    return `${skill} Specialist`;
  }

  const bestMetric = metrics.reduce<FlexCard["metrics"][number] | null>(
    (best, metric) => (!best || metric.score > best.score ? metric : best),
    null,
  );
  if (bestMetric) {
    return `${bestMetric.name} Profile`;
  }

  return fallbackFlexCard.title;
}

function displayFlexCardName(card: FlexCard, fallbackTitle: string) {
  const handle = card.handle.trim().split("@")[0];
  if (handle && !isGenericFlexCardText(handle) && handle.toLowerCase() !== "unsynced profile") {
    return handle;
  }

  return fallbackTitle;
}

function displayFlexCardTrait(card: FlexCard) {
  const trait = card.trait.trim();
  if (trait && !isGenericFlexCardText(trait)) {
    return trait;
  }

  const bestMetric = card.metrics.reduce<FlexCard["metrics"][number] | null>(
    (best, metric) => (!best || metric.score > best.score ? metric : best),
    null,
  );

  return bestMetric ? `${bestMetric.name} first profile` : fallbackFlexCard.trait;
}

function cardSubtitle(title: string, trait: string) {
  const source = trait && !isGenericFlexCardText(trait) ? trait : title;
  return shortTitle(source, 2);
}

function statValue(stats: FlexCard["signatureStats"], label: string, fallback: string) {
  return (
    stats.find((stat) => stat.label.trim().toLowerCase() === label)?.value.trim() ||
    fallback
  );
}

function compactStat(value: string) {
  const numeric = value.match(/\d+/)?.[0];
  return numeric ?? value;
}

function fallbackProfilePhoto(seed: string) {
  return fallbackProfilePhotos[Math.abs(hashString(seed)) % fallbackProfilePhotos.length];
}

function isGeneratedFlexPhoto(card: FlexCard) {
  const source = card.photoSource.toLowerCase();
  const url = card.photoUrl.toLowerCase();
  return source.includes("generated") || url.includes("api.dicebear.com");
}

function hashString(value: string) {
  let hash = 0;
  for (let index = 0; index < value.length; index += 1) {
    hash = (hash << 5) - hash + value.charCodeAt(index);
    hash |= 0;
  }
  return hash;
}

function slugify(value: string) {
  const slug = value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/(^-|-$)/g, "");

  return slug || "profile";
}

function flexCardBadge(card: FlexCard, badges: string[], rating: string) {
  const platform = platformCode(card.primaryPlatform);
  const platformName = platformDisplayName(card.primaryPlatform);
  const badgeEvidence = badges.find((badge) => badge.trim()) ?? "";
  const titleParts = [
    platform === "ALL" ? "Aggregate profile badge" : `${platformName} profile badge`,
    rating && rating !== "Unrated" ? `rating ${rating}` : "",
    badgeEvidence && badgeEvidence.toLowerCase() !== "sync data needed" ? badgeEvidence : "",
  ].filter(Boolean);

  return {
    label: platform === "ALL" ? "CP" : platform,
    title: titleParts.join(" | "),
  };
}

function platformCode(platform: string) {
  const normalized = platform.toLowerCase();
  if (normalized === "codeforces") return "CF";
  if (normalized === "leetcode") return "LC";
  if (normalized === "codechef") return "CC";
  return "ALL";
}

function platformDisplayName(platform: string) {
  const normalized = platform.toLowerCase();
  if (normalized === "codeforces") return "Codeforces";
  if (normalized === "leetcode") return "LeetCode";
  if (normalized === "codechef") return "CodeChef";
  return "CodePulse";
}

function metricAbbreviation(name: string) {
  const normalized = name.toLowerCase();
  if (normalized.includes("accuracy")) return "ACC";
  if (normalized.includes("consistency")) return "CON";
  if (normalized.includes("growth")) return "GRW";
  if (normalized.includes("versatility")) return "VRS";
  if (normalized.includes("brains")) return "IQ";
  if (normalized.includes("power")) return "PWR";
  if (normalized.includes("speed")) return "SPD";
  return name.slice(0, 3).toUpperCase();
}

function shortTitle(value: string, maxWords: number) {
  const words = value
    .replace(/[^a-zA-Z0-9]+/g, " ")
    .trim()
    .split(/\s+/)
    .filter(Boolean);

  if (words.length === 0) {
    return "Profile Card";
  }

  return words.slice(0, maxWords).join(" ");
}

function isGenericFlexCardText(value: string) {
  const normalized = value.trim().toLowerCase().replace(/[_-]+/g, " ");
  return ["metric based", "pending", "profile card"].includes(normalized);
}

function animalPortrait(label: string, fur: string, accent: string, bg: string) {
  const svg = `
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 720 900">
      <defs>
        <radialGradient id="bg" cx="50%" cy="34%" r="70%">
          <stop offset="0%" stop-color="${accent}"/>
          <stop offset="48%" stop-color="${bg}"/>
          <stop offset="100%" stop-color="#06125e"/>
        </radialGradient>
        <filter id="soft" x="-20%" y="-20%" width="140%" height="140%">
          <feDropShadow dx="0" dy="24" stdDeviation="22" flood-color="#000" flood-opacity="0.45"/>
        </filter>
      </defs>
      <rect width="720" height="900" fill="url(#bg)"/>
      <circle cx="180" cy="160" r="120" fill="#ffffff" opacity="0.07"/>
      <circle cx="540" cy="170" r="150" fill="#ffffff" opacity="0.06"/>
      <g filter="url(#soft)">
        <path d="M165 292 L260 136 L320 320 Z" fill="${fur}"/>
        <path d="M555 292 L460 136 L400 320 Z" fill="${fur}"/>
        <ellipse cx="360" cy="430" rx="230" ry="260" fill="${fur}"/>
        <ellipse cx="360" cy="500" rx="154" ry="120" fill="#fff1c4" opacity="0.92"/>
        <circle cx="286" cy="392" r="28" fill="#071150"/>
        <circle cx="434" cy="392" r="28" fill="#071150"/>
        <circle cx="296" cy="382" r="8" fill="#fff"/>
        <circle cx="444" cy="382" r="8" fill="#fff"/>
        <path d="M330 464 Q360 488 390 464 Q360 445 330 464 Z" fill="#071150"/>
        <path d="M360 484 Q337 522 304 514" fill="none" stroke="#071150" stroke-width="12" stroke-linecap="round"/>
        <path d="M360 484 Q383 522 416 514" fill="none" stroke="#071150" stroke-width="12" stroke-linecap="round"/>
      </g>
      <text x="360" y="760" text-anchor="middle" fill="#ffe77a" font-family="Arial, sans-serif" font-size="82" font-weight="900">${label}</text>
    </svg>
  `;

  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
}

const fallbackProfilePhotos = [
  animalPortrait("CAT", "#d88d4d", "#7dd3fc", "#0f2b76"),
  animalPortrait("FOX", "#d86b35", "#ffcf5a", "#111827"),
  animalPortrait("DOG", "#b8794f", "#adc6ff", "#10205f"),
  animalPortrait("PANDA", "#f3f4f6", "#64f4ac", "#13215f"),
  animalPortrait("TIGER", "#df8a2f", "#ddb7ff", "#17104f"),
];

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
  formScore: 0,
  formLabel: "raw",
  rankLabel: "Rookie card",
  metrics: [
    { name: "Speed", score: 0, label: "raw", detail: "No synced submissions yet" },
    { name: "Accuracy", score: 0, label: "raw", detail: "No synced submissions yet" },
    { name: "Consistency", score: 0, label: "raw", detail: "No active days yet" },
    { name: "Power", score: 0, label: "raw", detail: "No difficulty evidence yet" },
    { name: "Brains", score: 0, label: "raw", detail: "No topic evidence yet" },
    { name: "Versatility", score: 0, label: "raw", detail: "No cross-topic evidence yet" },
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
