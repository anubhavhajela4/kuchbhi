import Link from "next/link";
import type { ReactNode } from "react";

type AppShellProps = {
  children: ReactNode;
};

export function AppShell({ children }: AppShellProps) {
  return (
    <main className="min-h-screen bg-background text-foreground">
      <header className="sticky top-0 z-30 border-b border-white/10 bg-background/80 backdrop-blur-xl">
        <div className="mx-auto flex min-h-16 max-w-6xl flex-wrap items-center justify-between gap-3 px-5 py-3">
          <Link href="/" className="font-serif text-2xl font-bold text-primary">
            CODEPULSE
          </Link>
          <nav className="flex flex-wrap items-center gap-4 text-xs font-semibold text-muted-foreground">
            <Link href="/dashboard" className="text-primary">
              Dashboard
            </Link>
            <Link href="/analysis" className="hover:text-primary">
              Analysis
            </Link>
            <Link href="/compare" className="hover:text-primary flex items-center gap-1">
              Compare
            </Link>
            <Link href="/study-plan" className="hover:text-primary">
              Study Plan
            </Link>
            <Link href="/" className="rounded-md border border-white/10 px-3 py-2 hover:text-primary">
              Sign out
            </Link>
          </nav>
        </div>
      </header>
      <div className="mx-auto max-w-6xl px-5 py-6">{children}</div>
    </main>
  );
}
