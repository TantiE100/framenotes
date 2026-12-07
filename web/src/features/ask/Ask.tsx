import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { useSearchParams } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Conversation } from "@/features/ask/Conversation.tsx";
import { Sources } from "@/features/ask/Sources.tsx";
import { useAsk } from "@/features/ask/useAsk.ts";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";

export function Ask() {
  const [params] = useSearchParams();
  const conversation = useAsk("/ask");
  const suggestions = useQuery({
    queryKey: keys.askSuggestions,
    queryFn: async () => (await call(client.GET("/ask/suggestions"))).items,
  });
  const initial = params.get("q") ?? undefined;
  return (
    <div className="page ask-page">
      <header className="page-head">
        <div>
          <h1 className="page-title">Preguntar</h1>
          <p className="page-lead">
            Pregunta sobre todas tus reuniones. Cada respuesta cita el momento exacto de donde sale.
          </p>
        </div>
        {conversation.turns.length > 0 ? (
          <Button variant="secondary" onClick={conversation.reset}>
            <Plus size={16} aria-hidden="true" />
            Nueva conversación
          </Button>
        ) : null}
      </header>
      <Conversation
        className="ask-conversation"
        conversation={conversation}
        suggestions={suggestions.data ?? []}
        placeholder="¿Qué quedó pendiente con Martín?"
        intro={
          <div className="intro-copy">
            <h2 className="intro-title">¿Qué quieres recordar?</h2>
            <p className="intro-text">
              Las respuestas se arman con lo dicho y lo que se mostró en pantalla en tus reuniones, y cada dato trae su
              fuente.
            </p>
          </div>
        }
        {...(initial === undefined ? {} : { initial })}
      />
      <Sources />
    </div>
  );
}
