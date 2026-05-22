"use client";

import { useState } from "react";
import { Swords, Trophy } from "lucide-react";
import { cn } from "@/lib/utils";

interface ComparisonSearchBarProps {
  onSearch: (userA: string, userB: string, platform: string) => void;
  isLoading: boolean;
}

export function ComparisonSearchBar({ onSearch, isLoading }: ComparisonSearchBarProps) {
  const [userA, setUserA] = useState("");
  const [userB, setUserB] = useState("");
  const [platform, setPlatform] = useState("all");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (userA.trim() && userB.trim()) {
      onSearch(userA.trim(), userB.trim(), platform);
    }
  };

  return (
    <section className="mb-10 w-full">
      <div className="relative overflow-hidden rounded-2xl border border-white/10 bg-[#0a0e16]/80 p-5 shadow-2xl backdrop-blur-xl md:p-7">
        <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_at_top,rgba(173,198,255,0.12),transparent_65%)]" />
        <div className="pointer-events-none absolute -left-16 top-0 h-56 w-56 rounded-full bg-primary/15 blur-[90px]" />
        <div className="pointer-events-none absolute -right-12 bottom-0 h-56 w-56 rounded-full bg-secondary/15 blur-[90px]" />

        <form onSubmit={handleSubmit} className="relative z-10 space-y-6">
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-[10px] font-semibold tracking-[0.2em] text-muted-foreground uppercase">
                Match Setup
              </p>
              <h2 className="mt-1 text-xl font-semibold tracking-tight text-white md:text-2xl">
                Configure Duel
              </h2>
            </div>
            <div className="hidden items-center gap-2 rounded-full border border-tertiary/30 bg-tertiary/10 px-3 py-1 text-[10px] font-semibold tracking-[0.16em] text-tertiary uppercase md:flex">
              <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-tertiary" />
              Ready
            </div>
          </div>

          <div className="grid grid-cols-1 items-end gap-4 lg:grid-cols-[1fr_auto_1fr_auto]">
            <label className="space-y-2">
              <span className="block text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase">
                Challenger A
              </span>
              <input
                type="text"
                placeholder="tourist"
                value={userA}
                onChange={(e) => setUserA(e.target.value)}
                className="w-full rounded-xl border border-white/10 bg-[#111723] px-4 py-3 text-sm text-white transition-all placeholder:text-white/30 focus:outline-none focus:ring-1 focus:ring-primary"
                required
              />
            </label>

            <div className="mx-auto hidden h-12 w-12 items-center justify-center rounded-full border border-primary/30 bg-primary/10 text-sm font-semibold tracking-widest text-primary lg:flex">
              VS
            </div>

            <label className="space-y-2">
              <span className="block text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase lg:text-right">
                Challenger B
              </span>
              <input
                type="text"
                placeholder="benq"
                value={userB}
                onChange={(e) => setUserB(e.target.value)}
                className="w-full rounded-xl border border-white/10 bg-[#111723] px-4 py-3 text-sm text-white transition-all placeholder:text-white/30 focus:outline-none focus:ring-1 focus:ring-secondary lg:text-right"
                required
              />
            </label>

            <button
              type="submit"
              disabled={isLoading || !userA.trim() || !userB.trim()}
              className={cn(
                "inline-flex h-[46px] items-center justify-center gap-2 rounded-xl px-6 text-sm font-semibold tracking-wide transition-all",
                isLoading || !userA.trim() || !userB.trim()
                  ? "cursor-not-allowed bg-muted text-muted-foreground"
                  : "bg-primary text-primary-foreground hover:shadow-[0_0_24px_rgba(173,198,255,0.45)] active:scale-[0.99]"
              )}
            >
              {isLoading ? <div className="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent" /> : <Swords className="h-4 w-4" />}
              {isLoading ? "Analysing" : "Compare"}
            </button>
          </div>

          <div className="grid grid-cols-1 gap-4 border-t border-white/10 pt-4 md:grid-cols-[1fr_auto] md:items-center">
            <label className="flex items-center gap-3">
              <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                <Trophy className="h-3.5 w-3.5 text-primary" /> Platform
              </span>
              <select
                value={platform}
                onChange={(e) => setPlatform(e.target.value)}
                className="w-full max-w-xs rounded-xl border border-white/10 bg-[#111723] px-3 py-2 text-xs text-white focus:outline-none focus:ring-1 focus:ring-primary"
              >
                <option value="all">Overall (App DB)</option>
                <option value="leetcode">LeetCode API</option>
                <option value="codeforces">Codeforces API</option>
                <option value="codechef">CodeChef API</option>
              </select>
            </label>

            <p className="text-right text-[10px] tracking-[0.14em] text-muted-foreground uppercase">
              Real-time metric comparison
            </p>
          </div>
        </form>
      </div>
    </section>
  );
}
