import { Field as Base, FieldDescription, FieldError, FieldLabel } from "@ui-sdk/react/field";
import { Input } from "@ui-sdk/react/input";
import { Textarea } from "@ui-sdk/react/textarea";
import type { ComponentProps, ReactNode } from "react";

type InputProps = Omit<ComponentProps<typeof Input>, "className" | "onChange" | "onBlur"> & {
  onBlur?: () => void;
};

type Props = {
  label: string;
  error?: string | undefined;
  hint?: ReactNode;
  hideLabel?: boolean;
  multiline?: boolean;
  className?: string;
  name?: string;
} & InputProps;

export function TextField({ label, error, hint, hideLabel, multiline, className, name, ...control }: Props) {
  const message = error === undefined || error === "" ? undefined : error;
  return (
    <Base name={name} invalid={message === undefined ? undefined : true} className={className ?? "field"}>
      <FieldLabel className={hideLabel ? "sr-only" : "field-label"}>{label}</FieldLabel>
      {multiline ? (
        <Textarea {...(control as ComponentProps<typeof Textarea>)} className="input" />
      ) : (
        <Input {...control} className="input" />
      )}
      {hint !== undefined && message === undefined ? (
        <FieldDescription className="field-hint">{hint}</FieldDescription>
      ) : null}
      {message === undefined ? null : (
        <FieldError match className="field-error">
          {message}
        </FieldError>
      )}
    </Base>
  );
}
