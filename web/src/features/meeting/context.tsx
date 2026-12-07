import { createContext, useContext } from "react";
import type { ViewMeeting } from "@/features/meeting/meeting.api.ts";
import type { MeetingSource } from "@/features/meeting/source.model.ts";
import type { MeetingCan, SpeakerDetail } from "@/lib/types.ts";

export type MeetingContextValue = {
  source: MeetingSource;
  meeting: ViewMeeting;
  speakers: SpeakerDetail[];
  can: MeetingCan | null;
  seek: (ms: number, options?: { play?: boolean }) => void;
};

export const MeetingContext = createContext<MeetingContextValue | null>(null);

export function useMeetingContext(): MeetingContextValue {
  const value = useContext(MeetingContext);
  if (value === null) {
    throw new Error("useMeetingContext needs MeetingContext");
  }
  return value;
}

export function speakerOf(speakers: SpeakerDetail[], id: number): SpeakerDetail | undefined {
  return speakers.find((speaker) => speaker.id === id);
}
