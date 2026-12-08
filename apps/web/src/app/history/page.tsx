"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import {
  Ticket,
  Clock,
  CheckCircle2,
  XCircle,
  TicketCheck,
  ArrowRight,
} from "lucide-react";
import { apiFetch } from "@/lib/api";
import { formatDateTimeWIB, formatIDR } from "@/lib/format";
import { useAuth } from "@/components/Providers";

interface HistoryItem {
  id: number;
  booking_code: string;
  showtime_id: number;
  total_price: number;
  status: "pending" | "paid" | "expired";
  is_used: boolean;
  used_at: string | null;
  expires_at: string;
  movie_title: string;
  cinema_name: string;
  city: string;
  studio_name: string;
  start_time: string;
  seat_labels: string[];
}

export default function HistoryPage() {
  const { user, isLoading: authLoading } = useAuth();
  const [tab, setTab] = useState<"active" | "all">("active");

  const { data, isLoading, isError } = useQuery({
    queryKey: ["my-bookings"],
    queryFn: () => apiFetch<{ bookings: HistoryItem[] }>("/me/bookings"),
    enabled: Boolean(user),
  });

  if (!authLoading && !user) {
    return (
      <div className="mx-auto max-w-xl px-4 py-20 text-center">
        <Ticket className="mx-auto h-10 w-10 text-[var(--brand-navy)]" />
        <h1 className="mt-3 text-3xl font-bold text-[var(--ink)]">
          Masuk untuk Melihat Tiket
        </h1>
        <p className="mt-2 text-sm text-[var(--ink-muted)]">
          Tiket aktif dan riwayat transaksi Anda tersimpan di akun CineTix Anda.
        </p>
        <Link
          href="/login?next=/history"
          className="mt-5 inline-block rounded-lg bg-[var(--brand-navy)] px-6 py-2.5 text-sm font-semibold text-[var(--accent-ink)]"
        >
          Masuk / Demo Login
        </Link>
      </div>
    );
  }

  const allBookings = data?.bookings ?? [];
  const visibleBookings =
    tab === "active"
      ? allBookings.filter((b) => b.status === "paid" && !b.is_used)
      : allBookings;

  return (
    <div className="mx-auto max-w-4xl px-4 py-10 sm:px-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-3xl font-bold text-[var(--ink)]">Tiket Saya</h1>
          <p className="mt-1 text-sm text-[var(--ink-muted)]">
            Akses e-ticket aktif untuk scan masuk atau cek riwayat transaksi.
          </p>
        </div>

        {/* TIX ID Segmented Tabs: Tiket Aktif vs Daftar Transaksi */}
        <div
          role="tablist"
          aria-label="Filter Tiket"
          className="inline-flex rounded-lg border border-[var(--border)] bg-[var(--surface)] p-1 self-start"
        >
          <button
            type="button"
            role="tab"
            aria-selected={tab === "active"}
            onClick={() => setTab("active")}
            className={`rounded-lg px-4 py-1.5 text-xs font-bold transition-colors cursor-pointer ${
              tab === "active"
                ? "bg-[var(--brand-navy)] text-[var(--accent-ink)]"
                : "text-[var(--ink-muted)] hover:text-[var(--ink)]"
            }`}
          >
            Tiket Aktif
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={tab === "all"}
            onClick={() => setTab("all")}
            className={`rounded-lg px-4 py-1.5 text-xs font-bold transition-colors cursor-pointer ${
              tab === "all"
                ? "bg-[var(--brand-navy)] text-[var(--accent-ink)]"
                : "text-[var(--ink-muted)] hover:text-[var(--ink)]"
            }`}
          >
            Daftar Transaksi
          </button>
        </div>
      </div>

      {isLoading && (
        <div
          aria-label="Loading tiket"
          className="mt-6 space-y-4"
        >
          {[1, 2, 3].map((i) => (
            <div
              key={i}
              className="h-32 animate-pulse rounded-xl border border-[var(--border)] bg-[var(--surface)]"
            />
          ))}
        </div>
      )}

      {isError && (
        <div className="mt-6 rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-6 text-center text-sm text-[var(--status-error)]">
          Gagal memuat daftar tiket.
        </div>
      )}

      {!isLoading && !isError && visibleBookings.length === 0 && (
        <div className="mt-8 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-12 text-center">
          <p className="text-xl font-bold text-[var(--ink)]">
            {tab === "active"
              ? "Tidak ada tiket aktif saat ini"
              : "Belum ada transaksi"}
          </p>
          <p className="mt-1 text-sm text-[var(--ink-muted)]">
            {tab === "active"
              ? "Lihat tab Daftar Transaksi atau pesan tiket film terbaru."
              : "Temukan film favorit Anda dan pilih kursi sekarang."}
          </p>
          <Link
            href="/"
            className="mt-5 inline-block rounded-lg bg-[var(--brand-navy)] px-5 py-2 text-sm font-semibold text-[var(--accent-ink)]"
          >
            Jelajahi Film
          </Link>
        </div>
      )}

      <div className="mt-6 space-y-4">
        {visibleBookings.map((b) => (
          <article
            key={b.id}
            className="flex flex-col justify-between gap-4 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 sm:flex-row sm:items-center"
          >
            <div className="space-y-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <span className="font-mono text-xs text-[var(--ink-muted)]">
                  {b.booking_code}
                </span>
                {b.status === "paid" && (
                  <span className="inline-flex items-center gap-1 rounded-full border border-[var(--status-valid-border)] bg-[var(--status-valid-soft)] px-2.5 py-0.5 text-[11px] font-semibold text-[var(--status-valid)]">
                    <CheckCircle2 className="h-3 w-3" />
                    Lunas
                  </span>
                )}
                {b.status === "pending" && (
                  <span className="inline-flex items-center gap-1 rounded-full border border-[var(--accent-border)] bg-[var(--accent-soft)] px-2.5 py-0.5 text-[11px] font-semibold text-[var(--accent)]">
                    <Clock className="h-3 w-3" />
                    Menunggu Bayar
                  </span>
                )}
                {b.status === "expired" && (
                  <span className="inline-flex items-center gap-1 rounded-full border border-[var(--border)] bg-[var(--surface-muted)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--ink-muted)]">
                    <XCircle className="h-3 w-3" />
                    Kedaluwarsa
                  </span>
                )}
                {b.is_used && (
                  <span className="inline-flex items-center gap-1 rounded-full border border-[var(--status-error-border)] bg-[var(--status-error-soft)] px-2.5 py-0.5 text-[11px] font-semibold text-[var(--status-error)]">
                    <TicketCheck className="h-3 w-3" />
                    Sudah Dipakai
                  </span>
                )}
              </div>

              <h2 className="text-xl font-bold text-[var(--ink)]">
                {b.movie_title}
              </h2>
              <p className="text-xs text-[var(--ink-muted)]">
                {b.cinema_name} ({b.city}) · {b.studio_name}
              </p>
              <p className="font-mono text-xs font-semibold text-[var(--brand-navy)]">
                {formatDateTimeWIB(b.start_time)} · Kursi:{" "}
                {b.seat_labels.length > 0 ? b.seat_labels.join(", ") : "-"}
              </p>
            </div>

            <div className="flex flex-col items-start sm:items-end gap-2">
              <p className="font-mono text-lg font-bold text-[var(--ink)]">
                {formatIDR(b.total_price)}
              </p>
              {b.status === "paid" && (
                <Link
                  href={`/bookings/${b.id}/ticket`}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--brand-navy)] px-4 py-2 text-xs font-bold text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)]"
                >
                  Buka E-Ticket
                  <ArrowRight className="h-3.5 w-3.5" />
                </Link>
              )}
              {b.status === "pending" && (
                <Link
                  href={`/bookings/${b.id}/checkout`}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--accent)] px-4 py-2 text-xs font-bold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)]"
                >
                  Lanjutkan Bayar
                  <ArrowRight className="h-3.5 w-3.5" />
                </Link>
              )}
            </div>
          </article>
        ))}
      </div>
    </div>
  );
}
