import type { ReactNode } from "react";
import { Wordmark } from "@/components/Logo.tsx";
import { Specimen } from "@/features/auth/Specimen.tsx";

export function AuthFrame({ title, lead, children }: { title: string; lead: string; children: ReactNode }) {
  return (
    <main className="auth">
      <section className="auth-form">
        <Wordmark size={22} />
        <div className="auth-body">
          <h1 className="auth-title">{title}</h1>
          <p className="auth-lead">{lead}</p>
          {children}
        </div>
        <p className="auth-foot">Presentaciones que se arman con lo que pides, con tus documentos y tus datos.</p>
      </section>
      <section className="auth-demo" aria-label="Una presentación armándose">
        <Specimen />
      </section>
    </main>
  );
}
