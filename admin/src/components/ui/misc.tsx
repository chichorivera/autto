import { type ReactNode, useEffect, useRef } from "react";
import type { Status } from "@/lib/api";
import { cn } from "@/lib/utils";
import { Button } from "./button";

const statusStyles: Record<Status, string> = {
  borrador: "bg-sunken text-ink-soft",
  disponible: "bg-[color-mix(in_oklab,var(--ok)_12%,white)] text-ok",
  reservado: "bg-[color-mix(in_oklab,var(--warn)_12%,white)] text-warn",
  vendido: "bg-[color-mix(in_oklab,var(--danger)_10%,white)] text-danger",
};
const statusLabels: Record<Status, string> = {
  borrador: "Borrador", disponible: "Disponible", reservado: "Reservado", vendido: "Vendido",
};

export function StatusBadge({ status }: { status: Status }) {
  return (
    <span className={cn("inline-flex h-6 items-center rounded-full px-2.5 text-xs font-semibold", statusStyles[status])}>
      {statusLabels[status]}
    </span>
  );
}

export function Card({ title, description, actions, children, className }: {
  title?: string;
  description?: string;
  actions?: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={cn("rounded-lg border border-line bg-surface", className)}>
      {title && (
        <header className="flex items-start justify-between gap-4 border-b border-line px-5 py-4">
          <div>
            <h2 className="text-[0.95rem] font-bold">{title}</h2>
            {description && <p className="mt-0.5 text-xs text-muted">{description}</p>}
          </div>
          {actions}
        </header>
      )}
      <div className="p-5">{children}</div>
    </section>
  );
}

export function PageHeader({ title, description, actions }: { title: string; description?: ReactNode; actions?: ReactNode }) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 className="wide text-2xl font-extrabold">{title}</h1>
        {description && <p className="mt-1 text-muted">{description}</p>}
      </div>
      {actions && <div className="flex items-center gap-2">{actions}</div>}
    </div>
  );
}

export function Skeleton({ className }: { className?: string }) {
  return <div className={cn("animate-pulse rounded-md bg-sunken", className)} />;
}

export function EmptyState({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return (
    <div className="rounded-lg border border-dashed border-line-strong px-6 py-14 text-center">
      <h3 className="text-base font-bold">{title}</h3>
      {children && <p className="mx-auto mt-1.5 max-w-sm text-muted">{children}</p>}
      {action && <div className="mt-5 flex justify-center">{action}</div>}
    </div>
  );
}

/** Diálogo de confirmación sobre <dialog> nativo (foco y Escape gratis). */
export function ConfirmDialog({ open, title, children, confirmLabel, danger, loading, onConfirm, onCancel }: {
  open: boolean;
  title: string;
  children?: ReactNode;
  confirmLabel: string;
  danger?: boolean;
  loading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (open && !d.open) d.showModal();
    if (!open && d.open) d.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      onCancel={(e) => { e.preventDefault(); onCancel(); }}
      className="m-auto w-[min(26rem,calc(100vw-2rem))] rounded-lg border border-line bg-surface p-0 text-ink shadow-xl backdrop:bg-black/40"
    >
      <div className="p-5">
        <h2 className="text-base font-bold">{title}</h2>
        {children && <div className="mt-2 text-ink-soft">{children}</div>}
      </div>
      <div className="flex justify-end gap-2 border-t border-line bg-paper px-5 py-3">
        <Button variant="secondary" onClick={onCancel}>Cancelar</Button>
        <Button variant={danger ? "danger" : "primary"} loading={loading} onClick={onConfirm}>{confirmLabel}</Button>
      </div>
    </dialog>
  );
}
