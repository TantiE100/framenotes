import { createBrowserRouter, Navigate } from "react-router";
import { Guard } from "@/app/Guard.tsx";
import { NotFound } from "@/app/NotFound.tsx";
import { RouteError } from "@/app/RouteError.tsx";
import { Shell } from "@/app/Shell.tsx";
import { Spinner } from "@/components/Spinner.tsx";

const booting = <Spinner label="Cargando" />;

export const router = createBrowserRouter([
  {
    path: "/login",
    lazy: async () => ({ Component: (await import("@/features/auth/Login.tsx")).Login }),
    errorElement: <RouteError />,
    hydrateFallbackElement: booting,
  },
  {
    path: "/signup",
    lazy: async () => ({ Component: (await import("@/features/auth/Signup.tsx")).Signup }),
    errorElement: <RouteError />,
    hydrateFallbackElement: booting,
  },
  {
    path: "/s/:token",
    lazy: async () => ({ Component: (await import("@/features/share/SharedMeeting.tsx")).SharedMeeting }),
    errorElement: <RouteError />,
    hydrateFallbackElement: booting,
  },
  {
    path: "/c/:token",
    lazy: async () => ({ Component: (await import("@/features/share/SharedClip.tsx")).SharedClip }),
    errorElement: <RouteError />,
    hydrateFallbackElement: booting,
  },
  {
    element: (
      <Guard>
        <Shell />
      </Guard>
    ),
    errorElement: <RouteError />,
    hydrateFallbackElement: booting,
    children: [
      { index: true, lazy: async () => ({ Component: (await import("@/features/library/Library.tsx")).Library }) },
      { path: "m/:id", lazy: async () => ({ Component: (await import("@/features/meeting/Meeting.tsx")).Meeting }) },
      { path: "tasks", lazy: async () => ({ Component: (await import("@/features/tasks/Tasks.tsx")).Tasks }) },
      { path: "ask", lazy: async () => ({ Component: (await import("@/features/ask/Ask.tsx")).Ask }) },
      { path: "record", lazy: async () => ({ Component: (await import("@/features/record/Record.tsx")).Record }) },
      { path: "login", element: <Navigate to="/" replace /> },
      { path: "*", element: <NotFound /> },
    ],
  },
]);
