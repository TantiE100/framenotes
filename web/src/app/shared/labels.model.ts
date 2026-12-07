export type Tone = "neutral" | "accent" | "resolved" | "unresolved" | "unconfirmed";

export type StatusKey = "no_versions" | "processing" | "in_review" | "changes_requested" | "approved";

const projectStatus: Record<StatusKey, { label: string; tone: Tone }> = {
  no_versions: { label: "Sin versiones", tone: "neutral" },
  processing: { label: "Procesando", tone: "unconfirmed" },
  in_review: { label: "En revisión", tone: "accent" },
  changes_requested: { label: "Cambios pedidos", tone: "unresolved" },
  approved: { label: "Aprobado", tone: "resolved" },
};

export function projectStatusOf(status: StatusKey): { label: string; tone: Tone } {
  return projectStatus[status];
}

export type VerdictKey = "resolved" | "unresolved" | "unconfirmed";

const verdicts: Record<VerdictKey, { label: string; tone: Tone }> = {
  resolved: { label: "Resuelta", tone: "resolved" },
  unresolved: { label: "No resuelta", tone: "unresolved" },
  unconfirmed: { label: "Sin confirmar", tone: "unconfirmed" },
};

export interface VerificationLike {
  readonly status: "pending" | "done" | "failed";
  readonly verdict: VerdictKey | null;
}

export function verdictOf(verification: VerificationLike): { label: string; tone: Tone } {
  if (verification.status === "pending") {
    return { label: "Verificando…", tone: "neutral" };
  }
  if (verification.status === "failed" || verification.verdict === null) {
    return { label: "Sin verificar", tone: "neutral" };
  }
  return verdicts[verification.verdict];
}
