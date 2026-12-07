import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { ColumnType, Dataset, DatasetChange, Presentation } from "@/lib/types.ts";

export function useDatasets(id: number) {
  return useQuery<Dataset[]>({
    queryKey: keys.datasets(id),
    queryFn: async () => (await call(client.GET("/presentations/{id}/datasets", { params: { path: { id } } }))).items,
    refetchInterval: (state) =>
      state.state.data?.some((dataset) => dataset.findings_status === "pending") ? 2000 : false,
  });
}

export function useDatasetActions(id: number) {
  const queryClient = useQueryClient();
  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: keys.datasets(id) });
    void queryClient.invalidateQueries({ queryKey: keys.presentation(id) });
  };
  const attach = useMutation({
    mutationFn: (input: { uploadId: number; sheet: string | null }) =>
      call(
        client.POST("/presentations/{id}/datasets", {
          params: { path: { id } },
          body: { upload_id: input.uploadId, sheet: input.sheet },
        }),
      ),
    onSuccess: refresh,
  });
  const patch = useMutation({
    mutationFn: (input: { datasetId: number; sheet: string | null; types: Array<{ key: string; type: ColumnType }> }) =>
      call(
        client.PATCH("/presentations/{id}/datasets/{datasetId}", {
          params: { path: { id, datasetId: input.datasetId } },
          body: { sheet: input.sheet, column_types: input.types },
        }),
      ),
    onSuccess: refresh,
  });
  const replace = useMutation({
    mutationFn: (input: { datasetId: number; uploadId: number; sheet: string | null }): Promise<DatasetChange> =>
      call(
        client.PUT("/presentations/{id}/datasets/{datasetId}/file", {
          params: { path: { id, datasetId: input.datasetId } },
          body: { upload_id: input.uploadId, sheet: input.sheet },
        }),
      ),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: (datasetId: number) =>
      call(client.DELETE("/presentations/{id}/datasets/{datasetId}", { params: { path: { id, datasetId } } })),
    onSuccess: refresh,
  });
  const finding = useMutation({
    mutationFn: (input: { datasetId: number; findingId: string; revision: number }) =>
      call(
        client.POST("/presentations/{id}/datasets/{datasetId}/findings/{findingId}/slide", {
          params: { path: { id, datasetId: input.datasetId, findingId: input.findingId } },
          body: { revision: input.revision, position: null },
        }),
      ),
    onSuccess: (change) => {
      queryClient.setQueryData<Presentation>(keys.presentation(id), (current) =>
        current === undefined
          ? current
          : {
              ...current,
              revision: change.revision,
              can: change.can,
              undo_label: change.undo_label,
              redo_label: change.redo_label,
              slides: [...current.slides, change.slide],
            },
      );
      void queryClient.invalidateQueries({ queryKey: keys.datasets(id) });
    },
  });
  return { attach, patch, replace, remove, finding };
}
