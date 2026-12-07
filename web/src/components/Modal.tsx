import {
  Dialog,
  DialogBackdrop,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@ui-sdk/react/dialog";
import { X } from "lucide-react";
import type { ReactNode } from "react";

type Props = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  size?: "sm" | "md" | "lg";
  children: ReactNode;
};

export function Modal({ open, onOpenChange, title, description, size = "md", children }: Props) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogBackdrop className="backdrop" />
      <DialogContent className="modal" data-size={size}>
        <header className="modal-head">
          <DialogTitle className="modal-title">{title}</DialogTitle>
          {description === undefined ? null : (
            <DialogDescription className="modal-description">{description}</DialogDescription>
          )}
        </header>
        <div className="modal-body">{children}</div>
        <DialogClose className="modal-close" aria-label="Cerrar">
          <X size={18} />
        </DialogClose>
      </DialogContent>
    </Dialog>
  );
}
