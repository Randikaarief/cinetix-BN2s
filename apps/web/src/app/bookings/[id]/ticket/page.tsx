"use client";

import { use, useEffect, useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import QRCode from "qrcode";
import {
  ArrowLeft,
  Download,
  Printer,
  CheckCircle2,
  TicketCheck,
  AlertCircle,
} from "lucide-react";
import { apiFetch, BookingDetail } from "@/lib/api";
import { formatDateTimeWIB, formatIDR } from "@/lib/format";

export default function TicketPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const [qrDataUrl, setQrDataUrl] = useState("");

  const { data, isLoading, isError } = useQuery({
    queryKey: ["booking", id],
    queryFn: () => apiFetch<{ booking: BookingDetail }>(`/bookings/${id}`),
  });

  const booking = data?.booking;

  useEffect(() => {
    if (!booking?.qr_token) return;
    QRCode.toDataURL(booking.qr_token, {
      width: 280,
      margin: 2,
      color: {
        dark: "#18181B",
        light: "#FFFFFF",
      },
    })
      .then(setQrDataUrl)
      .catch(() => {});
  }, [booking?.qr_token]);

  if (isLoading) {
    return (
      <div
        aria-label="Loading e-ticket"
        className="mx-auto max-w-lg px-4 py-16 animate-pulse"
      >
        <div className="h-[460px] rounded-xl bg-[var(--surface)]" />
      </div>
    );
  }

  if (isError || !booking || booking.status !== "paid") {
    return (
      <div
        data-state="empty"
        className="mx-auto max-w-lg px-4 py-16 text-center"
      >
        <AlertCircle className="mx-auto h-10 w-10 text-[var(--accent)]" />
        <h1 className="mt-3 text-2xl font-bold text-[var(--ink)]">
          E-Ticket Belum Tersedia
        </h1>
        <p className="mt-1 text-sm text-[var(--ink-muted)]">
          Tiket digital hanya diterbitkan setelah pembayaran berhasil.
        </p>
        <Link
          href="/history"
          className="mt-5 inline-block rounded-lg bg-[var(--brand-navy)] px-5 py-2 text-sm font-semibold text-[var(--accent-ink)]"
        >
          Ke Tiket Saya
        </Link>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-lg px-4 py-10 sm:px-6">
      <div className="no-print mb-6 flex items-center justify-between">
        <Link
          href="/history"
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-[var(--ink-muted)] hover:text-[var(--brand-navy)]"
        >
          <ArrowLeft className="h-4 w-4" />
          Tiket Saya
        </Link>
        <div className="flex gap-2">
          {qrDataUrl && (
            <a
              href={qrDataUrl}
              download={`CineTix-${booking.booking_code}.png`}
              className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3.5 py-1.5 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)]"
            >
              <Download className="h-3.5 w-3.5" />
              Unduh QR
            </a>
          )}
          <button
            type="button"
            onClick={() => window.print()}
            className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--brand-navy)] px-4 py-1.5 text-xs font-semibold text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)] cursor-pointer"
          >
            <Printer className="h-3.5 w-3.5" />
            Cetak Tiket
          </button>
        </div>
      </div>

      {/* TIX ID Digital Pass Card */}
      <article className="print-ticket relative overflow-hidden rounded-xl border border-[var(--border-strong)] bg-[var(--surface)] shadow-sm">
        <div className="flex items-center justify-between bg-[var(--brand-navy)] px-6 py-4 text-[var(--accent-ink)]">
          <div>
            <span className="font-mono text-xs font-bold tracking-widest opacity-80">
              CINETIX E-TICKET
            </span>
            <p className="font-mono text-sm font-bold">{booking.booking_code}</p>
          </div>
          {booking.is_used ? (
            <span className="inline-flex items-center gap-1 rounded-full bg-[var(--surface)] px-3 py-1 font-mono text-[11px] font-bold uppercase text-[var(--status-error)]">
              <TicketCheck className="h-3.5 w-3.5" />
              Sudah Dipakai
            </span>
          ) : (
            <span className="inline-flex items-center gap-1 rounded-full bg-[var(--surface)] px-3 py-1 font-mono text-[11px] font-bold uppercase text-[var(--status-valid)]">
              <CheckCircle2 className="h-3.5 w-3.5" />
              Aktif
            </span>
          )}
        </div>

        <div className="border-b border-dashed border-[var(--border-strong)] p-6">
          <h1 className="text-2xl font-bold text-[var(--ink)]">
            {booking.movie_title}
          </h1>
          <p className="mt-1 text-sm text-[var(--ink-muted)]">
            {booking.cinema_name} ({booking.city})
          </p>

          <div className="mt-5 grid grid-cols-2 gap-4 rounded-xl bg-[var(--surface-muted)] p-4 text-xs">
            <div>
              <p className="text-[var(--ink-subtle)]">Jadwal Tayang</p>
              <p className="mt-1 font-mono font-bold text-[var(--ink)]">
                {formatDateTimeWIB(booking.start_time)}
              </p>
            </div>
            <div>
              <p className="text-[var(--ink-subtle)]">Studio</p>
              <p className="mt-1 font-bold text-[var(--brand-navy)]">
                {booking.studio_name}
              </p>
            </div>
            <div>
              <p className="text-[var(--ink-subtle)]">Kursi</p>
              <p className="mt-1 font-mono text-sm font-bold text-[var(--accent)]">
                {booking.seats.map((s) => s.label).join(", ")}
              </p>
            </div>
            <div>
              <p className="text-[var(--ink-subtle)]">Total Dibayar</p>
              <p className="mt-1 font-mono font-bold text-[var(--ink)]">
                {formatIDR(booking.total_price)}
              </p>
            </div>
          </div>
        </div>

        {/* QR Code Section */}
        <div className="relative flex flex-col items-center p-6 text-center">
          <div className="ticket-notch-left -left-3 -top-3" />
          <div className="ticket-notch-right -right-3 -top-3" />

          <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-3">
            {qrDataUrl ? (
              <img
                src={qrDataUrl}
                alt={`QR Code untuk ${booking.booking_code}`}
                width={200}
                height={200}
                className="h-48 w-48"
              />
            ) : (
              <div className="h-48 w-48 animate-pulse bg-[var(--surface-muted)]" />
            )}
          </div>

          {booking.qr_token && (
            <p className="mt-3 max-w-xs truncate font-mono text-[10px] text-[var(--ink-subtle)]">
              Token: {booking.qr_token}
            </p>
          )}
          <p className="mt-2 text-xs text-[var(--ink-muted)]">
            Tunjukkan QR Code ini kepada petugas pintu masuk studio (check-in
            dibuka 2 jam sebelum film dimulai).
          </p>
        </div>
      </article>
    </div>
  );
}
