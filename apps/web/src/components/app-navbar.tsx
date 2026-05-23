"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { apiBaseUrl } from "@/lib/api";
import { signOut } from "@/lib/auth-session";

export function AppNavbar() {
  const pathname = usePathname();

  async function handleSignOut() {
    await signOut(apiBaseUrl);
    window.location.assign("/");
  }

  const linkClass = (href: string) => {
    const isActive =
      pathname === href || (href !== "/" && pathname.startsWith(`${href}/`));

    return isActive ? "text-primary" : "hover:text-primary";
  };

  return (
    <header className="sticky top-0 z-30 border-b border-white/10 bg-background/80 backdrop-blur-xl">
      <div className="mx-auto flex min-h-16 max-w-6xl flex-wrap items-center justify-between gap-3 px-5 py-3">
        <Link href="/" className="font-serif text-2xl font-bold text-primary">
          CODEPULSE
        </Link>
        <nav className="flex flex-wrap items-center gap-4 text-xs font-semibold text-muted-foreground">
          <Link href="/dashboard" className={linkClass("/dashboard")}>
            Dashboard
          </Link>
          <Link href="/analysis" className={linkClass("/analysis")}>
            Analysis
          </Link>
          <Link href="/compare" className={linkClass("/compare")}>
            Compare
          </Link>
          <Link href="/study-plan" className={linkClass("/study-plan")}>
            Study Plan
          </Link>
          <button
            className="rounded-md border border-white/10 px-3 py-2 hover:text-primary"
            onClick={() => {
              void handleSignOut();
            }}
            type="button"
          >
            Sign out
          </button>
        </nav>
      </div>
    </header>
  );
}
