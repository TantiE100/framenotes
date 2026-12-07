import { Tooltip, TooltipContent, TooltipTrigger } from "@ui-sdk/react/tooltip";
import type { ReactElement } from "react";

type Child = ReactElement<Record<string, unknown>>;

type Props = { label: string; children: Child; side?: "top" | "bottom" | "left" | "right" };

export function Tip({ label, children, side = "top" }: Props) {
  return (
    <Tooltip delay={400}>
      <TooltipTrigger render={children} />
      <TooltipContent side={side} sideOffset={6} className="tooltip">
        {label}
      </TooltipContent>
    </Tooltip>
  );
}
