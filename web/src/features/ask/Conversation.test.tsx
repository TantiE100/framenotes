import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { Conversation } from "@/features/ask/Conversation.tsx";
import { useAsk } from "@/features/ask/useAsk.ts";
import { renderRoute } from "@/test/render.tsx";

function Harness() {
  const conversation = useAsk("/ask");
  return (
    <Conversation
      conversation={conversation}
      suggestions={["¿Qué cifra de ventas se mostró?"]}
      placeholder="Pregunta"
      intro={<p>Introducción</p>}
    />
  );
}

describe("Conversation", () => {
  it("streams the answer and shows its citations as cards", async () => {
    renderRoute(<Harness />, "/ask");
    await userEvent.click(screen.getByRole("button", { name: "¿Qué cifra de ventas se mostró?" }));
    expect(await screen.findByText(/las ventas crecieron un 12/, undefined, { timeout: 8000 })).toBeInTheDocument();
    const sources = await screen.findByRole("list", { name: "Fuentes" }, { timeout: 8000 });
    expect(sources.querySelectorAll("a").length).toBeGreaterThan(0);
  }, 15_000);

  it("rejects an empty question without sending it", async () => {
    renderRoute(<Harness />, "/ask");
    const send = screen.getByRole("button", { name: "Enviar la pregunta" });
    expect(send).toBeDisabled();
  });
});
