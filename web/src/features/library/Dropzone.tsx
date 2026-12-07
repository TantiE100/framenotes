import { Upload, Video } from "lucide-react";
import { useEffect, useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/Button.tsx";
import { useUploads } from "@/features/upload/Uploads.tsx";
import { useLimits } from "@/features/upload/upload.api.ts";
import { limitsSummary } from "@/features/upload/upload.model.ts";

export function useFileDrag(onFiles: (files: File[]) => void) {
  const [dragging, setDragging] = useState(false);
  useEffect(() => {
    let depth = 0;
    const hasFiles = (event: DragEvent) => Array.from(event.dataTransfer?.types ?? []).includes("Files");
    const enter = (event: DragEvent) => {
      if (hasFiles(event)) {
        depth += 1;
        setDragging(true);
      }
    };
    const leave = (event: DragEvent) => {
      if (hasFiles(event)) {
        depth = Math.max(0, depth - 1);
        if (depth === 0) {
          setDragging(false);
        }
      }
    };
    const over = (event: DragEvent) => {
      if (hasFiles(event)) {
        event.preventDefault();
      }
    };
    const drop = (event: DragEvent) => {
      if (!hasFiles(event)) {
        return;
      }
      event.preventDefault();
      depth = 0;
      setDragging(false);
      onFiles(Array.from(event.dataTransfer?.files ?? []));
    };
    window.addEventListener("dragenter", enter);
    window.addEventListener("dragleave", leave);
    window.addEventListener("dragover", over);
    window.addEventListener("drop", drop);
    return () => {
      window.removeEventListener("dragenter", enter);
      window.removeEventListener("dragleave", leave);
      window.removeEventListener("dragover", over);
      window.removeEventListener("drop", drop);
    };
  }, [onFiles]);
  return dragging;
}

export function DropOverlay() {
  return (
    <div className="drop-overlay" role="presentation">
      <div className="drop-overlay-card">
        <Upload size={28} aria-hidden="true" />
        <p>Suelta la grabación para subirla</p>
      </div>
    </div>
  );
}

export function Dropzone({ first }: { first?: boolean }) {
  const uploads = useUploads();
  const limits = useLimits();
  return (
    <section className="dropzone" data-first={first || undefined} aria-label="Nueva reunión">
      <div className="dropzone-copy">
        <h2 className="dropzone-title">{first ? "Sube o graba tu primera reunión" : "Agrega otra reunión"}</h2>
        <p className="dropzone-text">
          Suelta un archivo en cualquier parte de esta pantalla, elígelo desde tu equipo o graba la pantalla o la cámara
          desde el navegador.
        </p>
        <div className="dropzone-actions">
          <Button variant="primary" onClick={uploads.pick}>
            <Upload size={16} aria-hidden="true" />
            Subir una grabación
          </Button>
          <Button render={<Link to="/record" />}>
            <Video size={16} aria-hidden="true" />
            Grabar ahora
          </Button>
        </div>
        {limits.data === undefined ? null : <p className="dropzone-limits">{limitsSummary(limits.data.recording)}</p>}
      </div>
      {first ? (
        <ul className="ghost-rows" aria-hidden="true">
          {[0, 1, 2].map((row) => (
            <li className="ghost-row" key={row}>
              <span className="ghost-thumb" />
              <span className="ghost-lines">
                <span />
                <span />
              </span>
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  );
}
