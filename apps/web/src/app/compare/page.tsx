"use client";

import { useState } from "react";
import { AppShell } from "@/components/app-shell";
import { ComparisonSearchBar } from "@/features/comparison/search-bar";
import { ComparisonView } from "@/features/comparison/comparison-view";
import { ComparisonResponse } from "@/types/comparison";
import { apiGet } from "@/lib/api";

export default function ComparePage() {
  const [data, setData] = useState<ComparisonResponse | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState("");

  const handleSearch = async (userA: string, userB: string, platform: string) => {
    setIsLoading(true);
    setError("");
    setData(null);

    try {
      const result = await apiGet<ComparisonResponse>(`/compare?userA=${encodeURIComponent(userA)}&userB=${encodeURIComponent(userB)}&platform=${encodeURIComponent(platform)}`);
      setData(result);
    } catch (err: unknown) {
      const errorMessage = err instanceof Error ? err.message : "An error occurred while fetching comparison data.";
      setError(errorMessage);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <AppShell>
      <div className="relative min-h-screen overflow-x-hidden bg-[#07090f] text-foreground">
      <div className="pointer-events-none fixed inset-0 -z-10">
        <div className="absolute inset-0 bg-[radial-gradient(circle_at_2px_2px,rgba(173,198,255,0.07)_1px,transparent_0)] bg-[size:36px_36px]" />
        <div className="absolute left-[-15%] top-[10%] h-[420px] w-[420px] rounded-full bg-primary/15 blur-[120px]" />
        <div className="absolute right-[-10%] top-[28%] h-[460px] w-[460px] rounded-full bg-secondary/15 blur-[130px]" />
        <div className="absolute bottom-[-18%] left-1/2 h-[420px] w-[820px] -translate-x-1/2 rounded-full bg-tertiary/10 blur-[120px]" />
      </div>

      <div className="mx-auto w-full max-w-7xl px-4 pb-12 pt-20 md:px-6 md:pt-24">
        <div className="mb-10 rounded-2xl border border-white/10 bg-[#0b0f1a]/75 p-6 backdrop-blur-xl md:p-8">
          <p className="mb-3 inline-flex rounded-full border border-primary/30 bg-primary/10 px-3 py-1 text-[10px] font-semibold tracking-[0.16em] text-primary uppercase">
            Head To Head Intelligence
          </p>
          <h1 className="text-4xl font-semibold tracking-tight text-white md:text-5xl">
            Comparison Command Center
          </h1>
          <p className="mt-3 max-w-3xl text-sm text-muted-foreground md:text-base">
            Compare two handles across key metrics, category strengths, and AI-backed insights. Results are generated from your current backend response model.
          </p>
        </div>

        <ComparisonSearchBar onSearch={handleSearch} isLoading={isLoading} />

        {error && (
          <div className="bg-red-500/10 border border-red-500/50 text-red-400 p-4 rounded-xl text-center max-w-lg mx-auto">
            {error}
          </div>
        )}

        {data && <ComparisonView data={data} />}
      </div>
    </div>
    </AppShell>
  );
}
