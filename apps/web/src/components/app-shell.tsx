import type { ReactNode } from "react";
import { AppNavbar } from "@/components/app-navbar";

type AppShellProps = {
  children: ReactNode;
};

export function AppShell({ children }: AppShellProps) {
  return (
    <main className="min-h-screen bg-background text-foreground">
      <AppNavbar />
      <div className="mx-auto max-w-6xl px-5 py-6">{children}</div>
    </main>
  );
}
