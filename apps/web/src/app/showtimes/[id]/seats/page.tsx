"use client";

import { use, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMutation, useQuery } from "@tanstack/react-query";
import {
  ArrowLeft,
  Check,
  Crown,
  Lock,
  X,
  AlertTriangle,
  RefreshCw,
} from "lucide-react";
import {
  apiFetch,
  ApiError,
  BookingDetail,
  SeatMapItem,
  ShowtimeDetail,
} from "@/lib/api";
import { formatDateTimeWIB, formatIDR } from "@/lib/format";
import { useAuth } from "@/components/Providers";

export default function SeatSelectionPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const { user } = useAuth();

  const [selectedIds, setSelectedIds] = useState<number[]>([]);
  const [conflictMsg, setConflictMsg] = useState("");
  const gridRef = useRef<HTMLDivElement>(null);

  const seatMapQuery = useQuery({
    queryKey: ["showtime-seats", id],
    queryFn: () =>
      apiFetch<{
        showtime: ShowtimeDetail;
        seats: SeatMapItem[];
        server_time: string;
      }>(`/showtimes/${id}/seats`),
    refetchInterval: 6000,
  });

  const bookingMutation = useMutation({
    mutationFn: (seatIds: number[]) =>
      apiFetch<{ booking: BookingDetail }>("/bookings", {
        method: "POST",
        body: JSON.stringify({
          showtime_id: Number(id),
          seat_ids: seatIds,
        }),
      }),
    onSuccess: (res) => {
      router.push(`/bookings/${res.booking.id}/checkout`);
    },
    onError: async (err) => {
      if (err instanceof ApiError) {
        if (err.status === 401) {
          router.push(
            `/login?next=${encodeURIComponent(`/showtimes/${id}/seats`)}`
          );
          return;
        }
        setConflictMsg(err.message);
        if (err.status === 409) {
          setSelectedIds([]);
          await seatMapQuery.refetch();
        }
      } else {
        setConflictMsg("Gagal memproses pesanan. Silakan coba lagi.");
      }
    },
  });

  const showtime = seatMapQuery.data?.showtime;
  const seats = useMemo(
    () => seatMapQuery.data?.seats ?? [],
    [seatMapQuery.data]
  );

  const rows = useMemo(() => {
    const map = new Map<string, SeatMapItem[]>();
    for (const s of seats) {
      const list = map.get(s.row_label) ?? [];
      list.push(s);
      map.set(s.row_label, list);
    }
    return Array.from(map.entries());
  }, [seats]);

  const selectedSeats = useMemo(
    () => seats.filter((s) => selectedIds.includes(s.id)),
    [seats, selectedIds]
  );

  const totalPrice = useMemo(
    () => selectedSeats.reduce((acc, s) => acc + s.seat_price, 0),
    [selectedSeats]
  );

  const toggleSeat = (seat: SeatMapItem) => {
    if (seat.status !== "available") return;
    setConflictMsg("");
    setSelectedIds((prev) => {
      if (prev.includes(seat.id)) {
        return prev.filter((x) => x !== seat.id);
      }
      if (prev.length >= 6) {
        setConflictMsg("Maksimal 6 kursi per transaksi.");
        return prev;
      }
      return [...prev, seat.id];
    });
  };

  const handleSeatKeyDown = (
    e: React.KeyboardEvent<HTMLButtonElement>,
    rowIdx: number,
    colIdx: number
  ) => {
    let targetRow = rowIdx;
    let targetCol = colIdx;
    if (e.key === "ArrowRight") targetCol += 1;
    else if (e.key === "ArrowLeft") targetCol -= 1;
    else if (e.key === "ArrowDown") targetRow += 1;
    else if (e.key === "ArrowUp") targetRow -= 1;
    else return;

    e.preventDefault();
    const rowEntry = rows[targetRow];
    if (!rowEntry) return;
    const targetSeat = rowEntry[1][targetCol];
    if (!targetSeat) return;

    const btn = gridRef.current?.querySelector<HTMLButtonElement>(
      `[data-seat-id="${targetSeat.id}"]`
    );
    btn?.focus();
  };

  const handleContinue = () => {
    if (selectedIds.length === 0) return;
    if (!user) {
      router.push(
        `/login?next=${encodeURIComponent(`/showtimes/${id}/seats`)}`
      );
      return;
    }
    bookingMutation.mutate(selectedIds);
  };

  if (seatMapQuery.isLoading) {
    return (
      <div
        aria-label="Loading peta kursi"
        className="mx-auto max-w-5xl px-4 py-12 sm:px-6 animate-pulse space-y-6"
      >
        <div className="h-16 rounded-xl bg-[var(--border)]" />
        <div className="h-96 rounded-xl bg-[var(--surface)]" />
      </div>
    );
  }

  if (seatMapQuery.isError || !showtime) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-20 text-center">
        <p className="text-2xl font-bold text-[var(--ink)]">
          Jadwal tayang tidak ditemukan
        </p>
        <Link
          href="/"
          className="mt-5 inline-flex items-center gap-2 rounded-lg bg-[var(--brand-navy)] px-5 py-2 text-sm font-semibold text-[var(--accent-ink)]"
        >
          <ArrowLeft className="h-4 w-4" />
          Kembali ke Beranda
        </Link>
      </div>
    );
  }

  return (
    <div className="pb-36">
      {/* TIX ID Top Showtime Header Strip */}
      <div className="border-b border-[var(--border)] bg-[var(--surface)]">
        <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 px-4 py-3.5 sm:px-6">
          <div className="flex items-center gap-3">
            <Link
              href={`/movies/${showtime.movie_id}`}
              aria-label="Ganti jadwal tayang"
              className="rounded-lg border border-[var(--border)] p-2 text-[var(--ink-muted)] hover:bg-[var(--surface-muted)] hover:text-[var(--ink)]"
            >
              <ArrowLeft className="h-4 w-4" />
            </Link>
            <div>
              <h1 className="text-base font-bold text-[var(--ink)] sm:text-lg">
                {showtime.movie_title}
              </h1>
              <p className="text-xs text-[var(--ink-muted)]">
                {showtime.cinema_name} ·{" "}
                <span className="font-semibold text-[var(--brand-navy)]">
                  {showtime.studio_name}
                </span>{" "}
                ·{" "}
                <span className="font-mono font-medium text-[var(--ink)]">
                  {formatDateTimeWIB(showtime.start_time)}
                </span>
              </p>
            </div>
          </div>

          <button
            type="button"
            onClick={() => seatMapQuery.refetch()}
            className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] px-3 py-1.5 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--border)] cursor-pointer"
          >
            <RefreshCw
              className={`h-3.5 w-3.5 ${seatMapQuery.isFetching ? "animate-spin" : ""}`}
            />
            Segarkan Kursi
          </button>
        </div>

        {/* TIX ID Legend Strip */}
        <div
          aria-label="Legenda Status Kursi"
          className="border-t border-[var(--border)] bg-[var(--surface-muted)] px-4 py-2.5"
        >
          <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-center gap-4 text-xs text-[var(--ink-muted)]">
            <span className="inline-flex items-center gap-1.5">
              <span className="cinema-seat-btn flex h-5 w-5 items-center justify-center border border-[var(--border-strong)] bg-[var(--surface)] font-mono text-[9px] font-bold text-[var(--ink)]">
                A1
              </span>
              Tersedia
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="cinema-seat-btn flex h-5 w-5 items-center justify-center border border-[var(--brand-navy)] bg-[var(--accent-soft)] text-[var(--brand-navy)]">
                <Crown className="h-3 w-3" />
              </span>
              VIP (1.5x)
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="cinema-seat-btn flex h-5 w-5 items-center justify-center bg-[var(--brand-navy)] text-[var(--accent-ink)]">
                <Check className="h-3 w-3 stroke-[3]" />
              </span>
              Dipilih
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="cinema-seat-btn flex h-5 w-5 items-center justify-center border border-dashed border-[var(--ink-subtle)] bg-[var(--surface)] text-[var(--ink-muted)]">
                <Lock className="h-3 w-3" />
              </span>
              Dikunci Orang Lain
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="cinema-seat-btn seat-sold-pattern flex h-5 w-5 items-center justify-center border border-[var(--border-strong)] text-[var(--ink-subtle)]">
                <X className="h-3 w-3" />
              </span>
              Terjual
            </span>
          </div>
        </div>
      </div>

      <div className="mx-auto max-w-5xl px-4 pt-6 sm:px-6">
        {conflictMsg && (
          <div
            role="alert"
            className="mb-4 flex items-center gap-2.5 rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-3.5 text-sm text-[var(--status-error)]"
          >
            <AlertTriangle className="h-5 w-5 shrink-0" />
            <span>{conflictMsg}</span>
          </div>
        )}

        {/* Auditorium Screen & Seat Grid */}
        <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-4 sm:p-8">
          <div className="mx-auto max-w-xl text-center">
            <div className="tix-screen-bar mx-auto w-4/5" />
            <p className="mt-1.5 font-mono text-[11px] font-bold uppercase tracking-[0.35em] text-[var(--brand-navy)]">
              AREA LAYAR BIOSKOP
            </p>
          </div>

          {seats.length === 0 ? (
            <p className="py-12 text-center text-sm text-[var(--ink-muted)]">
              Denah kursi belum tersedia untuk studio ini.
            </p>
          ) : (
            <div
              ref={gridRef}
              role="grid"
              aria-label="Denah kursi studio"
              className="mt-7 overflow-x-auto pb-2"
            >
              <div className="mx-auto flex w-max flex-col gap-2">
                {rows.map(([rowLabel, rowSeats], rowIdx) => {
                  const midPoint = Math.floor(rowSeats.length / 2);
                  return (
                    <div
                      key={rowLabel}
                      role="row"
                      className="flex items-center gap-1.5"
                    >
                      <span className="w-6 text-center font-mono text-xs font-bold text-[var(--ink-muted)]">
                        {rowLabel}
                      </span>
                      <div className="flex items-center gap-1.5">
                        {rowSeats.map((seat, colIdx) => {
                          const isSelected = selectedIds.includes(seat.id);
                          const isVip = seat.type === "vip";
                          const isDisabled = seat.status === "disabled";
                          const isSold = seat.status === "sold";
                          const isLocked = seat.status === "locked";
                          const isAvail = seat.status === "available";

                          const label = `${seat.row_label}${seat.seat_number}`;
                          const statusDesc = isSelected
                            ? "Dipilih"
                            : isSold
                              ? "Terjual"
                              : isLocked
                                ? "Dikunci"
                                : isDisabled
                                  ? "Nonaktif"
                                  : "Tersedia";

                          return (
                            <div
                              key={seat.id}
                              className={`flex items-center ${colIdx === midPoint ? "ml-4 sm:ml-6" : ""}`}
                            >
                              <button
                                type="button"
                                data-seat-id={seat.id}
                                disabled={!isAvail}
                                aria-pressed={isSelected}
                                aria-label={`Kursi ${label}, ${isVip ? "VIP" : "Reguler"}, ${formatIDR(seat.seat_price)}, status ${statusDesc}`}
                                onClick={() => toggleSeat(seat)}
                                onKeyDown={(e) =>
                                  handleSeatKeyDown(e, rowIdx, colIdx)
                                }
                                title={`${label} (${isVip ? "VIP" : "Reguler"}) - ${formatIDR(seat.seat_price)}`}
                                className={`cinema-seat-btn flex h-9 w-9 sm:h-10 sm:w-10 flex-col items-center justify-center border text-[11px] font-mono font-semibold transition-colors ${
                                  isDisabled
                                    ? "cursor-default border-transparent bg-transparent text-[var(--border-strong)]"
                                    : isSelected
                                      ? "cursor-pointer border-[var(--brand-navy)] bg-[var(--brand-navy)] text-[var(--accent-ink)]"
                                      : isSold
                                        ? "seat-sold-pattern cursor-not-allowed border-[var(--border-strong)] text-[var(--ink-subtle)]"
                                        : isLocked
                                          ? "cursor-not-allowed border-dashed border-[var(--ink-subtle)] bg-[var(--surface-muted)] text-[var(--ink-muted)]"
                                          : isVip
                                            ? "cursor-pointer border-[var(--brand-navy)] bg-[var(--accent-soft)] text-[var(--brand-navy)] hover:bg-[var(--brand-navy)] hover:text-[var(--accent-ink)]"
                                            : "cursor-pointer border-[var(--border-strong)] bg-[var(--surface)] text-[var(--ink)] hover:border-[var(--accent)] hover:bg-[var(--accent-soft)] hover:text-[var(--accent)]"
                                }`}
                              >
                                {isSelected ? (
                                  <Check className="h-4 w-4 stroke-[3]" />
                                ) : isSold ? (
                                  <X className="h-3.5 w-3.5" />
                                ) : isLocked ? (
                                  <Lock className="h-3.5 w-3.5" />
                                ) : isDisabled ? (
                                  "·"
                                ) : (
                                  <>
                                    {isVip && <Crown className="h-2.5 w-2.5" />}
                                    <span className="leading-none">{label}</span>
                                  </>
                                )}
                              </button>
                            </div>
                          );
                        })}
                      </div>
                      <span className="w-6 text-center font-mono text-xs font-bold text-[var(--ink-muted)]">
                        {rowLabel}
                      </span>
                    </div>
                  );
                })}
              </div>
            </div>
          )}

          <p className="mt-4 text-center text-[11px] text-[var(--ink-subtle)]">
            Gunakan tombol panah keyboard untuk berpindah antar kursi dan
            Enter/Spasi untuk memilih (maks. 6 kursi).
          </p>
        </div>
      </div>

      {/* TIX ID Bottom Fixed Order Summary Bar */}
      <div className="fixed inset-x-0 bottom-0 z-30 border-t border-[var(--border)] bg-[var(--surface)] shadow-sm">
        <div className="mx-auto flex max-w-5xl flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-xs font-medium text-[var(--ink-muted)]">
                Kursi ({selectedSeats.length}/6):
              </span>
              {selectedSeats.length === 0 ? (
                <span className="text-xs text-[var(--ink-subtle)]">
                  Klik kursi pada denah di atas
                </span>
              ) : (
                selectedSeats.map((s) => (
                  <button
                    key={s.id}
                    type="button"
                    onClick={() => toggleSeat(s)}
                    className="inline-flex items-center gap-1 rounded-lg bg-[var(--accent-soft)] px-2 py-0.5 font-mono text-xs font-bold text-[var(--brand-navy)] hover:bg-[var(--border)] cursor-pointer"
                  >
                    {s.row_label}
                    {s.seat_number}
                    <X className="h-3 w-3" />
                  </button>
                ))
              )}
            </div>
            <p className="font-mono text-lg font-bold text-[var(--brand-navy)]">
              Total: {formatIDR(totalPrice)}
            </p>
          </div>

          <button
            type="button"
            disabled={selectedIds.length === 0 || bookingMutation.isPending}
            onClick={handleContinue}
            className="rounded-lg bg-[var(--brand-navy)] px-7 py-3 text-sm font-bold tracking-wide text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)] disabled:cursor-not-allowed disabled:opacity-45 transition-colors cursor-pointer"
          >
            {bookingMutation.isPending
              ? "MENGUNCI KURSI..."
              : user
                ? "RINGKASAN ORDER"
                : "MASUK & LANJUTKAN"}
          </button>
        </div>
      </div>
    </div>
  );
}
