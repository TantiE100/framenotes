import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Export } from "@/lib/types.ts";

export function useCreateExport(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (format: "pdf" | "pptx") =>
      call(client.POST("/presentations/{id}/exports", { params: { path: { id } }, body: { format } })),
    onSuccess: (created) => queryClient.setQueryData(keys.exportStatus(id, created.id), created),
  });
}

export function useExportStatus(id: number, exportId: number | null) {
  return useQuery<Export>({
    queryKey: keys.exportStatus(id, exportId ?? 0),
    enabled: exportId !== null,
    queryFn: () =>
      call(client.GET("/presentations/{id}/exports/{exportId}", { params: { path: { id, exportId: exportId ?? 0 } } })),
    refetchInterval: (state) =>
      state.state.data?.status === "queued" || state.state.data?.status === "rendering" ? 1000 : false,
  });
}

export function exportFileUrl(id: number, exportId: number): string {
  return `/api/presentations/${id}/exports/${exportId}/file`;
}
