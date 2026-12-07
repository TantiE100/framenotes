import { useCallback } from "react";
import { useNavigate, useParams } from "react-router";
import { Boot } from "@/app/Boot.tsx";
import { Failure } from "@/components/States.tsx";
import { usePresentation } from "@/features/editor/editor.api.ts";
import { Player } from "@/features/present/Player.tsx";
import { isNotFound } from "@/lib/errors.ts";

export function Present() {
  const id = Number(useParams()["id"]);
  const navigate = useNavigate();
  const presentation = usePresentation(id);
  const imageUrl = useCallback((assetId: number) => `/api/presentations/${id}/images/${assetId}`, [id]);
  if (presentation.isPending) {
    return <Boot />;
  }
  if (presentation.isError) {
    return (
      <div className="boot">
        <Failure
          error={presentation.error}
          onRetry={() => presentation.refetch()}
          title={
            isNotFound(presentation.error) ? "No encontramos esta presentación" : "No pudimos cargar la presentación"
          }
        />
      </div>
    );
  }
  return (
    <Player
      title={presentation.data.title}
      theme={presentation.data.theme}
      slides={presentation.data.slides}
      imageUrl={imageUrl}
      presenter
      onExit={() => navigate(`/p/${id}`)}
    />
  );
}
