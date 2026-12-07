import {
  closestCenter,
  DndContext,
  type DragEndEvent,
  KeyboardSensor,
  PointerSensor,
  TouchSensor,
  useSensor,
  useSensors,
} from "@dnd-kit/core";
import {
  arrayMove,
  horizontalListSortingStrategy,
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { memo } from "react";
import type { Slide, Theme } from "@/lib/types.ts";
import { Thumb } from "@/slides/Thumb.tsx";

type ItemProps = {
  slide: Slide;
  theme: Theme;
  total: number;
  deckTitle: string;
  selected: boolean;
  disabled: boolean;
  onSelect: (id: number) => void;
};

const Item = memo(function Item({ slide, theme, total, deckTitle, selected, disabled, onSelect }: ItemProps) {
  const sortable = useSortable({ id: slide.id, disabled });
  const style = { transform: CSS.Transform.toString(sortable.transform), transition: sortable.transition };
  return (
    <li
      ref={sortable.setNodeRef}
      style={style}
      className="film-item"
      data-selected={selected || undefined}
      data-dragging={sortable.isDragging || undefined}
    >
      <span className="film-number">{slide.position}</span>
      <button
        type="button"
        className="film-thumb"
        aria-label={`Diapositiva ${slide.position}`}
        aria-current={selected || undefined}
        onClick={() => onSelect(slide.id)}
        {...sortable.attributes}
        {...sortable.listeners}
      >
        <Thumb slide={slide} theme={theme} index={slide.position} total={total} deckTitle={deckTitle} />
        {slide.review.length > 0 ? <span className="film-flag" title="Tiene cifras por revisar" /> : null}
      </button>
    </li>
  );
});

type Props = {
  slides: Slide[];
  theme: Theme;
  deckTitle: string;
  selectedId: number | null;
  disabled: boolean;
  horizontal: boolean;
  onSelect: (id: number) => void;
  onReorder: (ids: number[]) => void;
};

export function Filmstrip({ slides, theme, deckTitle, selectedId, disabled, horizontal, onSelect, onReorder }: Props) {
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 220, tolerance: 6 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  );
  const ids = slides.map((slide) => slide.id);
  const onDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;
    if (over === null || active.id === over.id) {
      return;
    }
    onReorder(arrayMove(ids, ids.indexOf(Number(active.id)), ids.indexOf(Number(over.id))));
  };
  return (
    <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
      <SortableContext items={ids} strategy={horizontal ? horizontalListSortingStrategy : verticalListSortingStrategy}>
        <ol className="film-list" aria-label="Diapositivas">
          {slides.map((slide) => (
            <Item
              key={slide.id}
              slide={slide}
              theme={theme}
              total={slides.length}
              deckTitle={deckTitle}
              selected={slide.id === selectedId}
              disabled={disabled}
              onSelect={onSelect}
            />
          ))}
        </ol>
      </SortableContext>
    </DndContext>
  );
}
