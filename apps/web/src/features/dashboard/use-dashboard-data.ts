import { useCallback, useEffect, useState } from "react";

import { emptyDashboard, platformLabels } from "@/features/dashboard/constants";
import { apiDelete, apiGet, apiPatch, apiPost } from "@/lib/api";
import { consumePendingRememberMe, storeAuthToken } from "@/lib/auth-session";
import type {
  ConnectedProfile,
  DashboardResponse,
  Platform,
  ProfileAnalysisResponse,
  StudyPlanItem,
  StudyPlanQuestionsResponse,
  SyncJob,
  SyncQueueResponse,
} from "@/types/api";

const syncEnabledPlatforms: Platform[] = ["leetcode", "codeforces", "codechef"];
type SyncTarget = Platform | "all";
const syncPollIntervalMs = 2000;
const syncPollTimeoutMs = 90000;

export function useDashboardData() {
  const [dashboard, setDashboard] = useState<DashboardResponse>(emptyDashboard);
  const [profiles, setProfiles] = useState<ConnectedProfile[]>([]);
  const [loading, setLoading] = useState(true);
  const [syncMessage, setSyncMessage] = useState<string | null>(null);
  const [submittingProfile, setSubmittingProfile] = useState(false);
  const [syncingProfile, setSyncingProfile] = useState<SyncTarget | null>(null);
  const [analysis, setAnalysis] = useState<ProfileAnalysisResponse | null>(null);
  const [featuredQuestion, setFeaturedQuestion] = useState<StudyPlanItem | null>(null);
  const [enhancementLoading, setEnhancementLoading] = useState(false);

  const loadDashboard = useCallback(async () => {
    const response = await apiGet<DashboardResponse>("/dashboard");
    setDashboard(response);
    setProfiles(response.profiles || []);
  }, []);

  const loadDashboardEnhancements = useCallback(async () => {
    try {
      setEnhancementLoading(true);
      const [analysisResult, questionsResult] = await Promise.allSettled([
        apiGet<ProfileAnalysisResponse>("/analysis/profile"),
        apiGet<StudyPlanQuestionsResponse>("/study-plan/questions"),
      ]);

      if (analysisResult.status === "fulfilled") {
        setAnalysis(analysisResult.value);
      }

      if (questionsResult.status === "fulfilled") {
        setFeaturedQuestion(selectMediumStudyQuestion(questionsResult.value.items));
      }
    } finally {
      setEnhancementLoading(false);
    }
  }, []);

  useEffect(() => {
    async function loadData() {
      const searchParams = new URLSearchParams(window.location.search);
      const hashParams = new URLSearchParams(
        window.location.hash.replace(/^#/, ""),
      );
      const urlToken = searchParams.get("token") || hashParams.get("token");
      if (urlToken) {
        storeAuthToken(urlToken, { remember: consumePendingRememberMe(false) });
        window.history.replaceState({}, document.title, "/dashboard");
      }

      try {
        await loadDashboard();
        void loadDashboardEnhancements();
      } catch (err) {
        console.error("Failed to fetch dashboard data:", err);
      } finally {
        setLoading(false);
      }
    }

    loadData();
  }, [loadDashboard, loadDashboardEnhancements]);

  function isSyncEnabledPlatform(platform: Platform): boolean {
    return syncEnabledPlatforms.includes(platform);
  }

  function profilePath(platform: Platform): string {
    return `/profiles/${platform}`;
  }

  async function enqueueProfileSync(platform: Platform) {
    return apiPost<SyncQueueResponse, Record<string, never>>(
      `${profilePath(platform)}/sync`,
      {},
    );
  }

  async function getSyncJob(jobId: string) {
    return apiGet<SyncJob>(`/sync-jobs/${jobId}`);
  }

  function startSyncPolling(jobs: SyncQueueResponse[], label: string) {
    void waitForSyncJobs(jobs, label).catch((err) => {
      const error = err as Error;
      setSyncMessage(`Sync status check failed: ${error.message}`);
    });
  }

  async function waitForSyncJobs(jobs: SyncQueueResponse[], label: string) {
    const jobIds = [...new Set(jobs.map((job) => job.jobId).filter(Boolean))];
    if (jobIds.length === 0) {
      return;
    }

    const deadline = Date.now() + syncPollTimeoutMs;

    while (Date.now() < deadline) {
      const jobResults = await Promise.all(jobIds.map((jobId) => getSyncJob(jobId)));
      const finishedJobs = jobResults.filter(isTerminalSyncJob);

      if (finishedJobs.length === jobResults.length) {
        const failedJobs = finishedJobs.filter((job) => job.status === "failed");
        setSyncMessage(
          failedJobs.length > 0
            ? `${label} sync finished with ${failedJobs.length} failure${
                failedJobs.length === 1 ? "" : "s"
              }. Dashboard refreshed with available data.`
            : `${label} sync complete. Dashboard refreshed with latest data.`,
        );
        await loadDashboard();
        void loadDashboardEnhancements();
        return;
      }

      const runningCount = jobResults.filter((job) => job.status === "syncing").length;
      setSyncMessage(
        `${label} sync running: ${finishedJobs.length}/${jobResults.length} complete${
          runningCount > 0 ? `, ${runningCount} processing` : ""
        }.`,
      );
      await sleep(syncPollIntervalMs);
    }

    setSyncMessage(`${label} sync is still running. Refresh later for the latest data.`);
    await loadDashboard();
    void loadDashboardEnhancements();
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
      const hasProfile = profiles.some(
        (profile) => profile.platform === platform,
      );
      const path = profilePath(platform);
      const saved = hasProfile
        ? await apiPatch<ConnectedProfile, { handle: string }>(path, {
            handle: trimmedHandle,
          })
        : await apiPost<ConnectedProfile, { handle: string }>(path, {
            handle: trimmedHandle,
          });
      setProfiles((prev) => [
        saved,
        ...prev.filter((profile) => profile.platform !== platform),
      ]);

      try {
        const queuedJob = await enqueueProfileSync(platform);
        setSyncMessage(
          `${platformLabels[platform]} handle ${trimmedHandle} ${
            hasProfile ? "updated" : "connected"
          }. Sync queued; dashboard data will refresh shortly.`,
        );
        startSyncPolling([queuedJob], platformLabels[platform]);
      } catch (syncErr) {
        const error = syncErr as Error;
        setSyncMessage(
          `${platformLabels[platform]} handle ${trimmedHandle} ${
            hasProfile ? "updated" : "connected"
          }, but sync could not be queued: ${error.message}`,
        );
      }

      await loadDashboard();
      void loadDashboardEnhancements();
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
          const hasProfile = profiles.some(
            (profile) => profile.platform === entry.platform,
          );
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
          (profile) =>
            !savedProfiles.some((saved) => saved.platform === profile.platform),
        ),
      ]);

      const syncResults = await Promise.allSettled(
        savedProfiles.map((profile) => enqueueProfileSync(profile.platform)),
      );
      const queuedJobs = syncResults
        .filter((result): result is PromiseFulfilledResult<SyncQueueResponse> =>
          result.status === "fulfilled",
        )
        .map((result) => result.value);
      const queued = queuedJobs.length;
      const failed = syncResults.length - queued;

      setSyncMessage(
        failed > 0
          ? `Connected ${savedProfiles.length} profile${
              savedProfiles.length === 1 ? "" : "s"
            }. Queued sync for ${queued}/${syncResults.length}; ${failed} need manual retry.`
          : `Connected ${savedProfiles.length} profile${
              savedProfiles.length === 1 ? "" : "s"
            }. Sync queued; dashboard data will refresh shortly.`,
      );
      if (queuedJobs.length > 0) {
        startSyncPolling(queuedJobs, "Initial profile");
      }
      await loadDashboard();
      void loadDashboardEnhancements();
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

    const connectedProfile = profiles.find(
      (profile) => profile.platform === platform,
    );
    if (!connectedProfile) {
      setSyncMessage(`Connect a ${platformLabels[platform]} handle before running sync.`);
      return;
    }

    try {
      setSyncingProfile(platform);
      setSyncMessage(`Queueing ${platformLabels[platform]} sync...`);
      const queuedJob = await enqueueProfileSync(platform);
      setSyncMessage(
        `${platformLabels[platform]} sync queued. Waiting for the worker to finish...`,
      );
      await waitForSyncJobs([queuedJob], platformLabels[platform]);
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Sync queue failed: ${error.message}`);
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
      setSyncMessage(
        `Queueing ${connectedProfiles.length} connected profile sync${
          connectedProfiles.length === 1 ? "" : "s"
        }...`,
      );

      const results = await Promise.allSettled(
        connectedProfiles.map((profile) => enqueueProfileSync(profile.platform)),
      );

      const failed = results
        .map((result, index) => ({ result, profile: connectedProfiles[index] }))
        .filter((item) => item.result.status === "rejected");
      const queuedJobs = results
        .filter((result): result is PromiseFulfilledResult<SyncQueueResponse> =>
          result.status === "fulfilled",
        )
        .map((result) => result.value);
      const synced = queuedJobs.length;

      if (failed.length > 0) {
        const failedLabels = failed
          .map((item) => platformLabels[item.profile.platform])
          .join(", ");
        setSyncMessage(
          `Queued ${synced}/${results.length} sync jobs. Retry manually: ${failedLabels}.`,
        );
      } else {
        setSyncMessage(
          `Queued all ${results.length} connected profile sync${
            results.length === 1 ? "" : "s"
          }. Waiting for the worker to finish...`,
        );
      }

      if (queuedJobs.length > 0) {
        await waitForSyncJobs(queuedJobs, "All profile");
      } else {
        await loadDashboard();
        void loadDashboardEnhancements();
      }
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Sync queue failed: ${error.message}`);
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
      void loadDashboardEnhancements();
    } catch (err) {
      const error = err as Error;
      setSyncMessage(`Remove failed: ${error.message}`);
    }
  }

  return {
    analysis,
    dashboard,
    enhancementLoading,
    featuredQuestion,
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

function isTerminalSyncJob(job: SyncJob) {
  return job.status === "active" || job.status === "failed";
}

function selectMediumStudyQuestion(items: StudyPlanItem[]) {
  if (items.length === 0) {
    return null;
  }

  return (
    items.find((item) => item.stage.toLowerCase() === "core") ??
    items.find((item) => item.difficulty.toLowerCase().includes("medium")) ??
    items[Math.min(1, items.length - 1)]
  );
}

function sleep(durationMs: number) {
  return new Promise((resolve) => {
    window.setTimeout(resolve, durationMs);
  });
}
