import { type QueryClient, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Presentation, Revision, SlideChange, SlideEdit } from "@/lib/types.ts";

export function usePresentation(id: number) {
  return useQuery<Presentation>({
    queryKey: keys.presentation(id),
    queryFn: () => call(client.GET("/presentations/{id}", { params: { path: { id } } })),
    staleTime: 5_000,
  });
}

export function setPresentation(queryClient: QueryClient, presentation: Presentation) {
  queryClient.setQueryData(keys.presentation(presentation.id), presentation);
  void queryClient.invalidateQueries({ queryKey: keys.presentations });
  void queryClient.invalidateQueries({ queryKey: keys.revisions(presentation.id) });
}

export function applySlideChange(presentation: Presentation, change: SlideChange): Presentation {
  return {
    ...presentation,
    revision: change.revision,
    can: change.can,
    undo_label: change.undo_label,
    redo_label: change.redo_label,
    slides: presentation.slides.map((slide) => (slide.id === change.slide.id ? change.slide : slide)),
  };
}

export function useEditSlide(presentationId: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: { slideId: number; revision: number; edits: SlideEdit[] }) =>
      call(
        client.POST("/presentations/{id}/slides/{slideId}/edits", {
          params: { path: { id: presentationId, slideId: input.slideId } },
          body: { revision: input.revision, edits: input.edits },
        }),
      ),
    onSuccess: (change) => {
      queryClient.setQueryData<Presentation>(keys.presentation(presentationId), (current) =>
        current === undefined ? current : applySlideChange(current, change),
      );
      void queryClient.invalidateQueries({ queryKey: keys.revisions(presentationId) });
      void queryClient.invalidateQueries({ queryKey: keys.presentations });
      void queryClient.invalidateQueries({ queryKey: keys.datasets(presentationId) });
    },
    onError: () => queryClient.invalidateQueries({ queryKey: keys.presentation(presentationId) }),
  });
}

function usePresentationMutation<T>(presentationId: number, run: (input: T) => Promise<Presentation>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: (presentation) => setPresentation(queryClient, presentation),
    onError: () => queryClient.invalidateQueries({ queryKey: keys.presentation(presentationId) }),
  });
}

export function useSlideActions(id: number) {
  const reorder = usePresentationMutation(id, (input: { revision: number; slideIds: number[] }) =>
    call(
      client.PUT("/presentations/{id}/slides/order", {
        params: { path: { id } },
        body: { revision: input.revision, slide_ids: input.slideIds },
      }),
    ),
  );
  const duplicate = usePresentationMutation(id, (input: { slideId: number; revision: number }) =>
    call(
      client.POST("/presentations/{id}/slides/{slideId}/duplicate", {
        params: { path: { id, slideId: input.slideId } },
        body: { revision: input.revision },
      }),
    ),
  );
  const remove = usePresentationMutation(id, (input: { slideId: number; revision: number }) =>
    call(
      client.DELETE("/presentations/{id}/slides/{slideId}", {
        params: { path: { id, slideId: input.slideId }, query: { revision: input.revision } },
      }),
    ),
  );
  const undo = usePresentationMutation(id, (revision: number) =>
    call(client.POST("/presentations/{id}/undo", { params: { path: { id } }, body: { revision } })),
  );
  const redo = usePresentationMutation(id, (revision: number) =>
    call(client.POST("/presentations/{id}/redo", { params: { path: { id } }, body: { revision } })),
  );
  const rename = usePresentationMutation(id, (input: { title: string; revision: number }) =>
    call(client.PATCH("/presentations/{id}", { params: { path: { id } }, body: input })),
  );
  const template = usePresentationMutation(id, (input: { templateId: number; revision: number }) =>
    call(
      client.PUT("/presentations/{id}/template", {
        params: { path: { id } },
        body: { template_id: input.templateId, revision: input.revision },
      }),
    ),
  );
  const restore = usePresentationMutation(id, (input: { revisionId: number; revision: number }) =>
    call(
      client.POST("/presentations/{id}/revisions/{revisionId}/restore", {
        params: { path: { id, revisionId: input.revisionId } },
        body: { revision: input.revision },
      }),
    ),
  );
  const revert = usePresentationMutation(id, (input: { revisionId: number; revision: number }) =>
    call(
      client.POST("/presentations/{id}/revisions/{revisionId}/revert", {
        params: { path: { id, revisionId: input.revisionId } },
        body: { revision: input.revision },
      }),
    ),
  );
  return { reorder, duplicate, remove, undo, redo, rename, template, restore, revert };
}

export function useRevisions(id: number, enabled: boolean) {
  return useQuery<Revision[]>({
    queryKey: keys.revisions(id),
    queryFn: async () => (await call(client.GET("/presentations/{id}/revisions", { params: { path: { id } } }))).items,
    enabled,
  });
}

export function useShare(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (enabled: boolean) =>
      call(client.PUT("/presentations/{id}/share", { params: { path: { id } }, body: { enabled } })),
    onSuccess: (share) =>
      queryClient.setQueryData<Presentation>(keys.presentation(id), (current) =>
        current === undefined ? current : { ...current, share },
      ),
  });
}

export function useSaveAsTemplate(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (name: string) =>
      call(client.POST("/presentations/{id}/template-copy", { params: { path: { id } }, body: { name } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.templates }),
  });
}

export function imageUrl(presentationId: number, assetId: number): string {
  return `/api/presentations/${presentationId}/images/${assetId}`;
}
