import type { Stats } from "@/lib/api/types";
import { useStats } from "./useStats";

interface Metric {
  key: keyof Stats;
  label: string;
  criticalWhenPositive?: boolean;
}

const METRICS: Metric[] = [
  { key: "events", label: "Eventos" },
  { key: "packets", label: "Paquetes" },
  { key: "lost", label: "Perdidos", criticalWhenPositive: true },
  { key: "invalid", label: "Inválidos", criticalWhenPositive: true },
  { key: "unknown_types", label: "Tipos desconocidos" },
];

export function StatsBar() {
  const { data } = useStats();

  return (
    <dl className="grid grid-cols-2 border-b border-line md:grid-cols-5 md:divide-x md:divide-line">
      {METRICS.map(({ key, label, criticalWhenPositive }) => {
        const value = data?.[key];
        const critical = criticalWhenPositive === true && value !== undefined && value > 0;
        return (
          <div key={key} className="px-6 py-4">
            <dt className="text-xs text-muted">{label}</dt>
            <dd className={`mt-1 font-mono text-2xl ${critical ? "text-critical" : "text-fg"}`}>
              {value === undefined ? "—" : value.toLocaleString("es")}
            </dd>
          </div>
        );
      })}
    </dl>
  );
}