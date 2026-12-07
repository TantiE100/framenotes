import { Toast, ToastAction, ToastClose, ToastDescription, ToastRegion, ToastTitle, toast } from "@ui-sdk/react/toast";
import { X } from "lucide-react";

export const notify = {
  success: (title: string, description?: string) =>
    toast.success(title, description === undefined ? {} : { description }),
  error: (title: string, description?: string) => toast.error(title, description === undefined ? {} : { description }),
  info: (title: string, options?: Parameters<typeof toast>[1]) => toast(title, options),
};

export function Toaster() {
  return (
    <ToastRegion className="toasts" aria-label="Avisos">
      {() => (
        <Toast className="toast">
          <div className="toast-text">
            <ToastTitle className="toast-title" />
            <ToastDescription className="toast-description" />
          </div>
          <ToastAction className="toast-action" />
          <ToastClose className="toast-close" aria-label="Cerrar aviso">
            <X size={16} />
          </ToastClose>
        </Toast>
      )}
    </ToastRegion>
  );
}
