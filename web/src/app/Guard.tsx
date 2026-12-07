import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router";
import { Wordmark } from "@/components/Logo.tsx";
import { Failure } from "@/components/States.tsx";
import { useMe } from "@/features/auth/auth.api.ts";

export function Guard({ children }: { children: ReactNode }) {
  const me = useMe();
  const location = useLocation();
  if (me.isPending) {
    return (
      <div className="boot" role="status" aria-label="Cargando">
        <Wordmark size={24} />
        <span className="boot-bar" />
      </div>
    );
  }
  if (me.isError) {
    return (
      <div className="boot">
        <Failure error={me.error} onRetry={() => me.refetch()} title="No pudimos comprobar tu sesión" />
      </div>
    );
  }
  if (me.data === null) {
    const next = `${location.pathname}${location.search}`;
    return <Navigate to={next === "/" ? "/login" : `/login?next=${encodeURIComponent(next)}`} replace />;
  }
  return children;
}
