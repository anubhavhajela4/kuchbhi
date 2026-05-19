import { AppNavbar } from "@/components/app-navbar";
import { AnalysisView } from "@/features/analysis/analysis-view";

export default function CodeforcesAnalysisPage() {
  return (
    <div className="min-h-screen bg-background text-foreground">
      <AppNavbar />
      <div className="mx-auto max-w-6xl px-5 py-6">
        <AnalysisView mode="codeforces" />
      </div>
    </div>
  );
}
