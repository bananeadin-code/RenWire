import type { ReactNode } from "react";
import type { PacketRecord } from "@/lib/api/types";
import { formatHead, formatTime } from "@/lib/format";
import { usePackets } from "./usePackets";

interface Column {
  label: string;
  className?: string;
  render: (packet: PacketRecord) => ReactNode;
}

const COLUMNS: Column[] = [
  { label: "id", render: (p) => p.id },
  { label: "hora (UTC)", render: (p) => formatTime(p.ts) },
  { label: "sensor", render: (p) => p.sensor },
  { label: "seq", render: (p) => p.seq },
  { label: "len", render: (p) => p.len },
  { label: "caplen", render: (p) => p.caplen },
  { label: "head", className: "text-subtle", render: (p) => formatHead(p.head, p.linktype) },
];

const CELL = "whitespace-nowrap px-3 py-2 first:pl-6 last:pr-6";

export function PacketsTable() {
  const { data, isPending, isError } = usePackets();

  if (isPending) {
    return <p className="px-6 py-4 text-sm text-subtle">Cargando paquetes</p>;
  }

  if (isError) {
    return <p className="px-6 py-4 text-sm text-critical">No se pudo conectar con el brain.</p>;
  }

  if (data.packets.length === 0) {
    return (
      <p className="px-6 py-4 text-sm text-subtle">
        Todavía no hay paquetes. Envía eventos desde el sensor para verlos aquí.
      </p>
    );
  }

  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse font-mono text-xs">
        <thead>
          <tr className="border-b border-line text-left text-subtle">
            {COLUMNS.map((column) => (
              <th key={column.label} className={`${CELL} font-normal`}>
                {column.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {data.packets.map((packet) => (
            <tr key={packet.id} className="border-b border-line hover:bg-panel">
              {COLUMNS.map((column) => (
                <td key={column.label} className={`${CELL} ${column.className ?? ""}`}>
                  {column.render(packet)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}