import { Suspense } from "react";

import { KineticLoader } from "@/components/kinetic-loader";
import { AnalysisView } from "@/features/analysis/analysis-view";

export default function AnalysisPage() {
  return (
    <Suspense fallback={<KineticLoader />}>
      <AnalysisView />
    </Suspense>
  );
}
