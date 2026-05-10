import { useCallback, useEffect, useState } from "react";

import { emptyDashboard, platformLabels } from "@/features/dashboard/constants";
import { apiDelete, apiGet, apiPatch, apiPost } from "@/lib/api";
import type { ConnectedProfile, DashboardResponse, Platform } from "@/types/api";

export function useDashboardData() {
  const [dashboard, setDashboard] = useState<DashboardResponse>(emptyDashboard);
  const [profiles, setProfiles] = useState<ConnectedProfile[]>([]);
  const [loading, setLoading] = useState(true);
  const [syncMessage, setSyncMessage] = useState<string | null>(null);
  const [submittingProfile, setSubmittingProfile] = useState(false);
  const [syncingLeetCode, setSyncingLeetCode] = useState(false);

  const loadDashboard = useCallback(async () => {
    const response = await apiGet<DashboardResponse>("/dashboard");
    setDashboard(response);
    setProfiles(response.profiles || []);
  }, []);

  useEffect(() => {
    async function loadData() {
      const searchParams = new URLSearchParams(window.location.search);
      const urlToken = searchParams.get("token");
      if (urlToken) {
        localStorage.setItem("auth_token", urlToken);
        window.history.replaceState({}, document.title, "/dashboard");
      }

      try {
        await loadDashboard();
      } catch (err) {
        console.error("Failed to fetch dashboard data:", err);
      } finally {
        setLoading(false);
      }
    }

    loadData();
  }, [loadDashboard]);

  async function saveProfile(platform: Platform, handle: string) {
    const trimmedHandle = handle.trim();
    if (!trimmedHandle) return false;

    if (platform !== "leetcode") {
      setSyncMessage(`${platformLabels[platform]} integration is not wired yet. Use LeetCode for this flow.`);
      return false;
    }

    try {
      setSubmittingProfile(true);
      const hasLeetCodeProfile = profiles.some((profile) => profile.platform === "leetcode");
      const saved = hasLeetCodeProfile
        ? await apiPatch<ConnectedProfile, { handle: string }>("/profiles/leetcode", {
            handle: trimmedHandle,
          })
        : await apiPost<ConnectedProfile, { handle: string }>("/profiles/leetcode", {
            handle: trimmedHandle,
          });
      setProfiles((prev) => [saved, ...prev.filter((profile) => profile.platform !== "leetcode")]);
      setSyncMessage(
        `LeetCode handle ${trimmedHandle} ${hasLeetCodeProfile ? "updated" : "connected"}. Run sync to fetch profile data.`,
      );
      await loadDashboard();
      return true;
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Error: ${error.message}`);
      return false;
    } finally {
      setSubmittingProfile(false);
    }
  }

  async function syncLeetCode() {
    const leetcodeProfile = profiles.find((profile) => profile.platform === "leetcode");
    if (!leetcodeProfile) {
      setSyncMessage("Connect a LeetCode handle before running sync.");
      return;
    }

    try {
      setSyncingLeetCode(true);
      setSyncMessage("Syncing LeetCode profile...");
      await apiPost("/profiles/leetcode/sync", {});
      setSyncMessage("LeetCode sync completed. Profile data has been stored.");
      await loadDashboard();
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Sync failed: ${error.message}`);
    } finally {
      setSyncingLeetCode(false);
    }
  }

  async function removeProfile(profile: ConnectedProfile) {
    if (profile.platform !== "leetcode") {
      setProfiles((prev) => prev.filter((item) => item.id !== profile.id));
      return;
    }

    try {
      await apiDelete<void>("/profiles/leetcode");
      setProfiles((prev) => prev.filter((item) => item.id !== profile.id));
      setSyncMessage("LeetCode profile removed.");
      await loadDashboard();
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Remove failed: ${error.message}`);
    }
  }

  return {
    dashboard,
    loading,
    profiles,
    removeProfile,
    saveProfile,
    setSyncMessage,
    submittingProfile,
    syncLeetCode,
    syncingLeetCode,
    syncMessage,
  };
}
