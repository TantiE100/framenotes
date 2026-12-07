import { type QueryKey, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { stageDone } from "@/features/meeting/meeting.model.ts";
import { type MeetingSource, scopeOf } from "@/features/meeting/source.model.ts";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Meeting, Notes, Scene, Segment, SharedNotes, SpeakerChip, SpeakerDetail } from "@/lib/types.ts";

const pollMs = 2000;

export type ViewMeeting = {
  title: string;
  recorded_at: string;
  duration_ms: number;
  has_video: boolean;
  width: number | null;
  height: number | null;
  has_speech: boolean | null;
  waveform: number[];
  speakers: SpeakerChip[];
  owner: Meeting | null;
};

export type ViewNotes = Omit<Notes, "tasks" | "stale"> & {
  tasks: Notes["tasks"] | SharedNotes["tasks"];
  stale: boolean;
};

function viewOf(meeting: Meeting): ViewMeeting {
  return { ...meeting, owner: meeting };
}

export function useMeeting(source: MeetingSource) {
  const scope = scopeOf(source);
  return useQuery({
    queryKey: keys.meeting(scope),
    queryFn: async (): Promise<ViewMeeting> => {
      if (source.kind === "owner") {
        return viewOf(await call(client.GET("/meetings/{id}", { params: { path: { id: source.id } } })));
      }
      const shared = await call(client.GET("/shared/meetings/{token}", { params: { path: { token: source.token } } }));
      return { ...shared, owner: null };
    },
    refetchInterval: (query) => (query.state.data?.owner?.status === "processing" ? pollMs : false),
    staleTime: 0,
  });
}

type PartOptions = { ready: boolean; processing: boolean };

export function partOptions(
  meeting: ViewMeeting | undefined,
  stage: "prepare" | "transcribe" | "scenes" | "notes",
): PartOptions {
  if (meeting === undefined) {
    return { ready: false, processing: false };
  }
  if (meeting.owner === null) {
    return { ready: true, processing: false };
  }
  return { ready: stageDone(meeting.owner.stages, stage), processing: meeting.owner.status === "processing" };
}

function partKey(source: MeetingSource, part: string): QueryKey {
  return keys.part(scopeOf(source), part);
}

export function useTranscript(source: MeetingSource, meeting: ViewMeeting | undefined) {
  const options = partOptions(meeting, "transcribe");
  return useQuery({
    queryKey: partKey(source, "transcript"),
    enabled: options.ready && meeting?.has_speech !== false,
    refetchInterval: options.processing ? pollMs : false,
    staleTime: 0,
    queryFn: async (): Promise<Segment[]> => {
      const result =
        source.kind === "owner"
          ? await call(client.GET("/meetings/{id}/transcript", { params: { path: { id: source.id } } }))
          : await call(
              client.GET("/shared/meetings/{token}/transcript", { params: { path: { token: source.token } } }),
            );
      return result.items;
    },
  });
}

export function useSpeakers(source: MeetingSource, meeting: ViewMeeting | undefined) {
  const options = partOptions(meeting, "transcribe");
  return useQuery({
    queryKey: partKey(source, "speakers"),
    enabled: options.ready && meeting?.has_speech !== false,
    refetchInterval: options.processing ? pollMs : false,
    staleTime: 0,
    queryFn: async (): Promise<SpeakerDetail[]> => {
      if (source.kind === "owner") {
        return (await call(client.GET("/meetings/{id}/speakers", { params: { path: { id: source.id } } }))).items;
      }
      const shared = await call(
        client.GET("/shared/meetings/{token}/speakers", { params: { path: { token: source.token } } }),
      );
      return shared.items.map((speaker) => ({ ...speaker, suggestions: [] }));
    },
  });
}

export function useScenes(source: MeetingSource, meeting: ViewMeeting | undefined) {
  const options = partOptions(meeting, "scenes");
  return useQuery({
    queryKey: partKey(source, "scenes"),
    enabled: meeting?.has_video === true,
    refetchInterval: options.processing ? pollMs : false,
    staleTime: 0,
    queryFn: async (): Promise<Scene[]> => {
      const result =
        source.kind === "owner"
          ? await call(client.GET("/meetings/{id}/scenes", { params: { path: { id: source.id } } }))
          : await call(client.GET("/shared/meetings/{token}/scenes", { params: { path: { token: source.token } } }));
      return result.items;
    },
  });
}

export function useNotes(source: MeetingSource, meeting: ViewMeeting | undefined) {
  const options = partOptions(meeting, "notes");
  return useQuery({
    queryKey: partKey(source, "notes"),
    enabled: meeting !== undefined && meeting.has_speech !== false && (options.ready || meeting.owner === null),
    refetchInterval: options.processing ? pollMs : false,
    staleTime: 0,
    queryFn: async (): Promise<ViewNotes> => {
      if (source.kind === "owner") {
        return call(client.GET("/meetings/{id}/notes", { params: { path: { id: source.id } } }));
      }
      const shared = await call(
        client.GET("/shared/meetings/{token}/notes", { params: { path: { token: source.token } } }),
      );
      return { ...shared, stale: false };
    },
  });
}

function useInvalidateMeeting(id: number) {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: ["meeting", scopeOf({ kind: "owner", id })] });
}

export function useRenameMeeting(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (title: string) => call(client.PATCH("/meetings/{id}", { params: { path: { id } }, body: { title } })),
    onSuccess: (meeting) => {
      queryClient.setQueryData(keys.meeting(scopeOf({ kind: "owner", id })), viewOf(meeting));
      void queryClient.invalidateQueries({ queryKey: keys.meetings });
      void queryClient.invalidateQueries({ queryKey: keys.tasks });
    },
  });
}

export function useDeleteMeeting(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => call(client.DELETE("/meetings/{id}", { params: { path: { id } } })),
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: ["meeting", scopeOf({ kind: "owner", id })] });
      void queryClient.invalidateQueries({ queryKey: keys.meetings });
      void queryClient.invalidateQueries({ queryKey: keys.tasks });
    },
  });
}

export function useRetry(id: number) {
  const invalidate = useInvalidateMeeting(id);
  return useMutation({
    mutationFn: () => call(client.POST("/meetings/{id}/retry", { params: { path: { id } } })),
    onSuccess: invalidate,
  });
}

export function useRegenerate(id: number) {
  const invalidate = useInvalidateMeeting(id);
  return useMutation({
    mutationFn: () => call(client.POST("/meetings/{id}/notes/regenerate", { params: { path: { id } } })),
    onSuccess: invalidate,
  });
}

export function useShare(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (enabled: boolean) =>
      call(client.PUT("/meetings/{id}/share", { params: { path: { id } }, body: { enabled } })),
    onSuccess: (meeting) => {
      queryClient.setQueryData(keys.meeting(scopeOf({ kind: "owner", id })), viewOf(meeting));
    },
  });
}

export function useUpdateSegment(id: number) {
  const queryClient = useQueryClient();
  const invalidate = useInvalidateMeeting(id);
  return useMutation({
    mutationFn: (input: { segmentId: number; text?: string; speakerId?: number }) =>
      call(
        client.PATCH("/meetings/{id}/segments/{segmentId}", {
          params: { path: { id, segmentId: input.segmentId } },
          body: {
            ...(input.text === undefined ? {} : { text: input.text }),
            ...(input.speakerId === undefined ? {} : { speaker_id: input.speakerId }),
          },
        }),
      ),
    onSuccess: (segment) => {
      queryClient.setQueryData<Segment[]>(partKey({ kind: "owner", id }, "transcript"), (current) =>
        current?.map((entry) => (entry.id === segment.id ? segment : entry)),
      );
      void invalidate();
    },
  });
}

export function useSpeakerActions(id: number) {
  const invalidate = useInvalidateMeeting(id);
  const path = (speakerId: number) => ({ id, speakerId });
  const rename = useMutation({
    mutationFn: (input: { speakerId: number; name: string | null }) =>
      call(
        client.PATCH("/meetings/{id}/speakers/{speakerId}", {
          params: { path: path(input.speakerId) },
          body: { name: input.name },
        }),
      ),
    onSuccess: invalidate,
  });
  const accept = useMutation({
    mutationFn: (input: { speakerId: number; suggestionId: number }) =>
      call(
        client.POST("/meetings/{id}/speakers/{speakerId}/suggestions/{suggestionId}/accept", {
          params: { path: { ...path(input.speakerId), suggestionId: input.suggestionId } },
        }),
      ),
    onSuccess: invalidate,
  });
  const dismiss = useMutation({
    mutationFn: (input: { speakerId: number; suggestionId: number }) =>
      call(
        client.DELETE("/meetings/{id}/speakers/{speakerId}/suggestions/{suggestionId}", {
          params: { path: { ...path(input.speakerId), suggestionId: input.suggestionId } },
        }),
      ),
    onSuccess: invalidate,
  });
  const create = useMutation({
    mutationFn: () => call(client.POST("/meetings/{id}/speakers", { params: { path: { id } } })),
    onSuccess: invalidate,
  });
  return { rename, accept, dismiss, create };
}
