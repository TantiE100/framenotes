import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import "@fontsource-variable/newsreader";
import "@/app/tokens.css";
import "@ui-sdk/core/web.css";
import "@/app/base.css";
import "@/components/components.css";
import "@/app/shell.css";
import "@/features/auth/auth.css";
import "@/slides/slides.css";
import "@/features/templates/templates.css";
import "@/features/home/home.css";
import "@/features/editor/editor.css";
import "@/features/agent/agent.css";
import "@/features/sources/sources.css";
import "@/features/preferences/preferences.css";
import "@/features/present/present.css";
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
