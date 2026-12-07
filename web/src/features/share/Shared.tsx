import { useQuery } from "@tanstack/react-query";
import { useCallback } from "react";
import { useParams } from "react-router";
import { Boot } from "@/app/Boot.tsx";
import { Wordmark } from "@/components/Logo.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { Player } from "@/features/present/Player.tsx";
import { call, client } from "@/lib/api.ts";
import { isNotFound } from "@/lib/errors.ts";
import { keys } from "@/lib/keys.ts";
import type { SharedPresentation } from "@/lib/types.ts";

export function Shared() {
  const token = useParams()["token"] ?? "";
  const shared = useQuery<SharedPresentation>({
    queryKey: keys.shared(token),
    queryFn: () => call(client.GET("/shared/{token}", { params: { path: { token } } })),
    retry: false,
  });
  const imageUrl = useCallback((assetId: number) => `/api/shared/${token}/images/${assetId}`, [token]);
  if (shared.isPending) {
    return <Boot />;
  }
  if (shared.isError) {
    return (
      <main className="boot">
        <Wordmark size={22} />
        {isNotFound(shared.error) ? (
          <Empty
            compact
            title="Este enlace ya no está disponible"
            text="Quien lo compartió pudo desactivarlo. Pídele uno nuevo."
          />
        ) : (
          <Failure error={shared.error} onRetry={() => shared.refetch()} />
        )}
      </main>
    );
  }
  return (
    <Player
      title={shared.data.title}
      theme={shared.data.theme}
      slides={shared.data.slides}
      imageUrl={imageUrl}
      presenter={false}
      header={
        <header className="shared-head">
          <Wordmark size={18} />
          <h1 className="shared-title">{shared.data.title}</h1>
          <span className="shared-note">Solo lectura</span>
        </header>
      }
    />
  );
}
