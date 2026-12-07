import type { ChatMessage } from "../../core/contract/types";

export interface AssistantMessage {
  readonly id: number;
  readonly role: "user" | "assistant";
  readonly content: string;
  readonly status: "streaming" | "done" | "error";
  readonly error?: string;
}

export function payloadOf(messages: readonly AssistantMessage[]): ChatMessage[] {
  const payload: ChatMessage[] = [];
  messages.forEach((message, index) => {
    const next = messages[index + 1];
    if (message.role === "assistant") {
      if (message.status === "done" && message.content !== "") {
        payload.push({ role: "assistant", content: message.content });
      }
      return;
    }
    const failedAnswer = next?.role === "assistant" && next.status === "error" && index < messages.length - 2;
    if (!failedAnswer) {
      payload.push({ role: "user", content: message.content });
    }
  });
  return payload;
}

export function lastFailed(messages: readonly AssistantMessage[]): AssistantMessage | undefined {
  const last = messages.at(-1);
  return last?.role === "assistant" && last.status === "error" ? last : undefined;
}
