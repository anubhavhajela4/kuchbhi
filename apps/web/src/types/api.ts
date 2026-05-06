export type Platform = "codeforces" | "leetcode" | "codechef";

export type ConnectedProfile = {
  id: string;
  platform: Platform;
  handle: string;
  status: "pending" | "syncing" | "active" | "failed";
  dataConfidence: "high" | "medium" | "low";
  lastSyncedAt: string | null;
};
