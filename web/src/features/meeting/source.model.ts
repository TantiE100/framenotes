import { apiPrefix } from "@/lib/api.ts";

export type MeetingSource = { kind: "owner"; id: number } | { kind: "shared"; token: string };

export function scopeOf(source: MeetingSource): string {
  return source.kind === "owner" ? `m${source.id}` : `s${source.token}`;
}

function base(source: MeetingSource): string {
  return source.kind === "owner"
    ? `${apiPrefix}/meetings/${source.id}`
    : `${apiPrefix}/shared/meetings/${encodeURIComponent(source.token)}`;
}

export const urls = {
  media: (source: MeetingSource) => `${base(source)}/media`,
  poster: (source: MeetingSource) => `${base(source)}/poster`,
  subtitles: (source: MeetingSource) => `${base(source)}/subtitles`,
  sceneImage: (source: MeetingSource, sceneId: number) => `${base(source)}/scenes/${sceneId}/image`,
  sceneThumbnail: (source: MeetingSource, sceneId: number) => `${base(source)}/scenes/${sceneId}/thumbnail`,
  clipVideo: (meetingId: number, clipId: number, download = false) =>
    `${apiPrefix}/meetings/${meetingId}/clips/${clipId}/video${download ? "?download=true" : ""}`,
  sharedClipVideo: (token: string, download = false) =>
    `${apiPrefix}/shared/clips/${encodeURIComponent(token)}/video${download ? "?download=true" : ""}`,
};

export function meetingLink(id: number, at?: number): string {
  return at === undefined ? `/m/${id}` : `/m/${id}?t=${Math.max(0, Math.round(at))}`;
}
