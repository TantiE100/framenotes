import { describe, expect, it } from "vitest";
import { type AssistantMessage, lastFailed, payloadOf } from "./chat.model";

const user = (id: number, content: string): AssistantMessage => ({ id, role: "user", content, status: "done" });
const assistant = (id: number, content: string, status: AssistantMessage["status"] = "done"): AssistantMessage => ({
  id,
  role: "assistant",
  content,
  status,
});

describe("payloadOf", () => {
  it("sends the whole conversation in order", () => {
    const payload = payloadOf([user(1, "¿Qué falta?"), assistant(2, "Una tarea."), user(3, "¿Cuál?")]);
    expect(payload.map((message) => message.role)).toEqual(["user", "assistant", "user"]);
  });

  it("leaves out the answer that is still streaming", () => {
    const payload = payloadOf([user(1, "Hola"), assistant(2, "", "streaming")]);
    expect(payload).toEqual([{ role: "user", content: "Hola" }]);
  });

  it("keeps the question of a failed answer when it is the last one", () => {
    const payload = payloadOf([user(1, "Hola"), assistant(2, "", "error")]);
    expect(payload).toEqual([{ role: "user", content: "Hola" }]);
  });

  it("drops a failed question and its answer once the conversation moved on", () => {
    const payload = payloadOf([user(1, "Primera"), assistant(2, "", "error"), user(3, "Segunda")]);
    expect(payload).toEqual([{ role: "user", content: "Segunda" }]);
  });
});

describe("lastFailed", () => {
  it("returns the failed last answer", () => {
    const failed = assistant(2, "", "error");
    expect(lastFailed([user(1, "Hola"), failed])).toBe(failed);
  });

  it("is undefined when the last message is fine", () => {
    expect(lastFailed([user(1, "Hola"), assistant(2, "ok")])).toBeUndefined();
    expect(lastFailed([])).toBeUndefined();
  });
});
