import { Menu, MenuContent, MenuItem, MenuTrigger } from "@ui-sdk/react/menu";
import { Copy, Ellipsis, Trash2 } from "lucide-react";
import { Link } from "react-router";
import { formatRelative, plural } from "@/lib/format.ts";
import type { PresentationSummary } from "@/lib/types.ts";
import { SlideProvider } from "@/slides/provider.tsx";
import { SlideView } from "@/slides/Slide.tsx";

type Props = {
  item: PresentationSummary;
  imageUrl: (assetId: number) => string | null;
  onDuplicate: (id: number) => void;
  onDelete: (item: PresentationSummary) => void;
};

export function Card({ item, imageUrl, onDuplicate, onDelete }: Props) {
  return (
    <article className="card">
      <Link to={`/p/${item.id}`} className="card-link" aria-label={`Abrir ${item.title}`}>
        <div className="card-cover" data-generating={item.generating || undefined}>
          <SlideProvider imageUrl={imageUrl}>
            <SlideView
              slide={item.cover}
              theme={item.theme}
              index={1}
              total={item.slide_count}
              deckTitle={item.title}
            />
          </SlideProvider>
          {item.generating ? <span className="badge">Armándose</span> : null}
        </div>
        <h3 className="card-title">{item.title}</h3>
        <p className="card-meta">
          {plural(item.slide_count, "diapositiva", "diapositivas")} · {formatRelative(item.updated_at)}
        </p>
      </Link>
      <Menu
        onAction={(value) => {
          if (value === "duplicate") {
            onDuplicate(item.id);
          } else {
            onDelete(item);
          }
        }}
      >
        <MenuTrigger className="card-menu" aria-label={`Más acciones de ${item.title}`}>
          <Ellipsis size={18} />
        </MenuTrigger>
        <MenuContent align="end">
          <MenuItem value="duplicate">
            <Copy size={16} aria-hidden="true" />
            Duplicar
          </MenuItem>
          <MenuItem value="delete" destructive>
            <Trash2 size={16} aria-hidden="true" />
            Eliminar
          </MenuItem>
        </MenuContent>
      </Menu>
    </article>
  );
}
