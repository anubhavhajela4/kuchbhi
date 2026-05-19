import { AppNavbar } from "@/components/app-navbar";
import { StudyPlanView } from "@/features/study-plan/study-plan-view";

export default function StudyPlanPage() {
  return (
    <div className="min-h-screen bg-background text-foreground">
      <AppNavbar />
      <div className="mx-auto max-w-6xl px-5 py-6">
        <StudyPlanView />
      </div>
    </div>
  );
}
