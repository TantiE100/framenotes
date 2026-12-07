import type { Chapter, SharedTask, Task } from "@/lib/types.ts";

export type NotesTask = Task | SharedTask;

export function isOwnerTask(task: NotesTask): task is Task {
  return "meeting" in task;
}

export function currentChapterId(chapters: Chapter[], ms: number): number | null {
  let found: Chapter | null = null;
  for (const chapter of chapters) {
    if (chapter.start_ms <= ms && (found === null || chapter.start_ms >= found.start_ms)) {
      found = chapter;
    }
  }
  return found?.id ?? null;
}
