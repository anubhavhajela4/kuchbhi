import { AppShell } from "@/components/app-shell";

export default function DashboardPage() {
  return (
    <AppShell>
      <section className="grid gap-4 md:grid-cols-3">
        <div className="rounded-md border border-border bg-white p-5">
          <p className="text-sm text-muted-foreground">Profiles</p>
          <p className="mt-2 text-2xl font-semibold">Not connected</p>
        </div>
        <div className="rounded-md border border-border bg-white p-5">
          <p className="text-sm text-muted-foreground">Analysis</p>
          <p className="mt-2 text-2xl font-semibold">Pending sync</p>
        </div>
        <div className="rounded-md border border-border bg-white p-5">
          <p className="text-sm text-muted-foreground">Today&apos;s plan</p>
          <p className="mt-2 text-2xl font-semibold">Not generated</p>
        </div>
      </section>
    </AppShell>
  );
}
