"use client";

import { useEffect, useRef } from "react";
import { X } from "lucide-react";

interface TrailerDialogProps {
  open: boolean;
  onClose: () => void;
  title: string;
  trailerKey: string;
}

export function TrailerDialog({
  open,
  onClose,
  title,
  trailerKey,
}: TrailerDialogProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      dialog.showModal();
    } else if (!open && dialog.open) {
      dialog.close();
    }
  }, [open]);

  return (
    <dialog
      ref={dialogRef}
      onClose={onClose}
      onClick={(e) => {
        if (e.target === dialogRef.current) onClose();
      }}
      className="cinetix-dialog"
      aria-labelledby="trailer-dialog-title"
    >
      <div className="flex items-center justify-between border-b border-[var(--border)] px-5 py-3.5">
        <h2
          id="trailer-dialog-title"
          className="text-lg font-bold text-[var(--ink)]"
        >
          Trailer — {title}
        </h2>
        <button
          type="button"
          onClick={onClose}
          aria-label="Tutup trailer"
          className="rounded-lg p-1.5 text-[var(--ink-muted)] hover:bg-[var(--surface-muted)] hover:text-[var(--ink)] cursor-pointer"
        >
          <X className="h-5 w-5" />
        </button>
      </div>
      <div className="aspect-video w-full bg-[var(--ink)]">
        {open && trailerKey ? (
          <iframe
            className="h-full w-full"
            src={`https://www.youtube.com/embed/${encodeURIComponent(trailerKey)}?autoplay=1`}
            title={`Trailer ${title}`}
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
            allowFullScreen
          />
        ) : (
          <div className="flex h-full items-center justify-center text-sm text-[var(--surface)]">
            Trailer tidak tersedia untuk film ini.
          </div>
        )}
      </div>
    </dialog>
  );
}
