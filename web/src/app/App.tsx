import { AppShell } from "@/components/AppShell";
import { Section } from "@/components/Section";
import { PacketsTable } from "@/features/packets/PacketsTable";
import { StatsBar } from "@/features/stats/StatsBar";
import { useBrainStatus } from "@/features/stats/useBrainStatus";
import { config } from "@/config";

export function App() {
  const status = useBrainStatus();

  return (
    <AppShell status={status}>
      <StatsBar />
      <Section
        title="Paquetes recientes"
        aside={`Actualización cada ${config.pollIntervalMs / 1000} s`}
      >
        <PacketsTable />
      </Section>
    </AppShell>
  );
}