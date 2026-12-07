import { useRouteError } from "react-router";
import { Failure } from "@/components/States.tsx";

export function RouteError() {
  const error = useRouteError();
  return (
    <main className="boot">
      <Failure error={error} onRetry={() => window.location.reload()} title="Algo salió mal" />
    </main>
  );
}
