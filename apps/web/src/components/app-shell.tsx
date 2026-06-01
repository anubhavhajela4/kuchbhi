"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { useState } from "react";
import {
  BarChart3,
  BookOpenCheck,
  GitCompareArrows,
  LayoutDashboard,
  LogOut,
  Menu,
  Sparkles,
  Trophy,
  UserRoundCog,
  X,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";

import { apiBaseUrl } from "@/lib/api";
import { signOut } from "@/lib/auth-session";

type AppShellProps = {
  children: ReactNode;
};

const navItems = [
  { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { label: "Analysis", href: "/analysis", icon: BarChart3 },
  { label: "LeetCode analysis", href: "/analysis/lc", icon: BarChart3 },
  { label: "Codeforces analysis", href: "/analysis/cf", icon: BarChart3 },
  { label: "Study Plan", href: "/study-plan", icon: BookOpenCheck },
  { label: "Compare", href: "/compare", icon: GitCompareArrows },
  { label: "Debug Duel", href: "/debug-duel", icon: Trophy },
];

const profileActions = [
  { label: "Change profiles", href: "/dashboard?settings=profiles", icon: UserRoundCog },
  { label: "Generate flex card", href: "/dashboard?flex=card", icon: Sparkles },
];

export function AppShell({ children }: AppShellProps) {
  const pathname = usePathname();
  const [menuOpen, setMenuOpen] = useState(false);

  async function handleSignOut() {
    setMenuOpen(false);
    await signOut(apiBaseUrl);
    window.location.assign("/");
  }

  return (
    <main className="min-h-screen bg-background text-foreground">
      <header className="sticky top-0 z-30 border-b border-white/10 bg-background/80 backdrop-blur-xl">
        <div className="mx-auto flex min-h-16 max-w-6xl items-center justify-between gap-3 px-5 py-3">
          <Link href="/" className="font-serif text-2xl font-bold text-primary">
            CODEPULSE
          </Link>
          <div className="relative">
            <button
              aria-expanded={menuOpen}
              aria-label={menuOpen ? "Close navigation menu" : "Open navigation menu"}
              className="focus-ring flex h-10 w-10 items-center justify-center rounded-md border border-white/10 bg-white/[0.03] text-primary transition hover:border-primary/40 hover:bg-primary/10"
              onClick={() => setMenuOpen((open) => !open)}
              type="button"
            >
              {menuOpen ? (
                <X className="h-5 w-5" aria-hidden="true" />
              ) : (
                <Menu className="h-5 w-5" aria-hidden="true" />
              )}
            </button>

            {menuOpen ? (
              <div className="absolute right-0 top-12 z-50 w-[min(88vw,340px)] overflow-hidden rounded-xl border border-white/10 bg-background shadow-2xl">
                <nav className="p-2">
                  <p className="px-3 py-2 font-mono text-[10px] uppercase text-tertiary">
                    pages
                  </p>
                  <div className="grid gap-1">
                    {navItems.map((item) => (
                      <AppMenuLink
                        active={pathname === item.href}
                        href={item.href}
                        icon={item.icon}
                        key={item.href}
                        label={item.label}
                        onClick={() => setMenuOpen(false)}
                      />
                    ))}
                  </div>

                  <div className="mt-2 border-t border-white/10 pt-2">
                    <p className="px-3 py-2 font-mono text-[10px] uppercase text-tertiary">
                      profile
                    </p>
                    <div className="grid gap-1">
                      {profileActions.map((item) => (
                        <AppMenuLink
                          active={false}
                          href={item.href}
                          icon={item.icon}
                          key={item.href}
                          label={item.label}
                          onClick={() => setMenuOpen(false)}
                        />
                      ))}
                    </div>
                  </div>

                  <div className="mt-2 border-t border-white/10 pt-2">
                    <button
                      className="flex items-center gap-3 rounded-lg px-3 py-3 text-sm font-semibold text-muted-foreground transition hover:bg-white/[0.04] hover:text-primary"
                      onClick={() => {
                        void handleSignOut();
                      }}
                      type="button"
                    >
                      <LogOut className="h-4 w-4" aria-hidden="true" />
                      Sign out
                    </button>
                  </div>
                </nav>
              </div>
            ) : null}
          </div>
        </div>
      </header>
      <div className="mx-auto max-w-6xl px-5 py-6">{children}</div>
    </main>
  );
}

function AppMenuLink({
  active,
  href,
  icon: Icon,
  label,
  onClick,
}: {
  active: boolean;
  href: string;
  icon: LucideIcon;
  label: string;
  onClick: () => void;
}) {
  return (
    <Link
      className={`flex items-center justify-between gap-3 rounded-lg px-3 py-3 text-sm font-semibold transition ${
        active
          ? "bg-primary/10 text-primary"
          : "text-muted-foreground hover:bg-white/[0.04] hover:text-primary"
      }`}
      href={href}
      onClick={onClick}
    >
      <span className="flex items-center gap-3">
        <Icon className="h-4 w-4" aria-hidden="true" />
        {label}
      </span>
      {active ? (
        <span className="h-1.5 w-1.5 rounded-full bg-primary" aria-hidden="true" />
      ) : null}
    </Link>
  );
}
