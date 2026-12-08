"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import {
  TrendingUp,
  Ticket,
  CalendarClock,
  Percent,
  Building2,
  QrCode,
  RefreshCw,
  AlertCircle,
} from "lucide-react";
import { AdminGuard } from "@/components/AdminGuard";
import { AdminSubNav } from "@/components/AdminSubNav";
import { apiFetch } from "@/lib/api";
import { formatDateTimeWIB, formatIDR } from "@/lib/format";

interface SummaryReport {
  summary: {
    total_revenue: number;
    paid_bookings: number;
    tickets_sold: number;
    active_showtimes: number;
    occupancy_rate: number;
  };
  daily_sales: { date: string; bookings_count: number; revenue: number }[];
  top_movies: {
    movie_id: number;
    title: string;
    bookings_count: number;
    tickets_sold: number;
    revenue: number;
  }[];
  recent_bookings: {
    id: number;
    booking_code: string;
    customer_name: string;
    movie_title: string;
    total_price: number;
    status: string;
    is_used: boolean;
    created_at: string;
  }[];
}

export default function AdminDashboardPage() {
  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ["admin-report-summary"],
    queryFn: () => apiFetch<SummaryReport>("/admin/reports/summary"),
  });

  const maxDailyRev = Math.max(
    1,
    ...(data?.daily_sales.map((d) => d.revenue) ?? [1])
  );

  return (
    <AdminGuard>
      <AdminSubNav />
      <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 space-y-8">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-3xl font-bold text-[var(--ink)]">
              Operasional Bioskop CineTix
            </h1>
            <p className="mt-1 text-sm text-[var(--ink-muted)]">
              Ringkasan penjualan harian, okupansi kursi, dan pintasan manajemen
              bioskop.
            </p>
          </div>

          <div className="flex flex-wrap gap-2">
            <Link
              href="/admin/checkin"
              className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--accent)] px-4 py-2 text-xs font-semibold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)]"
            >
              <QrCode className="h-4 w-4" />
              Scan Check-in
            </Link>
            <Link
              href="/admin/showtimes"
              className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-4 py-2 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)]"
            >
              <CalendarClock className="h-4 w-4" />
              Kelola Jadwal
            </Link>
            <Link
              href="/admin/cinemas"
              className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-4 py-2 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)]"
            >
              <Building2 className="h-4 w-4" />
              Bioskop & Studio
            </Link>
            <Link
              href="/admin/movies"
              className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-4 py-2 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)]"
            >
              <RefreshCw className="h-4 w-4" />
              Sinkron TMDB
            </Link>
          </div>
        </div>

        {isError && (
          <div className="flex items-center justify-between rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-4 text-sm text-[var(--status-error)]">
            <span className="inline-flex items-center gap-2">
              <AlertCircle className="h-4 w-4" />
              Gagal memuat laporan operasional.
            </span>
            <button
              type="button"
              onClick={() => refetch()}
              className="rounded-lg bg-[var(--surface)] px-3 py-1 text-xs font-semibold text-[var(--ink)] border border-[var(--border)] cursor-pointer"
            >
              Coba Lagi
            </button>
          </div>
        )}

        {/* KPI Cards */}
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5">
            <div className="flex items-center justify-between text-[var(--ink-muted)]">
              <span className="text-xs font-semibold">Pendapatan Tiket</span>
              <TrendingUp className="h-4 w-4 text-[var(--accent)]" />
            </div>
            <p className="mt-3 font-mono text-2xl font-bold text-[var(--ink)]">
              {isLoading ? "Memuat..." : formatIDR(data?.summary.total_revenue ?? 0)}
            </p>
            <p className="mt-1 text-xs text-[var(--ink-muted)]">
              Dari {data?.summary.paid_bookings ?? 0} transaksi lunas
            </p>
          </div>

          <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5">
            <div className="flex items-center justify-between text-[var(--ink-muted)]">
              <span className="text-xs font-semibold">Tiket Terjual</span>
              <Ticket className="h-4 w-4 text-[var(--accent)]" />
            </div>
            <p className="mt-3 font-mono text-2xl font-bold text-[var(--ink)]">
              {isLoading ? "Memuat..." : data?.summary.tickets_sold ?? 0}
            </p>
            <p className="mt-1 text-xs text-[var(--ink-muted)]">
              Kursi terkonfirmasi
            </p>
          </div>

          <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5">
            <div className="flex items-center justify-between text-[var(--ink-muted)]">
              <span className="text-xs font-semibold">Okupansi Studio</span>
              <Percent className="h-4 w-4 text-[var(--accent)]" />
            </div>
            <p className="mt-3 font-mono text-2xl font-bold text-[var(--ink)]">
              {isLoading
                ? "Memuat..."
                : `${(data?.summary.occupancy_rate ?? 0).toFixed(2)}%`}
            </p>
            <p className="mt-1 text-xs text-[var(--ink-muted)]">
              Rasio kursi terjual vs kapasitas
            </p>
          </div>

          <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5">
            <div className="flex items-center justify-between text-[var(--ink-muted)]">
              <span className="text-xs font-semibold">Jadwal Mendatang</span>
              <CalendarClock className="h-4 w-4 text-[var(--accent)]" />
            </div>
            <p className="mt-3 font-mono text-2xl font-bold text-[var(--ink)]">
              {isLoading ? "Memuat..." : data?.summary.active_showtimes ?? 0}
            </p>
            <p className="mt-1 text-xs text-[var(--ink-muted)]">
              Slot aktif di semua studio
            </p>
          </div>
        </div>

        <div className="grid gap-6 lg:grid-cols-2">
          {/* Daily Sales Chart */}
          <section className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6">
            <h2 className="text-lg font-bold text-[var(--ink)]">
              Penjualan Harian (WIB)
            </h2>
            <div className="mt-5 space-y-3">
              {(data?.daily_sales ?? []).length === 0 ? (
                <p className="text-sm text-[var(--ink-muted)]">
                  Belum ada data penjualan 7 hari terakhir (empty).
                </p>
              ) : (
                data?.daily_sales.map((d) => (
                  <div key={d.date} className="space-y-1">
                    <div className="flex justify-between text-xs">
                      <span className="font-mono font-medium text-[var(--ink)]">
                        {d.date}
                      </span>
                      <span className="font-mono font-semibold text-[var(--accent)]">
                        {formatIDR(d.revenue)} ({d.bookings_count} order)
                      </span>
                    </div>
                    <div className="h-2.5 w-full overflow-hidden rounded-full bg-[var(--surface-muted)]">
                      <div
                        className="h-full rounded-full bg-[var(--accent)]"
                        style={{
                          width: `${Math.max(6, (d.revenue / maxDailyRev) * 100)}%`,
                        }}
                      />
                    </div>
                  </div>
                ))
              )}
            </div>
          </section>

          {/* Top Movies */}
          <section className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6">
            <h2 className="text-lg font-bold text-[var(--ink)]">
              Film Terlaris
            </h2>
            <div className="mt-4 divide-y divide-[var(--border)]">
              {(data?.top_movies ?? []).length === 0 ? (
                <p className="text-sm text-[var(--ink-muted)]">
                  Belum ada transaksi lunas.
                </p>
              ) : (
                data?.top_movies.map((m) => (
                  <div
                    key={m.movie_id}
                    className="flex items-center justify-between py-3 text-sm"
                  >
                    <div>
                      <p className="font-semibold text-[var(--ink)]">
                        {m.title}
                      </p>
                      <p className="text-xs text-[var(--ink-muted)]">
                        {m.tickets_sold} tiket · {m.bookings_count} transaksi
                      </p>
                    </div>
                    <span className="font-mono font-semibold text-[var(--accent)]">
                      {formatIDR(m.revenue)}
                    </span>
                  </div>
                ))
              )}
            </div>
          </section>
        </div>

        {/* Recent Bookings Table */}
        <section className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6">
          <h2 className="text-lg font-bold text-[var(--ink)]">
            Transaksi Terbaru
          </h2>
          <div className="mt-4 overflow-x-auto">
            {data?.recent_bookings.length === 0 ? (
              <p className="py-6 text-center text-sm text-[var(--ink-muted)]">
                Belum ada transaksi tercatat.
              </p>
            ) : (
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="border-b border-[var(--border)] text-[var(--ink-muted)]">
                    <th className="py-2.5 pr-4">Kode</th>
                    <th className="py-2.5 pr-4">Pelanggan</th>
                    <th className="py-2.5 pr-4">Film</th>
                    <th className="py-2.5 pr-4">Status</th>
                    <th className="py-2.5 pr-4">Total</th>
                    <th className="py-2.5">Waktu</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--border)]">
                  {(data?.recent_bookings ?? []).map((rb) => (
                    <tr key={rb.id}>
                      <td className="py-3 pr-4 font-mono font-semibold text-[var(--ink)]">
                        {rb.booking_code}
                      </td>
                      <td className="py-3 pr-4 text-[var(--ink)]">
                        {rb.customer_name}
                      </td>
                      <td className="py-3 pr-4 text-[var(--ink-muted)]">
                        {rb.movie_title}
                      </td>
                      <td className="py-3 pr-4">
                        <span
                          className={`rounded-full px-2.5 py-0.5 font-mono text-[10px] font-semibold uppercase ${
                            rb.status === "paid"
                              ? "bg-[var(--status-valid-soft)] text-[var(--status-valid)]"
                              : rb.status === "pending"
                                ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                                : "bg-[var(--surface-muted)] text-[var(--ink-muted)]"
                          }`}
                        >
                          {rb.status}
                          {rb.is_used ? " · CHECK-IN" : ""}
                        </span>
                      </td>
                      <td className="py-3 pr-4 font-mono font-semibold text-[var(--ink)]">
                        {formatIDR(rb.total_price)}
                      </td>
                      <td className="py-3 font-mono text-[var(--ink-muted)]">
                        {formatDateTimeWIB(rb.created_at)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </section>
      </div>
    </AdminGuard>
  );
}
