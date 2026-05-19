import { Suspense } from "react";

import { KineticLoader } from "@/components/kinetic-loader";
import { AnalysisView } from "@/features/analysis/analysis-view";

export default function CodeforcesAnalysisPage() {
  return (
    <Suspense fallback={<KineticLoader />}>
      <AnalysisView mode="codeforces" />
    </Suspense>
  );
}
