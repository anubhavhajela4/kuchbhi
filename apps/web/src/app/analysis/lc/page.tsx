import { Suspense } from "react";

import { AppShell } from "@/components/app-shell";
import { KineticLoader } from "@/components/kinetic-loader";
import { AnalysisView } from "@/features/analysis/analysis-view";

export default function LeetCodeAnalysisPage() {
  return (
    <AppShell>
      <Suspense fallback={<KineticLoader />}>
        <AnalysisView mode="leetcode" />
      </Suspense>
    </AppShell>
  );
}
