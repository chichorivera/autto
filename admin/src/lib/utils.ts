import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

/** Combina clases condicionales resolviendo conflictos de Tailwind. */
export const cn = (...inputs: ClassValue[]) => twMerge(clsx(inputs));

const numberCL = new Intl.NumberFormat("es-CL");

export const money = (n: number) => `$${numberCL.format(n)}`;
export const km = (n: number) => `${numberCL.format(n)} km`;
export const number = (n: number) => numberCL.format(n);

/** Convierte un texto con separadores ("12.990.000") a número. */
export const parseNumber = (s: string) => Number(s.replace(/\D/g, "")) || 0;

/** "1 reservado", "3 reservados". */
export const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

const relative = new Intl.RelativeTimeFormat("es-CL", { numeric: "auto" });

/** "hace 3 días", "ayer", "hace 2 horas". */
export function timeAgo(iso: string | null): string {
  if (!iso) return "";
  const secs = (new Date(iso).getTime() - Date.now()) / 1000;
  const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ["year", 31536000], ["month", 2592000], ["day", 86400], ["hour", 3600], ["minute", 60],
  ];
  for (const [unit, size] of units) {
    if (Math.abs(secs) >= size) return relative.format(Math.round(secs / size), unit);
  }
  return "recién";
}
