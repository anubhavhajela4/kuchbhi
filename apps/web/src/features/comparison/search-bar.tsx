"use client";

import { useState } from "react";
import { Search, Swords, Trophy } from "lucide-react";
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
    <div className="w-full max-w-5xl mx-auto mb-12">
      <div className="bg-[#0a0a0a]/80 backdrop-blur-xl border border-white/5 rounded-2xl p-6 md:p-8 shadow-2xl relative overflow-hidden transition-all duration-300 hover:border-white/10">
        {/* Glow Element */}
        <div className="absolute -top-24 -left-24 w-48 h-48 bg-primary/10 blur-[80px] rounded-full pointer-events-none" />
        <div className="absolute -bottom-24 -right-24 w-48 h-48 bg-secondary/10 blur-[80px] rounded-full pointer-events-none" />

        <form onSubmit={handleSubmit} className="relative z-10 space-y-6">
          <div className="flex flex-col lg:flex-row items-center justify-between gap-6 md:gap-8">
            
            {/* Challenger 1 */}
            <div className="flex-1 w-full space-y-3">
              <label className="text-[11px] font-semibold tracking-wider text-muted-foreground uppercase block font-mono">
                Challenger 1
              </label>
              <input
                type="text"
                placeholder="Enter handle..."
                value={userA}
                onChange={(e) => setUserA(e.target.value)}
                className="w-full bg-[#1c1b1b] border border-white/10 rounded-xl px-4 py-3 focus:outline-none focus:ring-1 focus:ring-primary focus:border-primary transition-all text-white placeholder:text-white/20 font-mono text-sm"
                required
              />
            </div>

            {/* VS Divider */}
            <div className="flex flex-col items-center justify-center shrink-0">
              <div className="w-12 h-12 rounded-full bg-[#201f1f] border border-white/10 flex items-center justify-center font-bold text-primary italic shadow-[0_0_20px_rgba(173,198,255,0.15)] group-hover:scale-110 transition-transform duration-300">
                VS
              </div>
            </div>

            {/* Challenger 2 */}
            <div className="flex-1 w-full space-y-3">
              <label className="text-[11px] font-semibold tracking-wider text-muted-foreground uppercase block font-mono lg:text-right">
                Challenger 2
              </label>
              <input
                type="text"
                placeholder="Enter handle..."
                value={userB}
                onChange={(e) => setUserB(e.target.value)}
                className="w-full bg-[#1c1b1b] border border-white/10 rounded-xl px-4 py-3 focus:outline-none focus:ring-1 focus:ring-primary focus:border-primary transition-all text-white placeholder:text-white/20 font-mono text-sm lg:text-right"
                required
              />
            </div>
          </div>

          <div className="flex flex-col sm:flex-row items-center justify-between gap-4 pt-4 border-t border-white/5">
            <div className="flex items-center gap-3 w-full sm:w-auto">
              <label className="text-xs font-medium text-muted-foreground flex items-center gap-1.5 shrink-0">
                <Trophy className="w-3.5 h-3.5 text-primary" /> Battleground:
              </label>
              <select
                value={platform}
                onChange={(e) => setPlatform(e.target.value)}
                className="w-full sm:w-48 bg-[#1c1b1b] border border-white/10 rounded-xl px-4 py-2 focus:outline-none focus:ring-1 focus:ring-primary transition-all text-white text-xs cursor-pointer"
              >
                <option value="all">Overall (App Db)</option>
                <option value="leetcode">LeetCode API</option>
                <option value="codeforces">Codeforces API</option>
                <option value="codechef">CodeChef API</option>
              </select>
            </div>

            <button
              type="submit"
              disabled={isLoading || !userA.trim() || !userB.trim()}
              className={cn(
                "w-full sm:w-auto px-8 py-3 rounded-xl font-bold flex items-center justify-center gap-2 transition-all duration-300 shrink-0",
                isLoading || !userA.trim() || !userB.trim()
                  ? "bg-muted text-muted-foreground cursor-not-allowed"
                  : "bg-primary text-primary-foreground hover:shadow-[0_0_25px_rgba(173,198,255,0.4)] active:scale-95"
              )}
            >
              {isLoading ? (
                <div className="w-5 h-5 border-2 border-current border-t-transparent rounded-full animate-spin" />
              ) : (
                <>
                  <Swords className="w-4 h-4" />
                  COMPARE
                </>
              )}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
