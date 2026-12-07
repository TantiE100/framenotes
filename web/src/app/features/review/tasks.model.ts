import type { Task } from "../../core/contract/types";

export function hasPendingVerification(tasks: readonly Task[]): boolean {
  return tasks.some((task) => task.verification?.status === "pending");
}

export type Confirmation = "closed" | "reopened";

export function nextConfirmations(task: Task): { value: Confirmation; label: string }[] {
  const current = task.verification?.confirmation ?? null;
  if (current === "closed") {
    return [{ value: "reopened", label: "Reabrir" }];
  }
  if (current === "reopened") {
    return [{ value: "closed", label: "Cerrar" }];
  }
  return [
    { value: "closed", label: "Cerrar" },
    { value: "reopened", label: "Sigue pendiente" },
  ];
}

export function pluralize(count: number, singular: string, plural: string): string {
  return `${count} ${count === 1 ? singular : plural}`;
}
