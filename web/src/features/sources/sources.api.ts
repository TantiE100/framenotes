import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Source } from "@/lib/types.ts";

export function useSources(id: number) {
  return useQuery<Source[]>({
    queryKey: keys.sources(id),
    queryFn: async () => (await call(client.GET("/presentations/{id}/sources", { params: { path: { id } } }))).items,
    refetchInterval: (state) => (state.state.data?.some((source) => source.status === "processing") ? 2000 : false),
  });
}

export function useAttachSource(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (uploadId: number) =>
      call(client.POST("/presentations/{id}/sources", { params: { path: { id } }, body: { upload_id: uploadId } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.sources(id) }),
  });
}

export function useRemoveSource(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (sourceId: number) =>
      call(client.DELETE("/presentations/{id}/sources/{sourceId}", { params: { path: { id, sourceId } } })),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: keys.sources(id) });
      void queryClient.invalidateQueries({ queryKey: keys.presentation(id) });
    },
  });
}
