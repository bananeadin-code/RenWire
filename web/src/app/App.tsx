import { AppShell } from "@/components/AppShell";
import { Section } from "@/components/Section";
import { PacketsTable } from "@/features/packets/PacketsTable";
import { StatsBar } from "@/features/stats/StatsBar";
import { useStats } from "@/features/stats/useStats";
import { config } from "@/config";

export function App() {
  const { isError } = useStats();

  return (
    <AppShell connected={!isError}>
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