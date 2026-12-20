import type { ReactNode } from "react";
import type { BrainStatus } from "@/features/stats/brainStatus";
import { useTheme } from "@/features/theme/useTheme";

interface AppShellProps {
  status: BrainStatus;
  children: ReactNode;
}

const STATUS_LABEL: Record<BrainStatus, string> = {
  connecting: "Conectando con el brain",
  connected: "Brain conectado",
  disconnected: "Brain sin conexión",
};

export function AppShell({ status, children }: AppShellProps) {
  const { theme, toggle } = useTheme();

  return (
    <div className="min-h-screen bg-canvas text-fg">
      <header className="flex items-center justify-between border-b border-line px-6 py-4">
        <span className="text-base font-medium tracking-tight">RenWire</span>
        <div className="flex items-center gap-8 text-xs">
          <span className={status === "disconnected" ? "text-critical" : "text-muted"}>
            {STATUS_LABEL[status]}
          </span>
          <button
            type="button"
            onClick={toggle}
            className="text-muted hover:text-fg focus-visible:outline focus-visible:outline-1 focus-visible:outline-focus"
          >
            {theme === "dark" ? "Tema claro" : "Tema oscuro"}
          </button>
        </div>
      </header>
      <main>{children}</main>
    </div>
  );
}