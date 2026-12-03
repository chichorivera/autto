import { DndContext, type DragEndEvent, KeyboardSensor, PointerSensor, closestCenter, useSensor, useSensors } from "@dnd-kit/core";
import { SortableContext, arrayMove, rectSortingStrategy, sortableKeyboardCoordinates, useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { GripVertical, ImagePlus, Loader2, Trash2 } from "lucide-react";
import { type DragEvent, useEffect, useMemo, useRef, useState } from "react";
import { type Photo, photoURL } from "@/lib/api";
import { cn } from "@/lib/utils";

const ACCEPT = "image/jpeg,image/png,image/webp";

interface Props {
  photos: Photo[];
  /** Archivos en cola (vehículo aún no guardado o subida en curso). */
  pending: File[];
  uploading: boolean;
  onAdd: (files: File[]) => void;
  onRemovePending: (index: number) => void;
  onReorder: (ids: number[]) => void;
  onDelete: (photo: Photo) => void;
}

/** Galería editable: arrastrar y soltar para subir, reordenar y elegir portada. */
export function PhotoManager({ photos, pending, uploading, onAdd, onRemovePending, onReorder, onDelete }: Props) {
  // Orden optimista mientras el servidor confirma; se descarta cuando llegan fotos nuevas.
  const [local, setLocal] = useState<{ from: Photo[]; order: Photo[] } | null>(null);
  const order = local?.from === photos ? local.order : photos;
  const [dragOver, setDragOver] = useState(false);
  const input = useRef<HTMLInputElement>(null);

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  );

  function onDragEnd({ active, over }: DragEndEvent) {
    if (!over || active.id === over.id) return;
    const from = order.findIndex((p) => p.id === active.id);
    const to = order.findIndex((p) => p.id === over.id);
    const next = arrayMove(order, from, to);
    setLocal({ from: photos, order: next });
    onReorder(next.map((p) => p.id));
  }

  function onDrop(e: DragEvent) {
    e.preventDefault();
    setDragOver(false);
    const files = [...e.dataTransfer.files].filter((f) => ACCEPT.includes(f.type));
    if (files.length) onAdd(files);
  }

  const previews = useMemo(() => pending.map((f) => URL.createObjectURL(f)), [pending]);
  useEffect(() => () => previews.forEach(URL.revokeObjectURL), [previews]);

  return (
    <div
      onDragOver={(e) => { if (e.dataTransfer.types.includes("Files")) { e.preventDefault(); setDragOver(true); } }}
      onDragLeave={() => setDragOver(false)}
      onDrop={onDrop}
      className={cn("rounded-lg transition-colors", dragOver && "bg-brand-soft ring-2 ring-brand ring-offset-4 ring-offset-surface")}
    >
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
        <SortableContext items={order.map((p) => p.id)} strategy={rectSortingStrategy}>
          <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
            {order.map((p, i) => <SortablePhoto key={p.id} photo={p} cover={i === 0} onDelete={() => onDelete(p)} />)}
            {pending.map((f, i) => (
              <li key={`${f.name}-${i}`} className="relative aspect-[4/3] overflow-hidden rounded-md bg-sunken">
                <img src={previews[i]} alt="" className={cn("size-full object-cover", uploading && "opacity-50")} />
                {uploading ? (
                  <Loader2 className="absolute inset-0 m-auto size-6 animate-spin text-white drop-shadow" aria-label="Subiendo" />
                ) : (
                  <button type="button" onClick={() => onRemovePending(i)} className="absolute top-1.5 right-1.5 grid size-7 place-items-center rounded bg-black/60 text-white hover:bg-black/80" aria-label={`Quitar ${f.name}`}>
                    <Trash2 className="size-3.5" />
                  </button>
                )}
              </li>
            ))}
            <li>
              <button
                type="button"
                onClick={() => input.current?.click()}
                className="flex aspect-[4/3] w-full flex-col items-center justify-center gap-1.5 rounded-md border-2 border-dashed border-line-strong text-muted transition-colors hover:border-brand hover:text-brand"
              >
                <ImagePlus className="size-5" aria-hidden />
                <span className="text-xs font-semibold">Agregar fotos</span>
              </button>
            </li>
          </ul>
        </SortableContext>
      </DndContext>
      <input
        ref={input}
        type="file"
        accept={ACCEPT}
        multiple
        hidden
        onChange={(e) => { if (e.target.files?.length) onAdd([...e.target.files]); e.target.value = ""; }}
      />
      <p className="mt-3 text-xs text-muted">
        Arrastra las fotos aquí o haz clic en «Agregar fotos». La primera es la portada: arrastra para cambiar el orden. JPG, PNG o WebP de hasta 25 MB; se optimizan solas.
      </p>
    </div>
  );
}

function SortablePhoto({ photo, cover, onDelete }: { photo: Photo; cover: boolean; onDelete: () => void }) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: photo.id });
  return (
    <li
      ref={setNodeRef}
      style={{ transform: CSS.Transform.toString(transform), transition }}
      className={cn("group relative aspect-[4/3] overflow-hidden rounded-md bg-sunken", isDragging && "z-10 shadow-xl ring-2 ring-brand")}
    >
      <img src={photoURL(photo, 400)} alt={photo.alt} className="size-full object-cover" draggable={false} />
      {cover && <span className="absolute bottom-1.5 left-1.5 rounded bg-ink/85 px-1.5 py-0.5 text-[0.7rem] font-bold text-white">Portada</span>}
      <button
        type="button"
        {...attributes}
        {...listeners}
        className="absolute top-1.5 left-1.5 grid size-7 cursor-grab place-items-center rounded bg-black/60 text-white opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100 active:cursor-grabbing"
        aria-label="Mover foto (usa las flechas del teclado)"
      >
        <GripVertical className="size-3.5" />
      </button>
      <button
        type="button"
        onClick={onDelete}
        className="absolute top-1.5 right-1.5 grid size-7 place-items-center rounded bg-black/60 text-white opacity-0 transition-opacity group-hover:opacity-100 hover:bg-danger focus-visible:opacity-100"
        aria-label="Eliminar foto"
      >
        <Trash2 className="size-3.5" />
      </button>
    </li>
  );
}
