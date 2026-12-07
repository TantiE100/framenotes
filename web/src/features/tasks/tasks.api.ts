import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";

export type TaskQuery = { status: "open" | "done"; owner?: string; meeting?: number };

export function useTasks(query: TaskQuery) {
  return useQuery({
    queryKey: keys.taskList(query.status, query.owner ?? "", String(query.meeting ?? "")),
    queryFn: async () => {
      const result = await call(
        client.GET("/tasks", {
          params: {
            query: {
              status: query.status,
              ...(query.owner === undefined ? {} : { owner: query.owner }),
              ...(query.meeting === undefined ? {} : { meeting_id: query.meeting }),
            },
          },
        }),
      );
      return result.items;
    },
  });
}

export function useTaskFilters() {
  return useQuery({
    queryKey: keys.taskFilters,
    queryFn: () => call(client.GET("/tasks/filters")),
  });
}

const settleMs = 650;

export function useToggleTask() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: number; done: boolean }) =>
      call(client.PATCH("/tasks/{taskId}", { params: { path: { taskId: input.id } }, body: { done: input.done } })),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: ["meeting"],
        predicate: (query) => query.queryKey[2] === "notes",
      });
      window.setTimeout(() => {
        void queryClient.invalidateQueries({ queryKey: keys.tasks });
      }, settleMs);
    },
  });
}
