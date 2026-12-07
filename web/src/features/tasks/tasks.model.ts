import { colorOfKey } from "@/lib/speakers.model.ts";
import type { FollowUp, Task } from "@/lib/types.ts";

export const followUpLabels: Record<FollowUp["status"], string> = {
  progressed: "Avanzada",
  done: "Terminada",
  blocked: "Bloqueada",
};

export const noOwnerLabel = "Sin responsable";
export const noOwnerKey = "none";

export type TaskGroup = { key: string; label: string; color: string; items: Task[] };

export function groupByOwner(tasks: Task[]): TaskGroup[] {
  const groups = new Map<string, TaskGroup>();
  for (const task of tasks) {
    const key = task.owner?.key ?? noOwnerKey;
    const group = groups.get(key) ?? {
      key,
      label: task.owner?.label ?? noOwnerLabel,
      color: task.owner === null ? "#6B7280" : colorOfKey(task.owner.key),
      items: [],
    };
    group.items.push(task);
    groups.set(key, group);
  }
  return [...groups.values()].sort((a, b) => {
    if (a.key === noOwnerKey) return 1;
    if (b.key === noOwnerKey) return -1;
    return a.label.localeCompare(b.label, "es");
  });
}
