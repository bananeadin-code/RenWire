import type { ReactNode } from "react";

interface SectionProps {
  title: string;
  aside?: ReactNode;
  children: ReactNode;
}

export function Section({ title, aside, children }: SectionProps) {
  return (
    <section className="border-b border-line">
      <header className="flex items-baseline justify-between border-b border-line px-6 py-3">
        <h2 className="text-sm font-medium">{title}</h2>
        {aside ? <div className="text-xs text-muted">{aside}</div> : null}
      </header>
      {children}
    </section>
  );
}