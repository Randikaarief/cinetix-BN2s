"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { RefreshCw, Star, Clock } from "lucide-react";
import { AdminGuard } from "@/components/AdminGuard";
import { AdminSubNav } from "@/components/AdminSubNav";
import { apiFetch, ApiError, Movie } from "@/lib/api";
import { formatDateTimeWIB } from "@/lib/format";

export default function AdminMoviesSyncPage() {
  const qc = useQueryClient();
  const [syncNotice, setSyncNotice] = useState("");
  const [syncError, setSyncError] = useState("");

  const moviesQuery = useQuery({
    queryKey: ["movies", "all"],
    queryFn: () => apiFetch<{ movies: Movie[] }>("/movies?status=all&limit=50"),
  });

  const syncMutation = useMutation({
    mutationFn: () =>
      apiFetch<{ synced_count: number; source: string; message: string }>(
        "/admin/movies/sync",
        { method: "POST" }
      ),
    onSuccess: (res) => {
      setSyncError("");
      setSyncNotice(res.message);
      qc.invalidateQueries({ queryKey: ["movies"] });
    },
    onError: (err) => {
      setSyncNotice("");
      setSyncError(
        err instanceof ApiError ? err.message : "Gagal sinkronisasi TMDB."
      );
    },
  });

  const movies = moviesQuery.data?.movies ?? [];

  return (
    <AdminGuard>
      <AdminSubNav />
      <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 space-y-6">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-3xl font-bold text-[var(--ink)]">
              Sinkronisasi Katalog Film TMDB
            </h1>
            <p className="mt-1 text-sm text-[var(--ink-muted)]">
              Data film disimpan lokal di tabel PostgreSQL `movies` agar
              performa tetap cepat dan tidak memanggil TMDB di setiap request.
            </p>
          </div>
          <button
            type="button"
            disabled={syncMutation.isPending}
            onClick={() => syncMutation.mutate()}
            className="inline-flex items-center gap-2 rounded-lg bg-[var(--accent)] px-5 py-2.5 text-xs font-bold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)] disabled:opacity-50 cursor-pointer"
          >
            <RefreshCw
              className={`h-4 w-4 ${syncMutation.isPending ? "animate-spin" : ""}`}
            />
            {syncMutation.isPending
              ? "Menyinkronkan..."
              : "Sinkron TMDB Sekarang"}
          </button>
        </div>

        {syncNotice && (
          <div className="rounded-xl border border-[var(--status-valid-border)] bg-[var(--status-valid-soft)] p-3.5 text-sm text-[var(--status-valid)]">
            {syncNotice}
          </div>
        )}
        {syncError && (
          <div className="rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-3.5 text-sm text-[var(--status-error)]">
            {syncError}
          </div>
        )}

        <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 overflow-x-auto">
          {moviesQuery.isLoading ? (
            <div
              aria-label="Loading katalog film"
              className="h-40 animate-pulse rounded-xl bg-[var(--surface-muted)]"
            />
          ) : moviesQuery.isError ? (
            <p className="text-sm text-[var(--status-error)]">
              Gagal memuat katalog film.
            </p>
          ) : movies.length === 0 ? (
            <p className="py-8 text-center text-sm text-[var(--ink-muted)]">
              Belum ada film di katalog.
            </p>
          ) : (
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[var(--border)] text-[var(--ink-muted)]">
                  <th className="py-2.5 pr-4">TMDB ID</th>
                  <th className="py-2.5 pr-4">Judul Film</th>
                  <th className="py-2.5 pr-4">Status</th>
                  <th className="py-2.5 pr-4">Durasi</th>
                  <th className="py-2.5 pr-4">Rating</th>
                  <th className="py-2.5 pr-4">Jadwal Aktif</th>
                  <th className="py-2.5">Terakhir Sinkron</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border)]">
                {movies.map((m) => (
                  <tr key={m.id}>
                    <td className="py-3 pr-4 font-mono text-[var(--ink-muted)]">
                      {m.tmdb_id}
                    </td>
                    <td className="py-3 pr-4 font-semibold text-[var(--ink)]">
                      {m.title}
                    </td>
                    <td className="py-3 pr-4">
                      <span
                        className={`rounded-full px-2.5 py-0.5 font-mono text-[10px] font-semibold uppercase ${
                          m.status === "now_playing"
                            ? "bg-[var(--status-valid-soft)] text-[var(--status-valid)]"
                            : "bg-[var(--accent-soft)] text-[var(--accent)]"
                        }`}
                      >
                        {m.status}
                      </span>
                    </td>
                    <td className="py-3 pr-4 font-mono">
                      <span className="inline-flex items-center gap-1">
                        <Clock className="h-3 w-3 text-[var(--ink-subtle)]" />
                        {m.duration_mins}m
                      </span>
                    </td>
                    <td className="py-3 pr-4 font-mono font-semibold text-[var(--ink)]">
                      <span className="inline-flex items-center gap-1">
                        <Star className="h-3 w-3 fill-[var(--accent)] text-[var(--accent)]" />
                        {m.rating.toFixed(1)}
                      </span>
                    </td>
                    <td className="py-3 pr-4 font-mono">
                      {m.upcoming_showtime_count}
                    </td>
                    <td className="py-3 font-mono text-[var(--ink-muted)]">
                      {formatDateTimeWIB(m.synced_at)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
    </AdminGuard>
  );
}
