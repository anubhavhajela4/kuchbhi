import { Suspense } from "react";

import { KineticLoader } from "@/components/kinetic-loader";
import { AnalysisView } from "@/features/analysis/analysis-view";

export default function LeetCodeAnalysisPage() {
  return (
    <Suspense fallback={<KineticLoader />}>
      <AnalysisView mode="leetcode" />
    </Suspense>
  );
}
