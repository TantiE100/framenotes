import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Account, Family, Template } from "@/lib/types.ts";

export function useTemplates() {
  return useQuery<Template[]>({
    queryKey: keys.templates,
    queryFn: async () => (await call(client.GET("/templates"))).items,
  });
}

export function useImportTemplate() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: { upload_id: number; name: string; family: Family }) =>
      call(client.POST("/templates", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.templates }),
  });
}

export function useRenameTemplate() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: number; name: string }) =>
      call(
        client.PATCH("/templates/{templateId}", {
          params: { path: { templateId: input.id } },
          body: { name: input.name },
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.templates }),
  });
}

export function useDeleteTemplate() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: number) =>
      call(client.DELETE("/templates/{templateId}", { params: { path: { templateId: id } } })),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: keys.templates });
      void queryClient.invalidateQueries({ queryKey: keys.me });
    },
  });
}

export function useFavoriteTemplate() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (templateId: number | null) =>
      call(client.PUT("/preferences/favorite-template", { body: { template_id: templateId } })),
    onSuccess: (account: Account) => queryClient.setQueryData(keys.me, account),
  });
}

export function templateLogoUrl(id: number): string {
  return `/api/templates/${id}/logo`;
}
