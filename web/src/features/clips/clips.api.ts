import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { isPending } from "@/features/clips/clips.model.ts";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Clip, ClipInput } from "@/lib/types.ts";

const pollMs = 2000;

function clipsKey(meetingId: number) {
  return keys.part(`m${meetingId}`, "clips");
}

export function useClips(meetingId: number, enabled: boolean) {
  return useQuery({
    queryKey: clipsKey(meetingId),
    enabled,
    staleTime: 0,
    refetchInterval: (query) => (isPending(query.state.data ?? []) ? pollMs : false),
    queryFn: async (): Promise<Clip[]> =>
      (await call(client.GET("/meetings/{id}/clips", { params: { path: { id: meetingId } } }))).items,
  });
}

export function useCreateClip(meetingId: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: ClipInput) =>
      call(client.POST("/meetings/{id}/clips", { params: { path: { id: meetingId } }, body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clipsKey(meetingId) }),
  });
}

export function useDeleteClip(meetingId: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (clipId: number) =>
      call(client.DELETE("/meetings/{id}/clips/{clipId}", { params: { path: { id: meetingId, clipId } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clipsKey(meetingId) }),
  });
}

export function useShareClip(meetingId: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: { clipId: number; enabled: boolean }) =>
      call(
        client.PUT("/meetings/{id}/clips/{clipId}/share", {
          params: { path: { id: meetingId, clipId: input.clipId } },
          body: { enabled: input.enabled },
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clipsKey(meetingId) }),
  });
}
