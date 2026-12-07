import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { ExampleSummary, UploadRef } from "@/lib/types.ts";

export function usePresentations(query: string) {
  return useInfiniteQuery({
    queryKey: keys.presentationList(query),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      call(
        client.GET("/presentations", {
          params: {
            query: { ...(query === "" ? {} : { q: query }), ...(pageParam === undefined ? {} : { before: pageParam }) },
          },
        }),
      ),
    getNextPageParam: (last) => last.next_cursor ?? undefined,
    refetchInterval: (state) =>
      state.state.data?.pages.some((page) => page.items.some((item) => item.generating)) ? 3000 : false,
  });
}

export function useCreatePresentation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: { prompt: string; template_id: number; uploads: UploadRef[] }) =>
      call(client.POST("/presentations", { body })),
    onSuccess: (presentation) => {
      queryClient.setQueryData(keys.presentation(presentation.id), presentation);
      void queryClient.invalidateQueries({ queryKey: keys.presentations });
    },
  });
}

export function useDuplicatePresentation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => call(client.POST("/presentations/{id}/duplicate", { params: { path: { id } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.presentations }),
  });
}

export function useDeletePresentation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => call(client.DELETE("/presentations/{id}", { params: { path: { id } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.presentations }),
  });
}

export function useExamples() {
  return useQuery<ExampleSummary[]>({
    queryKey: keys.examples,
    queryFn: async () => (await call(client.GET("/examples"))).items,
  });
}

export function useCopyExample() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (key: string) => call(client.POST("/examples/{key}/copy", { params: { path: { key } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.presentations }),
  });
}
