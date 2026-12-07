import { createBrowserRouter } from "react-router";
import { Boot } from "@/app/Boot.tsx";
import { Guard } from "@/app/Guard.tsx";
import { NotFound } from "@/app/NotFound.tsx";
import { RouteError } from "@/app/RouteError.tsx";
import { Shell } from "@/app/Shell.tsx";

const booting = <Boot />;
const errorElement = <RouteError />;

export const router = createBrowserRouter([
  {
    path: "/login",
    lazy: async () => ({ Component: (await import("@/features/auth/Login.tsx")).Login }),
    errorElement,
    hydrateFallbackElement: booting,
  },
  {
    path: "/signup",
    lazy: async () => ({ Component: (await import("@/features/auth/Signup.tsx")).Signup }),
    errorElement,
    hydrateFallbackElement: booting,
  },
  {
    path: "/s/:token",
    lazy: async () => ({ Component: (await import("@/features/share/Shared.tsx")).Shared }),
    errorElement,
    hydrateFallbackElement: booting,
  },
  {
    path: "/p/:id/present",
    lazy: async () => ({ Component: (await import("@/features/present/Present.tsx")).Present }),
    errorElement,
    hydrateFallbackElement: booting,
  },
  {
    element: (
      <Guard>
        <Shell />
      </Guard>
    ),
    errorElement,
    hydrateFallbackElement: booting,
    children: [
      { index: true, lazy: async () => ({ Component: (await import("@/features/home/Home.tsx")).Home }) },
      { path: "p/:id", lazy: async () => ({ Component: (await import("@/features/editor/Editor.tsx")).Editor }) },
      {
        path: "templates",
        lazy: async () => ({ Component: (await import("@/features/templates/Templates.tsx")).Templates }),
      },
      {
        path: "preferences",
        lazy: async () => ({ Component: (await import("@/features/preferences/Preferences.tsx")).Preferences }),
      },
      { path: "*", element: <NotFound /> },
    ],
  },
]);
