"use client";

import { useState } from "react";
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
    <div className="min-h-screen pt-24 pb-12 px-4 relative overflow-hidden">
      {/* Background Gradients */}
      <div className="fixed inset-0 pointer-events-none -z-10">
        <div className="absolute top-1/4 left-1/4 w-[500px] h-[500px] bg-blue-500/20 rounded-full mix-blend-screen filter blur-[100px] opacity-50 animate-blob" />
        <div className="absolute top-1/3 right-1/4 w-[600px] h-[600px] bg-purple-500/20 rounded-full mix-blend-screen filter blur-[120px] opacity-50 animate-blob animation-delay-2000" />
        <div className="absolute -bottom-32 left-1/2 -translate-x-1/2 w-[800px] h-[400px] bg-pink-500/20 rounded-full mix-blend-screen filter blur-[150px] opacity-30 animate-blob animation-delay-4000" />
      </div>

      <div className="max-w-7xl mx-auto space-y-8">
        <div className="text-center space-y-4 mb-12">
          <h1 className="text-5xl md:text-6xl font-black text-transparent bg-clip-text bg-gradient-to-r from-blue-400 via-purple-400 to-pink-400">
            Head-to-Head Clash
          </h1>
          <p className="text-xl text-muted-foreground max-w-2xl mx-auto">
            Pit two coders against each other to see who comes out on top across problem solving, consistency, and contest performance.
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
  );
}
