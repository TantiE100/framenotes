import { Popover, PopoverContent, PopoverTrigger } from "@ui-sdk/react/popover";
import { Check, Copy, Link2 } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/Button.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useShare } from "@/features/editor/editor.api.ts";
import { messageOf } from "@/lib/errors.ts";
import type { Presentation } from "@/lib/types.ts";

export function shareUrl(token: string): string {
  return `${window.location.origin}/s/${token}`;
}

export function Share({ presentation }: { presentation: Presentation }) {
  const share = useShare(presentation.id);
  const [copied, setCopied] = useState(false);
  const enabled = presentation.share.enabled && presentation.share.token !== null;
  const link = presentation.share.token === null ? "" : shareUrl(presentation.share.token);
  return (
    <Popover>
      <PopoverTrigger className="button" data-variant="secondary" data-size="md">
        <Link2 size={16} aria-hidden="true" />
        <span className="bar-label">Compartir</span>
      </PopoverTrigger>
      <PopoverContent align="end" className="share-pop">
        <h2 className="pop-title">Enlace de solo lectura</h2>
        <p className="pop-text">
          {enabled
            ? "Cualquiera con el enlace puede ver la presentación, sin editarla ni ver tus notas."
            : "Crea un enlace para que otros la vean sin iniciar sesión."}
        </p>
        {enabled ? (
          <div className="share-row">
            <input
              className="input"
              readOnly
              aria-label="Enlace para compartir"
              value={link}
              onFocus={(event) => event.target.select()}
            />
            <Button
              size="icon"
              aria-label="Copiar enlace"
              onClick={async () => {
                await navigator.clipboard.writeText(link);
                setCopied(true);
                window.setTimeout(() => setCopied(false), 1800);
              }}
            >
              {copied ? <Check size={16} /> : <Copy size={16} />}
            </Button>
          </div>
        ) : null}
        <Button
          variant={enabled ? "ghost" : "primary"}
          data-pending={share.isPending || undefined}
          onClick={() =>
            share.mutate(!enabled, {
              onError: (error) => notify.error("No se pudo cambiar el enlace", messageOf(error)),
            })
          }
        >
          {enabled ? "Dejar de compartir" : "Crear enlace"}
        </Button>
      </PopoverContent>
    </Popover>
  );
}
