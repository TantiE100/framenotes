import { Checkbox, CheckboxIndicator } from "@ui-sdk/react/checkbox";
import { Ban, Check, CircleCheck, TrendingUp } from "lucide-react";
import { Link } from "react-router";
import { TimeChip } from "@/components/TimeChip.tsx";
import { notify } from "@/components/Toaster.tsx";
import { meetingLink } from "@/features/meeting/source.model.ts";
import { useToggleTask } from "@/features/tasks/tasks.api.ts";
import { followUpLabels } from "@/features/tasks/tasks.model.ts";
import { messageOf } from "@/lib/errors.ts";
import { colorOfKey } from "@/lib/speakers.model.ts";
import { formatDue } from "@/lib/time.model.ts";
import type { FollowUp, Task } from "@/lib/types.ts";

type Props = {
  task: Task;
  showMeeting?: boolean;
  onSeek?: (ms: number) => void;
  compact?: boolean;
  speakerSlot?: React.ReactNode;
  index?: number;
};

const followIcons = { progressed: TrendingUp, done: CircleCheck, blocked: Ban } as const;

export function FollowUpLine({ followUp }: { followUp: FollowUp }) {
  const Icon = followIcons[followUp.status];
  return (
    <li className="followup" data-status={followUp.status}>
      <span className="followup-status">
        <Icon size={14} aria-hidden="true" />
        {followUpLabels[followUp.status]}
      </span>
      <q className="followup-quote">{followUp.quote}</q>
      <Link className="followup-source" to={meetingLink(followUp.meeting.id, followUp.at_ms)}>
        {followUp.meeting.title}
        <TimeChip ms={followUp.at_ms} />
      </Link>
    </li>
  );
}

export function TaskItem({ task, showMeeting = true, onSeek, compact, speakerSlot, index = 0 }: Props) {
  const toggle = useToggleTask();
  const checked = toggle.isPending ? !task.done : task.done;
  const color = task.owner === null ? undefined : colorOfKey(task.owner.key);
  const hasDoneFollowUp = !task.done && task.follow_ups.some((entry) => entry.status === "done");
  return (
    <li
      className="task"
      data-done={checked || undefined}
      data-compact={compact || undefined}
      style={{ "--index": index } as React.CSSProperties}
    >
      <Checkbox
        className="check"
        checked={checked}
        aria-label={`Marcar como hecha: ${task.text}`}
        onCheckedChange={(next) => {
          toggle.mutate(
            { id: task.id, done: next === true },
            { onError: (error) => notify.error("No pudimos cambiar la tarea", messageOf(error)) },
          );
        }}
      >
        <CheckboxIndicator className="check-mark">
          <Check size={14} strokeWidth={2.5} aria-hidden="true" />
        </CheckboxIndicator>
      </Checkbox>
      <div className="task-body">
        <p className="task-text">{task.text}</p>
        <p className="task-meta">
          {speakerSlot === undefined && color !== undefined && task.owner !== null ? (
            <span className="task-owner" style={{ color: `color-mix(in srgb, ${color} 78%, black)` }}>
              {task.owner.label}
            </span>
          ) : (
            speakerSlot
          )}
          {task.due_on !== null || task.due_text !== null ? (
            <span className="task-due">
              {task.due_text ?? ""}
              {task.due_on !== null ? ` · ${formatDue(task.due_on)}` : ""}
            </span>
          ) : null}
          {showMeeting ? (
            <Link className="task-source" to={meetingLink(task.meeting.id, task.at_ms)}>
              {task.meeting.title}
            </Link>
          ) : null}
          <TimeChip
            ms={task.at_ms}
            {...(onSeek === undefined ? { to: meetingLink(task.meeting.id, task.at_ms) } : { onSeek })}
          />
        </p>
        {task.follow_ups.length > 0 ? (
          <ul className="followups">
            {task.follow_ups.map((entry) => (
              <FollowUpLine key={entry.id} followUp={entry} />
            ))}
          </ul>
        ) : null}
        {hasDoneFollowUp ? (
          <p className="task-hint">Se informó como terminada; sigue abierta hasta que la marques.</p>
        ) : null}
      </div>
    </li>
  );
}
