import { AppShell } from "@/components/app-shell";
import { DebugDuelView } from "@/features/debug-duel/debug-duel-view";

export default function DebugDuelPage() {
  return (
    <AppShell>
      <DebugDuelView />
    </AppShell>
  );
}