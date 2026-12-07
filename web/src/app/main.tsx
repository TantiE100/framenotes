import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import "@fontsource-variable/newsreader";
import "@/app/tokens.css";
import "@ui-sdk/core/web.css";
import "@/app/base.css";
import "@/components/components.css";
import "@/app/shell.css";
import "@/features/auth/auth.css";
import "@/features/library/library.css";
import "@/features/meeting/meeting.css";
import "@/features/transcript/transcript.css";
import "@/features/notes/notes.css";
import "@/features/tasks/tasks.css";
import "@/features/ask/ask.css";
import "@/features/clips/clips.css";
import "@/features/record/record.css";
import "@/features/share/share.css";
import { QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router";
import { queryClient } from "@/app/client.ts";
import { router } from "@/app/router.tsx";
import { onSessionLost } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";

onSessionLost(() => {
  queryClient.setQueryData(keys.me, null);
});

async function start() {
  if (import.meta.env.MODE === "mock") {
    const { startMock } = await import("@/test/browser.ts");
    await startMock();
  }
  const root = document.getElementById("root");
  if (root === null) {
    throw new Error("the page has no #root");
  }
  createRoot(root).render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </StrictMode>,
  );
}

void start();
