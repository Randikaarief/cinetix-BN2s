"use client";

import { use, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMutation, useQuery } from "@tanstack/react-query";
import {
  Clock,
  CreditCard,
  AlertTriangle,
  CheckCircle2,
  XCircle,
} from "lucide-react";
import { apiFetch, ApiError, BookingDetail } from "@/lib/api";
import { formatDateTimeWIB, formatIDR } from "@/lib/format";
import { MoviePoster } from "@/components/MoviePoster";

export default function CheckoutPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const [serverOffsetMs, setServerOffsetMs] = useState(0);
  const [remainingSecs, setRemainingSecs] = useState<number | null>(null);
  const [payError, setPayError] = useState("");

  const bookingQuery = useQuery({
    queryKey: ["booking", id],
    queryFn: async () => {
      const res = await apiFetch<{
        booking: BookingDetail;
        server_time: string;
      }>(`/bookings/${id}`);
      const serverMs = new Date(res.server_time).getTime();
      setServerOffsetMs(serverMs - Date.now());
      return res;
    },
  });

  const booking = bookingQuery.data?.booking;

  useEffect(() => {
    if (!booking || booking.status !== "pending") return;

    const tick = () => {
      const nowServer = Date.now() + serverOffsetMs;
      const expMs = new Date(booking.expires_at).getTime();
      const secs = Math.max(0, Math.floor((expMs - nowServer) / 1000));
      setRemainingSecs(secs);
    };

    tick();
    const timer = setInterval(tick, 1000);
    return () => clearInterval(timer);
  }, [booking, serverOffsetMs]);

  const payMutation = useMutation({
    mutationFn: () =>
      apiFetch<{
        mode: string;
        status?: string;
        redirect_url?: string;
      }>(`/bookings/${id}/pay`, {
        method: "POST",
        body: JSON.stringify({}),
      }),
    onSuccess: (res) => {
      if (res.mode === "midtrans" && res.redirect_url) {
        window.location.href = res.redirect_url;
        return;
      }
      router.push(`/bookings/${id}/ticket`);
    },
    onError: async (err) => {
      setPayError(
        err instanceof ApiError ? err.message : "Pembayaran gagal diproses."
      );
      await bookingQuery.refetch();
    },
  });

  const cancelMutation = useMutation({
    mutationFn: () =>
      apiFetch(`/bookings/${id}/cancel`, { method: "POST" }),
    onSuccess: () => {
      bookingQuery.refetch();
    },
  });

  if (bookingQuery.isLoading) {
    return (
      <div
        aria-label="Loading checkout"
        className="mx-auto max-w-4xl px-4 py-12 animate-pulse space-y-4"
      >
        <div className="h-14 rounded-xl bg-[var(--border)]" />
        <div className="h-64 rounded-xl bg-[var(--surface)]" />
      </div>
    );
  }

  if (bookingQuery.isError || !booking) {
    return (
      <div className="mx-auto max-w-xl px-4 py-16 text-center">
        <XCircle className="mx-auto h-10 w-10 text-[var(--status-error)]" />
        <h1 className="mt-3 text-2xl font-bold text-[var(--ink)]">
          Booking tidak ditemukan
        </h1>
        <Link
          href="/history"
          className="mt-5 inline-block rounded-lg bg-[var(--brand-navy)] px-5 py-2 text-sm font-semibold text-[var(--accent-ink)]"
        >
          Lihat Riwayat Pesanan
        </Link>
      </div>
    );
  }

  const isExpired =
    booking.status === "expired" ||
    (booking.status === "pending" && remainingSecs === 0);
  const isPaid = booking.status === "paid";

  const mins = remainingSecs !== null ? Math.floor(remainingSecs / 60) : 0;
  const secs = remainingSecs !== null ? remainingSecs % 60 : 0;
  const countdownText = `${String(mins).padStart(2, "0")}:${String(secs).padStart(2, "0")}`;

  return (
    <div className="pb-16">
      {/* TIX ID Top Full-Width Countdown Strip */}
      {!isPaid && !isExpired && (
        <div className="bg-[var(--brand-navy)] text-[var(--accent-ink)]">
          <div className="mx-auto flex max-w-4xl items-center justify-between px-4 py-3 sm:px-6">
            <span className="inline-flex items-center gap-2 text-xs font-semibold sm:text-sm">
              <Clock className="h-4 w-4" />
              Selesaikan pembayaran sebelum kursi dilepas
            </span>
            <span
              aria-live="polite"
              className="rounded-lg bg-[var(--accent)] px-3 py-1 font-mono text-base font-bold tabular-nums"
            >
              {countdownText}
            </span>
          </div>
        </div>
      )}

      <div className="mx-auto max-w-4xl px-4 pt-8 sm:px-6 space-y-6">
        <h1 className="text-2xl font-bold text-[var(--ink)] sm:text-3xl">
          Ringkasan Order
        </h1>

        {isPaid && (
          <div className="flex flex-col items-center rounded-xl border border-[var(--status-valid-border)] bg-[var(--status-valid-soft)] p-6 text-center">
            <CheckCircle2 className="h-10 w-10 text-[var(--status-valid)]" />
            <p className="mt-2 text-xl font-bold text-[var(--ink)]">
              Pembayaran Berhasil
            </p>
            <p className="mt-1 text-sm text-[var(--ink-muted)]">
              E-Ticket Anda sudah terbit dan siap digunakan di pintu masuk.
            </p>
            <Link
              href={`/bookings/${booking.id}/ticket`}
              className="mt-4 rounded-lg bg-[var(--status-valid)] px-6 py-2.5 text-sm font-bold text-[var(--accent-ink)]"
            >
              Buka E-Ticket QR
            </Link>
          </div>
        )}

        {isExpired && (
          <div className="flex flex-col items-center rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-6 text-center">
            <AlertTriangle className="h-10 w-10 text-[var(--status-error)]" />
            <p className="mt-2 text-xl font-bold text-[var(--ink)]">
              Pesanan Kedaluwarsa
            </p>
            <p className="mt-1 text-sm text-[var(--ink-muted)]">
              Batas waktu 10 menit telah berakhir atau pesanan dibatalkan.
              Kursi telah dikembalikan ke denah studio.
            </p>
            <Link
              href={`/showtimes/${booking.showtime_id}/seats`}
              className="mt-4 rounded-lg bg-[var(--brand-navy)] px-6 py-2.5 text-sm font-bold text-[var(--accent-ink)]"
            >
              Pilih Kursi Lagi
            </Link>
          </div>
        )}

        {payError && (
          <div
            role="alert"
            className="rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-3.5 text-sm text-[var(--status-error)]"
          >
            {payError}
          </div>
        )}

        {/* Two-Column TIX ID Order Receipt */}
        <div className="grid gap-6 md:grid-cols-[1.2fr_1fr] md:items-start">
          {/* Left: Movie & Seat Details */}
          <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 space-y-5">
            <div className="flex gap-4 border-b border-[var(--border)] pb-4">
              <div className="w-20 shrink-0">
                <MoviePoster src={booking.poster_url} title={booking.movie_title} />
              </div>
              <div>
                <p className="font-mono text-[11px] font-semibold text-[var(--ink-subtle)]">
                  {booking.booking_code}
                </p>
                <h2 className="mt-1 text-lg font-bold text-[var(--ink)]">
                  {booking.movie_title}
                </h2>
                <p className="mt-1 text-xs text-[var(--ink-muted)]">
                  {booking.cinema_name} ({booking.city})
                </p>
                <p className="text-xs font-semibold text-[var(--brand-navy)]">
                  {booking.studio_name}
                </p>
                <p className="mt-1 font-mono text-xs font-semibold text-[var(--accent)]">
                  {formatDateTimeWIB(booking.start_time)}
                </p>
              </div>
            </div>

            <div className="space-y-2 text-sm">
              <p className="text-xs font-bold uppercase tracking-wider text-[var(--ink-muted)]">
                Kursi Dipesan
              </p>
              {booking.seats.length === 0 ? (
                <p className="text-xs text-[var(--ink-subtle)]">
                  Tidak ada kursi terkunci.
                </p>
              ) : (
                booking.seats.map((s) => (
                  <div
                    key={s.seat_id}
                    className="flex items-center justify-between text-xs sm:text-sm"
                  >
                    <span className="font-mono font-semibold text-[var(--ink)]">
                      Kursi {s.label}{" "}
                      <span className="font-sans font-normal text-[var(--ink-muted)]">
                        ({s.type === "vip" ? "VIP 1.5x" : "Reguler"})
                      </span>
                    </span>
                    <span className="font-mono font-semibold text-[var(--ink)]">
                      {formatIDR(s.price)}
                    </span>
                  </div>
                ))
              )}
            </div>
          </div>

          {/* Right: Payment Summary & Action */}
          <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 space-y-4">
            <h2 className="text-base font-bold text-[var(--ink)]">
              Detail Pembayaran
            </h2>
            <div className="space-y-2 text-xs text-[var(--ink-muted)] border-b border-[var(--border)] pb-4">
              <div className="flex justify-between">
                <span>Tiket ({booking.seats.length}x)</span>
                <span className="font-mono font-semibold text-[var(--ink)]">
                  {formatIDR(booking.total_price)}
                </span>
              </div>
              <div className="flex justify-between">
                <span>Biaya Layanan</span>
                <span className="font-mono font-semibold text-[var(--status-valid)]">
                  Gratis (Rp 0)
                </span>
              </div>
              <div className="flex justify-between">
                <span>Metode</span>
                <span className="font-semibold text-[var(--ink)]">
                  {process.env.NEXT_PUBLIC_PAYMENT_MODE === "midtrans"
                    ? "Midtrans QRIS / VA"
                    : "Simulasi Instan"}
                </span>
              </div>
            </div>

            <div className="flex items-center justify-between">
              <span className="text-sm font-bold text-[var(--ink)]">
                Total Bayar
              </span>
              <span className="font-mono text-2xl font-bold text-[var(--brand-navy)]">
                {formatIDR(booking.total_price)}
              </span>
            </div>

            {!isPaid && !isExpired && (
              <div className="space-y-2.5 pt-2">
                <button
                  type="button"
                  disabled={payMutation.isPending}
                  onClick={() => payMutation.mutate()}
                  className="flex w-full items-center justify-center gap-2 rounded-lg bg-[var(--brand-navy)] py-3 text-sm font-bold text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)] disabled:opacity-50 cursor-pointer"
                >
                  <CreditCard className="h-4 w-4" />
                  {payMutation.isPending
                    ? "MEMPROSES..."
                    : process.env.NEXT_PUBLIC_PAYMENT_MODE === "midtrans"
                      ? "BAYAR VIA MIDTRANS"
                      : "SIMULASI BAYAR SEKARANG"}
                </button>
                <button
                  type="button"
                  disabled={cancelMutation.isPending}
                  onClick={() => cancelMutation.mutate()}
                  className="w-full rounded-lg border border-[var(--border)] py-2 text-xs font-semibold text-[var(--ink-muted)] hover:bg-[var(--surface-muted)] hover:text-[var(--ink)] cursor-pointer"
                >
                  {cancelMutation.isPending
                    ? "Membatalkan..."
                    : "Batalkan Pesanan"}
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
