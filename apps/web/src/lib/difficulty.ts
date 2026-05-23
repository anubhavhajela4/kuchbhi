export type DifficultyLevel = "easy" | "medium" | "hard" | "unknown";

export const difficultyColors: Record<DifficultyLevel, string> = {
  easy: "#64f4ac",
  medium: "#ffb454",
  hard: "#ff6b6b",
  unknown: "#6b7280",
};

export function normalizeDifficultyLevel(value: string | null | undefined): DifficultyLevel | null {
  const normalized = value?.trim().toLowerCase() ?? "";
  if (!normalized) {
    return null;
  }

  if (/\beasy\b/.test(normalized)) {
    return "easy";
  }
  if (/\bmedium\b/.test(normalized) || /\bmed\b/.test(normalized)) {
    return "medium";
  }
  if (/\bhard\b/.test(normalized)) {
    return "hard";
  }
  if (/\bunknown\b/.test(normalized) || /\bunrated\b/.test(normalized)) {
    return "unknown";
  }

  return null;
}

export function difficultyColor(value: string | null | undefined, fallback = "#c8d3ff") {
  const level = normalizeDifficultyLevel(value);
  return level ? difficultyColors[level] : fallback;
}

export function difficultyBackgroundColor(value: string | null | undefined, fallback = "rgba(255,255,255,0.04)") {
  const level = normalizeDifficultyLevel(value);
  return level ? `${difficultyColors[level]}1f` : fallback;
}

