import { useCallback, useEffect, useState } from "react";

import { emptyDashboard, platformLabels } from "@/features/dashboard/constants";
import { apiDelete, apiGet, apiPatch, apiPost } from "@/lib/api";
import type { ConnectedProfile, DashboardResponse, Platform } from "@/types/api";

const syncEnabledPlatforms: Platform[] = ["leetcode", "codeforces", "codechef"];
type SyncTarget = Platform | "all";

export function useDashboardData() {
  const [dashboard, setDashboard] = useState<DashboardResponse>(emptyDashboard);
  const [profiles, setProfiles] = useState<ConnectedProfile[]>([]);
  const [loading, setLoading] = useState(true);
  const [syncMessage, setSyncMessage] = useState<string | null>(null);
  const [submittingProfile, setSubmittingProfile] = useState(false);
  const [syncingProfile, setSyncingProfile] = useState<SyncTarget | null>(null);

  const loadDashboard = useCallback(async () => {
    const response = await apiGet<DashboardResponse>("/dashboard");
    setDashboard(response);
    setProfiles(response.profiles || []);
  }, []);

  useEffect(() => {
    async function loadData() {
      const searchParams = new URLSearchParams(window.location.search);
      const hashParams = new URLSearchParams(window.location.hash.replace(/^#/, ""));
      const urlToken = searchParams.get("token") || hashParams.get("token");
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

  function isSyncEnabledPlatform(platform: Platform): boolean {
    return syncEnabledPlatforms.includes(platform);
  }

  function profilePath(platform: Platform): string {
    return `/profiles/${platform}`;
  }

  async function saveProfile(platform: Platform, handle: string) {
    const trimmedHandle = handle.trim();
    if (!trimmedHandle) return false;

    if (!isSyncEnabledPlatform(platform)) {
      setSyncMessage(`${platformLabels[platform]} integration is not wired yet.`);
      return false;
    }

    try {
      setSubmittingProfile(true);
      const hasProfile = profiles.some((profile) => profile.platform === platform);
      const path = profilePath(platform);
      const saved = hasProfile
        ? await apiPatch<ConnectedProfile, { handle: string }>(path, {
            handle: trimmedHandle,
          })
        : await apiPost<ConnectedProfile, { handle: string }>(path, {
            handle: trimmedHandle,
          });
      setProfiles((prev) => [saved, ...prev.filter((profile) => profile.platform !== platform)]);
      setSyncMessage(
        `${platformLabels[platform]} handle ${trimmedHandle} ${hasProfile ? "updated" : "connected"}. Run sync to fetch profile data.`,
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

  async function saveProfiles(handles: Partial<Record<Platform, string>>) {
    const entries = syncEnabledPlatforms
      .map((platform) => ({
        platform,
        handle: handles[platform]?.trim() ?? "",
      }))
      .filter((entry) => entry.handle.length > 0);

    if (entries.length === 0) {
      setSyncMessage("Add at least one handle to continue.");
      return false;
    }

    try {
      setSubmittingProfile(true);
      const savedProfiles = await Promise.all(
        entries.map((entry) => {
          const hasProfile = profiles.some((profile) => profile.platform === entry.platform);
          const path = profilePath(entry.platform);

          return hasProfile
            ? apiPatch<ConnectedProfile, { handle: string }>(path, {
                handle: entry.handle,
              })
            : apiPost<ConnectedProfile, { handle: string }>(path, {
                handle: entry.handle,
              });
        }),
      );

      setProfiles((prev) => [
        ...savedProfiles,
        ...prev.filter(
          (profile) => !savedProfiles.some((saved) => saved.platform === profile.platform),
        ),
      ]);
      setSyncMessage(
        `Connected ${savedProfiles.length} profile${savedProfiles.length === 1 ? "" : "s"}. Run sync to fetch dashboard data.`,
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

  async function syncProfile(platform: Platform) {
    if (!isSyncEnabledPlatform(platform)) {
      setSyncMessage(`${platformLabels[platform]} integration is not wired yet.`);
      return;
    }

    const connectedProfile = profiles.find((profile) => profile.platform === platform);
    if (!connectedProfile) {
      setSyncMessage(`Connect a ${platformLabels[platform]} handle before running sync.`);
      return;
    }

    try {
      setSyncingProfile(platform);
      setSyncMessage(`Syncing ${platformLabels[platform]} profile...`);
      await apiPost(`${profilePath(platform)}/sync`, {});
      setSyncMessage(`${platformLabels[platform]} sync completed. Profile data has been stored.`);
      await loadDashboard();
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Sync failed: ${error.message}`);
    } finally {
      setSyncingProfile(null);
    }
  }

  async function syncAllProfiles() {
    const connectedProfiles = profiles.filter((profile) =>
      isSyncEnabledPlatform(profile.platform),
    );
    if (connectedProfiles.length === 0) {
      setSyncMessage("Connect at least one platform handle before running sync.");
      return;
    }

    try {
      setSyncingProfile("all");
      setSyncMessage(`Syncing ${connectedProfiles.length} connected profile${connectedProfiles.length === 1 ? "" : "s"}...`);

      const results = await Promise.allSettled(
        connectedProfiles.map((profile) =>
          apiPost(`${profilePath(profile.platform)}/sync`, {}),
        ),
      );

      const failed = results
        .map((result, index) => ({ result, profile: connectedProfiles[index] }))
        .filter((item) => item.result.status === "rejected");
      const synced = results.length - failed.length;

      if (failed.length > 0) {
        const failedLabels = failed
          .map((item) => platformLabels[item.profile.platform])
          .join(", ");
        setSyncMessage(`Synced ${synced}/${results.length}. Failed: ${failedLabels}.`);
      } else {
        setSyncMessage(`Synced all ${results.length} connected profile${results.length === 1 ? "" : "s"}.`);
      }

      await loadDashboard();
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Sync failed: ${error.message}`);
    } finally {
      setSyncingProfile(null);
    }
  }

  async function removeProfile(profile: ConnectedProfile) {
    if (!isSyncEnabledPlatform(profile.platform)) {
      setSyncMessage(`${platformLabels[profile.platform]} integration is not wired yet.`);
      return;
    }

    try {
      await apiDelete<void>(profilePath(profile.platform));
      setProfiles((prev) => prev.filter((item) => item.id !== profile.id));
      setSyncMessage(`${platformLabels[profile.platform]} profile removed.`);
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
    saveProfiles,
    setSyncMessage,
    submittingProfile,
    syncAllProfiles,
    syncProfile,
    syncingProfile,
    syncMessage,
  };
}
