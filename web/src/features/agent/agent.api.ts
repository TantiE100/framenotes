import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Message, Page, Presentation, Run, Selection, UploadRef } from "@/lib/types.ts";

export function useMessages(id: number) {
  return useQuery<Message[]>({
    queryKey: keys.messages(id),
    queryFn: async () => {
      const page = (await call(
        client.GET("/presentations/{id}/messages", { params: { path: { id } } }),
      )) as Page<Message>;
      return page.items;
    },
  });
}

function useRunMutation<T>(id: number, send: (input: T) => Promise<Run>, onRun: (run: Run) => void) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: send,
    onSuccess: (run) => {
      queryClient.setQueryData<Presentation>(keys.presentation(id), (current) =>
        current === undefined
          ? current
          : { ...current, active_run: run, can: { ...current.can, edit: false, start_run: false } },
      );
      void queryClient.invalidateQueries({ queryKey: keys.messages(id) });
      onRun(run);
    },
    onError: () => queryClient.invalidateQueries({ queryKey: keys.presentation(id) }),
  });
}

export function useRunActions(id: number, onRun: (run: Run) => void) {
  const queryClient = useQueryClient();
  const start = useRunMutation(
    id,
    (input: { message: string; selection: Selection | null; uploads: UploadRef[] }) =>
      call(client.POST("/presentations/{id}/runs", { params: { path: { id } }, body: input })),
    onRun,
  );
  const retry = useRunMutation(
    id,
    (runId: number) => call(client.POST("/presentations/{id}/runs/{runId}/retry", { params: { path: { id, runId } } })),
    onRun,
  );
  const confirm = useRunMutation(
    id,
    (runId: number) =>
      call(client.POST("/presentations/{id}/runs/{runId}/confirm", { params: { path: { id, runId } } })),
    onRun,
  );
  const cancel = useMutation({
    mutationFn: (runId: number) =>
      call(client.POST("/presentations/{id}/runs/{runId}/cancel", { params: { path: { id, runId } } })),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: keys.presentation(id) });
      void queryClient.invalidateQueries({ queryKey: keys.messages(id) });
    },
  });
  const acceptOffer = useMutation({
    mutationFn: (offerId: number) =>
      call(client.POST("/presentations/{id}/offers/{offerId}/accept", { params: { path: { id, offerId } } })),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: keys.messages(id) });
      void queryClient.invalidateQueries({ queryKey: keys.preferences });
    },
  });
  const dismissOffer = useMutation({
    mutationFn: (offerId: number) =>
      call(client.POST("/presentations/{id}/offers/{offerId}/dismiss", { params: { path: { id, offerId } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.messages(id) }),
  });
  return { start, retry, confirm, cancel, acceptOffer, dismissOffer };
}
