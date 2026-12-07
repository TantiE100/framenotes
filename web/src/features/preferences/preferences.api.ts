import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Preference, PreferenceCategory } from "@/lib/types.ts";

export function usePreferences() {
  return useQuery<Preference[]>({
    queryKey: keys.preferences,
    queryFn: async () => (await call(client.GET("/preferences"))).items,
  });
}

type Input = { category: PreferenceCategory; text: string };

export function useCreatePreference() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: Input) => call(client.POST("/preferences", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.preferences }),
  });
}

export function useUpdatePreference() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: Input & { id: number }) =>
      call(
        client.PATCH("/preferences/{preferenceId}", {
          params: { path: { preferenceId: input.id } },
          body: { category: input.category, text: input.text },
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.preferences }),
  });
}

export function useDeletePreference() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: number) =>
      call(client.DELETE("/preferences/{preferenceId}", { params: { path: { preferenceId: id } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.preferences }),
  });
}
