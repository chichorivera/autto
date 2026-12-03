import { Check, Plus, X } from "lucide-react";
import { type KeyboardEvent, useState } from "react";
import { Input } from "@/components/ui/field";
import { cn } from "@/lib/utils";

/** Equipamiento frecuente en el mercado chileno: se marca con un clic. */
const COMMON = [
  "Aire acondicionado", "Climatizador", "Dirección asistida", "Vidrios eléctricos", "Espejos eléctricos",
  "Cierre centralizado", "Alarma", "Airbags frontales", "Airbags laterales", "ABS", "Control de estabilidad",
  "Sensor de retroceso", "Cámara de retroceso", "Control crucero", "Apple CarPlay", "Android Auto",
  "Bluetooth", "Pantalla táctil", "Llantas de aleación", "Neblineros", "Asientos de cuero", "Sunroof",
  "Encendido sin llave", "Barras de techo", "Tercera corrida de asientos",
];

export function EquipmentInput({ value, onChange }: { value: string[]; onChange: (v: string[]) => void }) {
  const [draft, setDraft] = useState("");
  const selected = new Set(value.map((v) => v.toLowerCase()));
  const custom = value.filter((v) => !COMMON.some((c) => c.toLowerCase() === v.toLowerCase()));

  const toggle = (item: string) =>
    onChange(selected.has(item.toLowerCase()) ? value.filter((v) => v.toLowerCase() !== item.toLowerCase()) : [...value, item]);

  function addDraft() {
    const item = draft.trim();
    if (item && !selected.has(item.toLowerCase())) onChange([...value, item]);
    setDraft("");
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Enter" || e.key === ",") {
      e.preventDefault();
      addDraft();
    }
  }

  const chip = "inline-flex h-8 items-center gap-1.5 rounded-full border px-3 text-xs font-medium transition-colors";
  return (
    <div>
      <div className="flex flex-wrap gap-2">
        {COMMON.map((item) => {
          const on = selected.has(item.toLowerCase());
          return (
            <button
              key={item}
              type="button"
              aria-pressed={on}
              onClick={() => toggle(item)}
              className={cn(chip, on ? "border-ink bg-ink text-white" : "border-line-strong text-ink-soft hover:border-ink")}
            >
              {on && <Check className="size-3" aria-hidden />}
              {item}
            </button>
          );
        })}
        {custom.map((item) => (
          <span key={item} className={cn(chip, "border-ink bg-ink text-white")}>
            {item}
            <button type="button" onClick={() => toggle(item)} aria-label={`Quitar ${item}`} className="-mr-1 rounded-full p-0.5 hover:bg-white/20">
              <X className="size-3" />
            </button>
          </span>
        ))}
      </div>
      <div className="mt-3 flex max-w-sm gap-2">
        <Input value={draft} onChange={(e) => setDraft(e.target.value)} onKeyDown={onKeyDown} placeholder="Otro equipamiento…" aria-label="Agregar equipamiento" />
        <button type="button" onClick={addDraft} className="grid size-9 shrink-0 place-items-center rounded-md border border-line-strong hover:border-ink" aria-label="Agregar">
          <Plus className="size-4" />
        </button>
      </div>
    </div>
  );
}
