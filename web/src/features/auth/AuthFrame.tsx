import type { ReactNode } from "react";
import { Wordmark } from "@/components/Logo.tsx";
import { Specimen } from "@/features/auth/Specimen.tsx";

type Props = { title: string; lead: string; children: ReactNode; footer: ReactNode };

export function AuthFrame({ title, lead, children, footer }: Props) {
  return (
    <main className="auth">
      <section className="auth-pane">
        <div className="auth-column">
          <Wordmark size={24} />
          <header className="auth-head">
            <h1 className="auth-title">{title}</h1>
            <p className="auth-lead">{lead}</p>
          </header>
          {children}
          <p className="auth-footer">{footer}</p>
        </div>
        <p className="auth-about">
          Framenotes convierte tus reuniones grabadas en notas que puedes leer, buscar y preguntar.
        </p>
      </section>
      <section className="auth-stage">
        <Specimen />
      </section>
    </main>
  );
}
