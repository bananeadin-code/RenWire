import type { ReactNode } from "react";
import { useTheme } from "@/features/theme/useTheme";

interface AppShellProps {
  connected: boolean;
  children: ReactNode;
}

export function AppShell({ connected, children }: AppShellProps) {
  const { theme, toggle } = useTheme();

  return (
    <div className="min-h-screen bg-canvas text-fg">
      <header className="flex items-center justify-between border-b border-line px-6 py-4">
        <span className="text-base font-medium tracking-tight">RenWire</span>
        <div className="flex items-center gap-8 text-xs">
          <span className={connected ? "text-muted" : "text-critical"}>
            {connected ? "Brain conectado" : "Brain sin conexión"}
          </span>
          <button
            type="button"
            onClick={toggle}
            className="text-muted hover:text-fg focus-visible:outline focus-visible:outline-1 focus-visible:outline-accent"
          >
            {theme === "dark" ? "Tema claro" : "Tema oscuro"}
          </button>
        </div>
      </header>
      <main>{children}</main>
    </div>
  );
}