import { Camera, Mic, Monitor, Square } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Mark } from "@/components/Logo.tsx";
import { type RecordKind, supportsRecording } from "@/features/record/record.model.ts";
import { useRecorder } from "@/features/record/useRecorder.ts";
import { useUploads } from "@/features/upload/Uploads.tsx";
import { useLimits } from "@/features/upload/upload.api.ts";
import { formatBytes, formatClock, formatDuration } from "@/lib/time.model.ts";

const options: Array<{ kind: RecordKind; title: string; text: string; Icon: typeof Monitor }> = [
  {
    kind: "screen",
    title: "Pantalla",
    text: "Una ventana o toda la pantalla, con el audio de la reunión y tu micrófono.",
    Icon: Monitor,
  },
  {
    kind: "camera",
    title: "Cámara",
    text: "Tu cámara y tu micrófono, para una conversación frente a frente.",
    Icon: Camera,
  },
];

function Preview({ stream }: { stream: MediaStream | null }) {
  const video = useRef<HTMLVideoElement>(null);
  useEffect(() => {
    if (video.current !== null) {
      video.current.srcObject = stream;
    }
  }, [stream]);
  return (
    <video ref={video} className="record-video" autoPlay muted playsInline aria-label="Vista previa de la grabación" />
  );
}

function Meter({ level }: { level: number }) {
  const bars = 18;
  const active = Math.round(level * bars);
  return (
    <div
      className="meter"
      role="meter"
      aria-label="Nivel del micrófono"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(level * 100)}
    >
      {Array.from({ length: bars }, (_, index) => (
        <span
          key={`bar-${index}`}
          data-on={index < active || undefined}
          style={{ "--height": `${30 + ((index * 37) % 70)}%` } as React.CSSProperties}
        />
      ))}
    </div>
  );
}

export function Record() {
  const navigate = useNavigate();
  const limits = useLimits();
  const uploads = useUploads();
  const [uploadId, setUploadId] = useState<number | null>(null);
  const support = supportsRecording();
  const recorder = useRecorder({
    maxDurationMs: limits.data?.recording.max_duration_ms,
    onFinish: (file, kind) => {
      const [id] = uploads.send([file], kind);
      setUploadId(id ?? null);
    },
  });
  const upload = uploads.items.find((item) => item.id === uploadId);
  const recording = recorder.phase === "recording";
  const maxText = limits.data === undefined ? undefined : formatDuration(limits.data.recording.max_duration_ms);

  useEffect(() => {
    if (upload?.state === "done" && upload.meetingId !== undefined) {
      uploads.dismiss(upload.id);
      navigate(`/m/${upload.meetingId}`);
    }
  }, [upload, uploads, navigate]);

  return (
    <div className="page record-page">
      <header className="page-head">
        <div>
          <h1 className="page-title">Grabar</h1>
          <p className="page-lead">
            Graba tu pantalla o tu cámara. Al detener, la grabación se sube sola y empieza a procesarse.
            {maxText === undefined ? "" : ` Hasta ${maxText}.`}
          </p>
        </div>
      </header>
      <div className="record-layout" data-recording={recording || undefined}>
        <div className="record-stage">
          {recording ? (
            <Preview stream={recorder.stream} />
          ) : (
            <div className="record-idle">
              <Mark size={56} />
              <p className="record-idle-title">
                {upload === undefined ? "Elige qué quieres grabar" : "Subiendo tu grabación"}
              </p>
              <p className="record-idle-text">
                {upload === undefined
                  ? "La vista previa aparece aquí mientras grabas."
                  : "No cierres esta página hasta que termine."}
              </p>
            </div>
          )}
          {recording ? (
            <div className="record-badge" role="status">
              <span className="rec-dot" aria-hidden="true" />
              <span className="time">{formatClock(recorder.elapsedMs)}</span>
            </div>
          ) : null}
        </div>
        <aside className="record-side" aria-label="Controles de grabación">
          {recording ? (
            <>
              <div className="record-live">
                <p className="eyebrow">Grabando {recorder.kind === "screen" ? "la pantalla" : "la cámara"}</p>
                <p className="record-clock time">{formatClock(recorder.elapsedMs)}</p>
                <div className="record-mic">
                  <Mic size={16} aria-hidden="true" />
                  <Meter level={recorder.level} />
                </div>
              </div>
              <Button variant="primary" className="record-stop" onClick={recorder.stop}>
                <Square size={16} fill="currentColor" aria-hidden="true" />
                Detener y subir
              </Button>
            </>
          ) : (
            <>
              {!support.recorder ? (
                <p className="record-warning" role="alert">
                  Este navegador no puede grabar. Prueba con una versión reciente de Chrome, Edge o Firefox, o sube un
                  archivo desde la biblioteca.
                </p>
              ) : null}
              <ul className="record-options">
                {options.map(({ kind, title, text, Icon }) => {
                  const available = support[kind];
                  return (
                    <li key={kind}>
                      <button
                        type="button"
                        className="record-option"
                        disabled={
                          !available ||
                          recorder.phase === "requesting" ||
                          (upload !== undefined && upload.state === "sending")
                        }
                        onClick={() => void recorder.start(kind)}
                      >
                        <span className="record-option-icon">
                          <Icon size={26} aria-hidden="true" />
                        </span>
                        <span className="record-option-copy">
                          <span className="record-option-title">{title}</span>
                          <span className="record-option-text">
                            {available ? text : "Este navegador no permite grabarla."}
                          </span>
                        </span>
                      </button>
                    </li>
                  );
                })}
              </ul>
              {recorder.error === undefined ? null : (
                <p className="record-warning" role="alert">
                  {recorder.error}
                </p>
              )}
              {upload === undefined ? null : (
                <div className="record-upload" role="status" aria-live="polite">
                  <div
                    className="upload-bar"
                    role="progressbar"
                    aria-label="Subiendo la grabación"
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={Math.round(upload.progress * 100)}
                  >
                    <span style={{ width: `${Math.round(upload.progress * 100)}%` }} />
                  </div>
                  <p className="upload-status">
                    {upload.state === "sending"
                      ? `Subiendo ${upload.name}… ${Math.round(upload.progress * 100)} %`
                      : null}
                    {upload.state === "failed" ? upload.error : null}
                  </p>
                  {upload.state === "sending" ? (
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        uploads.cancel(upload.id);
                        setUploadId(null);
                      }}
                    >
                      Cancelar la subida
                    </Button>
                  ) : (
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        uploads.dismiss(upload.id);
                        setUploadId(null);
                      }}
                    >
                      Cerrar
                    </Button>
                  )}
                </div>
              )}
            </>
          )}
          {recording || limits.data === undefined ? null : (
            <section className="record-notes" aria-label="Antes de empezar">
              <h2 className="section-title">Antes de empezar</h2>
              <ul>
                <li>El navegador te pedirá permiso para el micrófono y, si eliges pantalla, para compartirla.</li>
                <li>
                  Puedes grabar hasta {formatDuration(limits.data.recording.max_duration_ms)} y{" "}
                  {formatBytes(limits.data.recording.max_bytes)}.
                </li>
                <li>Al detener, la grabación se sube sola y te llevamos a la reunión mientras se procesa.</li>
              </ul>
            </section>
          )}
        </aside>
      </div>
    </div>
  );
}
