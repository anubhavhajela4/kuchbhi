import { Suspense } from "react";

import { AppShell } from "@/components/app-shell";
import { KineticLoader } from "@/components/kinetic-loader";
import { AnalysisView } from "@/features/analysis/analysis-view";

export default function CodeforcesAnalysisPage() {
  return (
    <AppShell>
      <Suspense fallback={<KineticLoader />}>
        <AnalysisView mode="codeforces" />
      </Suspense>
    </AppShell>
  );
}
