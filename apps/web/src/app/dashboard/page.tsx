import { AppShell } from "@/components/app-shell";
import { KineticLoader } from "@/components/kinetic-loader";
import { DashboardView } from "@/features/dashboard/dashboard-view";
import { Suspense } from "react";

export default function DashboardPage() {
  return (
    <AppShell>
      <Suspense fallback={<KineticLoader />}>
        <DashboardView />
      </Suspense>
    </AppShell>
  );
}
