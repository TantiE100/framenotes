import { useQuery } from "@tanstack/react-query";
import { ArrowRight, MessageSquare } from "lucide-react";
import { type FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Empty } from "@/components/States.tsx";
import { TaskItem } from "@/features/tasks/TaskItem.tsx";
import { GhostTasks } from "@/features/tasks/Tasks.tsx";
import { useTasks } from "@/features/tasks/tasks.api.ts";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";

const visibleTasks = 5;

export function TasksPanel() {
  const tasks = useTasks({ status: "open" });
  const items = tasks.data ?? [];
  return (
    <section className="side-panel" aria-label="Pendientes abiertos">
      <header className="side-head">
        <h2 className="section-title">
          Pendientes abiertos <span className="section-count">{items.length}</span>
        </h2>
        <Link to="/tasks" className="side-link">
          Ver todos
          <ArrowRight size={14} aria-hidden="true" />
        </Link>
      </header>
      {tasks.isPending ? (
        <div className="side-skeleton">
          {[0, 1, 2].map((row) => (
            <Skeleton key={row} height={44} />
          ))}
        </div>
      ) : null}
      {tasks.isSuccess && items.length === 0 ? (
        <Empty
          compact
          title="Sin pendientes abiertos"
          text="Las tareas que se mencionen en tus reuniones aparecerán aquí."
          sample={<GhostTasks />}
        />
      ) : null}
      {items.length > 0 ? (
        <ul className="task-list">
          {items.slice(0, visibleTasks).map((task, index) => (
            <TaskItem key={task.id} task={task} compact index={index} />
          ))}
        </ul>
      ) : null}
    </section>
  );
}

export function AskPanel() {
  const navigate = useNavigate();
  const [question, setQuestion] = useState("");
  const suggestions = useQuery({
    queryKey: keys.askSuggestions,
    queryFn: async () => (await call(client.GET("/ask/suggestions"))).items,
  });
  const submit = (event: FormEvent) => {
    event.preventDefault();
    const text = question.trim();
    if (text !== "") {
      navigate(`/ask?q=${encodeURIComponent(text)}`);
    }
  };
  return (
    <section className="side-panel" aria-label="Preguntar">
      <header className="side-head">
        <h2 className="section-title">Pregunta a tu biblioteca</h2>
      </header>
      <form className="ask-mini" onSubmit={submit}>
        <MessageSquare size={18} aria-hidden="true" />
        <input
          className="ask-mini-input"
          value={question}
          onChange={(event) => setQuestion(event.target.value)}
          placeholder="¿Qué quedó pendiente con Martín?"
          aria-label="Pregunta para tu biblioteca"
        />
        <Button type="submit" variant="primary" size="sm" disabled={question.trim() === ""}>
          Preguntar
        </Button>
      </form>
      {suggestions.data !== undefined && suggestions.data.length > 0 ? (
        <ul className="ask-suggestions">
          {suggestions.data.map((text) => (
            <li key={text}>
              <Link to={`/ask?q=${encodeURIComponent(text)}`} className="ask-suggestion">
                <span>{text}</span>
                <ArrowRight size={14} aria-hidden="true" />
              </Link>
            </li>
          ))}
        </ul>
      ) : (
        <p className="side-note">Cuando tus reuniones tengan notas, aquí verás preguntas para empezar.</p>
      )}
    </section>
  );
}
