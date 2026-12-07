import { ArrowUp, RotateCw, Square } from "lucide-react";
import { type FormEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { AiMark } from "@/components/AiMark.tsx";
import { Button } from "@/components/Button.tsx";
import { Thumb } from "@/components/Thumb.tsx";
import { TimeChip } from "@/components/TimeChip.tsx";
import { type Block, type Inline, parseAnswer, questionError, type Turn } from "@/features/ask/ask.model.ts";
import type { Conversation as State } from "@/features/ask/useAsk.ts";
import { meetingLink, urls } from "@/features/meeting/source.model.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { AskCitation } from "@/lib/types.ts";

type Props = {
  conversation: State;
  suggestions: string[];
  placeholder: string;
  intro: ReactNode;
  onOpen?: (citation: AskCitation) => void;
  initial?: string;
  className?: string;
};

function InlineView({
  parts,
  citations,
  onCite,
}: {
  parts: Inline[];
  citations: AskCitation[];
  onCite: (index: number) => void;
}) {
  return (
    <>
      {parts.map((part, index) => {
        if (part.kind === "cite") {
          return (
            <button
              key={`${index}-cite`}
              type="button"
              className="cite"
              aria-label={`Ver la cita ${part.index + 1}: ${citations[part.index]?.meeting_title ?? ""}`}
              onClick={() => onCite(part.index)}
            >
              {part.index + 1}
            </button>
          );
        }
        const text = part.bold ? <strong>{part.text}</strong> : part.italic ? <em>{part.text}</em> : part.text;
        return <span key={`${index}-text`}>{text}</span>;
      })}
    </>
  );
}

function BlockView({
  block,
  citations,
  onCite,
}: {
  block: Block;
  citations: AskCitation[];
  onCite: (index: number) => void;
}) {
  if (block.kind === "paragraph") {
    return (
      <p>
        <InlineView parts={block.content} citations={citations} onCite={onCite} />
      </p>
    );
  }
  const Tag = block.ordered ? "ol" : "ul";
  return (
    <Tag>
      {block.items.map((item, index) => (
        <li key={`${index}-item`}>
          <InlineView parts={item} citations={citations} onCite={onCite} />
        </li>
      ))}
    </Tag>
  );
}

function Card({
  citation,
  index,
  onOpen,
}: {
  citation: AskCitation;
  index: number;
  onOpen: ((citation: AskCitation) => void) | undefined;
}) {
  const content = (
    <>
      <Thumb
        className="citation-thumb"
        src={
          citation.scene_id === null
            ? urls.poster({ kind: "owner", id: citation.meeting_id })
            : urls.sceneThumbnail({ kind: "owner", id: citation.meeting_id }, citation.scene_id)
        }
      >
        <span className="citation-index">{index + 1}</span>
      </Thumb>
      <span className="citation-body">
        <span className="citation-title">{citation.meeting_title}</span>
        <TimeChip ms={citation.at_ms} />
      </span>
    </>
  );
  if (onOpen !== undefined) {
    return (
      <button type="button" className="citation" id={`citation-${index}`} onClick={() => onOpen(citation)}>
        {content}
      </button>
    );
  }
  return (
    <Link className="citation" id={`citation-${index}`} to={meetingLink(citation.meeting_id, citation.at_ms)}>
      {content}
    </Link>
  );
}

function Answer({ turn, onOpen, onResend }: { turn: Turn; onOpen: Props["onOpen"]; onResend: () => void }) {
  const blocks = parseAnswer(turn.content, turn.citations);
  const focusCard = (index: number) => {
    const card = document.getElementById(`citation-${index}`);
    card?.focus();
    card?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  };
  return (
    <article className="answer" aria-busy={turn.state === "streaming"}>
      <header className="answer-head">
        <AiMark label="Respuesta generada por IA" />
        <span className="eyebrow">Respuesta</span>
      </header>
      {blocks.length === 0 && turn.state === "streaming" ? (
        <p className="answer-wait" role="status">
          <span className="dots" aria-hidden="true" />
          Buscando en las reuniones
        </p>
      ) : (
        <div className="answer-text" data-streaming={turn.state === "streaming" || undefined}>
          {blocks.map((block, index) => (
            <BlockView key={`${index}-block`} block={block} citations={turn.citations} onCite={focusCard} />
          ))}
        </div>
      )}
      {turn.citations.length > 0 ? (
        <ul className="citations" aria-label="Fuentes">
          {turn.citations.map((citation, index) => (
            <li key={citation.marker}>
              <Card citation={citation} index={index} onOpen={onOpen} />
            </li>
          ))}
        </ul>
      ) : null}
      {turn.state === "error" ? (
        <div className="answer-error" role="alert">
          <p>{turn.error}</p>
          <Button size="sm" onClick={onResend}>
            <RotateCw size={14} aria-hidden="true" />
            Reenviar
          </Button>
        </div>
      ) : null}
    </article>
  );
}

export function Conversation({ conversation, suggestions, placeholder, intro, onOpen, initial, className }: Props) {
  const [text, setText] = useState("");
  const [error, setError] = useState<string | undefined>();
  const end = useRef<HTMLDivElement>(null);
  const { turns, busy, full } = conversation;
  const last = turns.at(-1);

  const controls = useRef(conversation);
  controls.current = conversation;

  useEffect(() => {
    if (initial !== undefined && initial.trim() !== "") {
      controls.current.send(initial);
    }
    return () => controls.current.reset();
  }, [initial]);

  useEffect(() => {
    if (last !== undefined && last.state === "streaming") {
      end.current?.scrollIntoView({ block: "end", behavior: "auto" });
    }
  }, [last]);

  useEffect(() => {
    if (turns.length > 0) {
      end.current?.scrollIntoView({
        block: "end",
        behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth",
      });
    }
  }, [turns.length]);

  const submit = (event?: FormEvent) => {
    event?.preventDefault();
    const failure = questionError(text);
    if (failure !== undefined) {
      setError(failure);
      return;
    }
    conversation.send(text);
    setText("");
    setError(undefined);
  };

  return (
    <div className={["conversation", className].filter(Boolean).join(" ")} data-empty={turns.length === 0 || undefined}>
      <div className="conversation-scroll scroll-thin">
        {turns.length === 0 ? (
          <div className="conversation-intro">
            {intro}
            {suggestions.length > 0 ? (
              <ul className="suggestion-list" aria-label="Preguntas sugeridas">
                {suggestions.map((suggestion) => (
                  <li key={suggestion}>
                    <button type="button" className="suggestion-chip" onClick={() => conversation.send(suggestion)}>
                      {suggestion}
                    </button>
                  </li>
                ))}
              </ul>
            ) : null}
          </div>
        ) : (
          <div className="turns">
            {turns.map((turn) =>
              turn.role === "user" ? (
                <p className="question" key={turn.id}>
                  {turn.content}
                </p>
              ) : (
                <Answer key={turn.id} turn={turn} onOpen={onOpen} onResend={conversation.resend} />
              ),
            )}
          </div>
        )}
        <div ref={end} />
      </div>
      <form className="composer" onSubmit={submit} noValidate>
        {full ? (
          <p className="composer-note" role="status">
            La conversación llegó a su límite.{" "}
            <button type="button" className="link-button" onClick={conversation.reset}>
              Empezar una nueva
            </button>
          </p>
        ) : (
          <>
            <textarea
              className="composer-input"
              value={text}
              rows={1}
              maxLength={limits.ChatMessage.content.maxLength}
              placeholder={placeholder}
              aria-label="Tu pregunta"
              aria-invalid={error !== undefined || undefined}
              onChange={(event) => {
                setText(event.target.value);
                setError(undefined);
              }}
              onKeyDown={(event) => {
                if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) {
                  event.preventDefault();
                  if (!busy) submit();
                }
              }}
            />
            {busy ? (
              <Button
                type="button"
                variant="secondary"
                size="icon"
                aria-label="Detener la respuesta"
                onClick={conversation.stop}
              >
                <Square size={14} fill="currentColor" />
              </Button>
            ) : (
              <Button
                type="submit"
                variant="primary"
                size="icon"
                aria-label="Enviar la pregunta"
                disabled={text.trim() === ""}
              >
                <ArrowUp size={18} />
              </Button>
            )}
          </>
        )}
        {error === undefined ? null : (
          <p className="field-error composer-error" role="alert">
            {error}
          </p>
        )}
      </form>
    </div>
  );
}
