import { Button as Base } from "@ui-sdk/react/button";
import type { ComponentProps } from "react";

type Variant = "primary" | "secondary" | "ghost" | "danger";

type Props = Omit<ComponentProps<typeof Base>, "className"> & {
  variant?: Variant;
  size?: "md" | "sm" | "icon";
  className?: string;
};

export function Button({ variant = "secondary", size = "md", className, ...props }: Props) {
  const classes = ["button", className].filter(Boolean).join(" ");
  return <Base {...props} className={classes} data-variant={variant} data-size={size} />;
}
