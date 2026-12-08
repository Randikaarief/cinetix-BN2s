"use client";

import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Trash2, AlertTriangle, Clock } from "lucide-react";
import { AdminGuard } from "@/components/AdminGuard";
import { AdminSubNav } from "@/components/AdminSubNav";
import { apiFetch, ApiError, Cinema, Movie, Studio } from "@/lib/api";
import { formatDateTimeWIB, formatIDR, getTodayWIBDateString } from "@/lib/format";

interface AdminShowtime {
  id: number;
  movie_id: number;
  movie_title: string;
  studio_id: number;
  studio_name: string;
  cinema_id: number;
  cinema_name: string;
  city: string;
  start_time: string;
  end_time: string;
  price: number;
  paid_count: number;
}

export default function AdminShowtimesPage() {
  const qc = useQueryClient();
  const [movieId, setMovieId] = useState("");
  const [cinemaId, setCinemaId] = useState("");
  const [studioId, setStudioId] = useState("");
  const [dateInput, setDateInput] = useState(getTodayWIBDateString(0));
  const [timeInput, setTimeInput] = useState("19:00");
  const [price, setPrice] = useState(55000);
  const [conflictMsg, setConflictMsg] = useState("");
  const [successMsg, setSuccessMsg] = useState("");

  const moviesQuery = useQuery({
    queryKey: ["movies", "all"],
    queryFn: () => apiFetch<{ movies: Movie[] }>("/movies?status=all&limit=50"),
  });

  const cinemasQuery = useQuery({
    queryKey: ["cinemas"],
    queryFn: () => apiFetch<{ cinemas: Cinema[] }>("/cinemas"),
  });

  const studiosQuery = useQuery({
    queryKey: ["admin-studios", cinemaId],
    queryFn: () =>
      apiFetch<{ studios: Studio[] }>(`/admin/cinemas/${cinemaId}/studios`),
    enabled: Boolean(cinemaId),
  });

  const showtimesQuery = useQuery({
    queryKey: ["admin-showtimes"],
    queryFn: () =>
      apiFetch<{ showtimes: AdminShowtime[] }>("/admin/showtimes"),
  });

  const selectedMovie = useMemo(
    () => (moviesQuery.data?.movies ?? []).find((m) => String(m.id) === movieId),
    [moviesQuery.data, movieId]
  );

  const previewEndWIB = useMemo(() => {
    if (!selectedMovie || !dateInput || !timeInput) return "";
    const start = new Date(`${dateInput}T${timeInput}:00+07:00`);
    if (Number.isNaN(start.getTime())) return "";
    const end = new Date(
      start.getTime() + (selectedMovie.duration_mins + 15) * 60_000
    );
    return formatDateTimeWIB(end.toISOString());
  }, [selectedMovie, dateInput, timeInput]);

  const createMutation = useMutation({
    mutationFn: () => {
      const startISO = new Date(
        `${dateInput}T${timeInput}:00+07:00`
      ).toISOString();
      return apiFetch("/admin/showtimes", {
        method: "POST",
        body: JSON.stringify({
          movie_id: Number(movieId),
          studio_id: Number(studioId),
          start_time: startISO,
          price: Number(price),
        }),
      });
    },
    onSuccess: () => {
      setConflictMsg("");
      setSuccessMsg("Jadwal tayang berhasil ditambahkan.");
      qc.invalidateQueries({ queryKey: ["admin-showtimes"] });
    },
    onError: (err) => {
      setSuccessMsg("");
      setConflictMsg(
        err instanceof ApiError ? err.message : "Gagal menyimpan jadwal."
      );
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) =>
      apiFetch(`/admin/showtimes/${id}`, { method: "DELETE" }),
    onSuccess: () => {
      setConflictMsg("");
      setSuccessMsg("Jadwal berhasil dihapus.");
      qc.invalidateQueries({ queryKey: ["admin-showtimes"] });
    },
    onError: (err) => {
      setSuccessMsg("");
      setConflictMsg(
        err instanceof ApiError ? err.message : "Gagal menghapus jadwal."
      );
    },
  });

  const showtimesList = showtimesQuery.data?.showtimes ?? [];

  return (
    <AdminGuard>
      <AdminSubNav />
      <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-[var(--ink)]">
            Kelola Jadwal Tayang (WIB)
          </h1>
          <p className="mt-1 text-sm text-[var(--ink-muted)]">
            Sistem otomatis menghitung jeda bersih-bersih +15 menit dan menolak
            jadwal bentrok (HTTP 409) via PostgreSQL exclusion constraint.
          </p>
        </div>

        {conflictMsg && (
          <div
            role="alert"
            className="flex items-start gap-2.5 rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-4 text-sm text-[var(--status-error)]"
          >
            <AlertTriangle className="h-5 w-5 shrink-0" />
            <span>{conflictMsg}</span>
          </div>
        )}
        {successMsg && (
          <div className="rounded-xl border border-[var(--status-valid-border)] bg-[var(--status-valid-soft)] p-3.5 text-sm text-[var(--status-valid)]">
            {successMsg}
          </div>
        )}

        {/* Create Showtime Form */}
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createMutation.mutate();
          }}
          className="grid gap-4 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 sm:grid-cols-2 lg:grid-cols-3"
        >
          <div>
            <label className="block text-xs font-semibold text-[var(--ink)]">
              Film
            </label>
            <select
              required
              value={movieId}
              onChange={(e) => setMovieId(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--ink)]"
            >
              <option value="">Pilih Film...</option>
              {(moviesQuery.data?.movies ?? []).map((m) => (
                <option key={m.id} value={m.id}>
                  {m.title} ({m.duration_mins} mnt)
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-xs font-semibold text-[var(--ink)]">
              Cabang Bioskop
            </label>
            <select
              required
              value={cinemaId}
              onChange={(e) => {
                setCinemaId(e.target.value);
                setStudioId("");
              }}
              className="mt-1 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--ink)]"
            >
              <option value="">Pilih Cabang...</option>
              {(cinemasQuery.data?.cinemas ?? []).map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name} ({c.city})
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-xs font-semibold text-[var(--ink)]">
              Studio
            </label>
            <select
              required
              disabled={!cinemaId}
              value={studioId}
              onChange={(e) => setStudioId(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--ink)] disabled:opacity-50"
            >
              <option value="">Pilih Studio...</option>
              {(studiosQuery.data?.studios ?? []).map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name} ({s.total_rows}x{s.total_cols})
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-xs font-semibold text-[var(--ink)]">
              Tanggal (WIB)
            </label>
            <input
              type="date"
              required
              value={dateInput}
              onChange={(e) => setDateInput(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--ink)]"
            />
          </div>

          <div>
            <label className="block text-xs font-semibold text-[var(--ink)]">
              Jam Mulai (WIB)
            </label>
            <input
              type="time"
              required
              value={timeInput}
              onChange={(e) => setTimeInput(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--ink)]"
            />
          </div>

          <div>
            <label className="block text-xs font-semibold text-[var(--ink)]">
              Harga Tiket Reguler (IDR)
            </label>
            <input
              type="number"
              min={10000}
              step={5000}
              required
              value={price}
              onChange={(e) => setPrice(Number(e.target.value))}
              className="mt-1 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--ink)]"
            />
          </div>

          <div className="sm:col-span-2 lg:col-span-3 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between border-t border-[var(--border)] pt-3">
            <p className="inline-flex items-center gap-1.5 text-xs text-[var(--ink-muted)]">
              <Clock className="h-4 w-4 text-[var(--accent)]" />
              {previewEndWIB
                ? `Perkiraan selesai (termasuk 15m bersih-bersih): ${previewEndWIB}`
                : "Pilih film dan jam untuk melihat perkiraan selesai."}
            </p>
            <button
              type="submit"
              disabled={createMutation.isPending}
              className="inline-flex items-center justify-center gap-1.5 rounded-lg bg-[var(--accent)] px-6 py-2.5 text-xs font-semibold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)] cursor-pointer"
            >
              <Plus className="h-4 w-4" />
              {createMutation.isPending ? "Menyimpan..." : "Tambah Jadwal"}
            </button>
          </div>
        </form>

        {/* Showtimes Table */}
        <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 overflow-x-auto">
          {showtimesQuery.isLoading ? (
            <div
              aria-label="Loading jadwal tayang"
              className="h-40 animate-pulse rounded-xl bg-[var(--surface-muted)]"
            />
          ) : showtimesQuery.isError ? (
            <p className="text-sm text-[var(--status-error)]">
              Gagal memuat daftar jadwal.
            </p>
          ) : showtimesList.length === 0 ? (
            <p className="py-8 text-center text-sm text-[var(--ink-muted)]">
              Belum ada jadwal tayang.
            </p>
          ) : (
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[var(--border)] text-[var(--ink-muted)]">
                  <th className="py-2.5 pr-4">Film</th>
                  <th className="py-2.5 pr-4">Cabang & Studio</th>
                  <th className="py-2.5 pr-4">Mulai (WIB)</th>
                  <th className="py-2.5 pr-4">Selesai (+15m)</th>
                  <th className="py-2.5 pr-4">Harga</th>
                  <th className="py-2.5 pr-4">Paid</th>
                  <th className="py-2.5">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border)]">
                {showtimesList.map((st) => (
                  <tr key={st.id}>
                    <td className="py-3 pr-4 font-semibold text-[var(--ink)]">
                      {st.movie_title}
                    </td>
                    <td className="py-3 pr-4 text-[var(--ink-muted)]">
                      {st.cinema_name} ·{" "}
                      <span className="font-semibold text-[var(--accent)]">
                        {st.studio_name}
                      </span>
                    </td>
                    <td className="py-3 pr-4 font-mono text-[var(--ink)]">
                      {formatDateTimeWIB(st.start_time)}
                    </td>
                    <td className="py-3 pr-4 font-mono text-[var(--ink-muted)]">
                      {formatDateTimeWIB(st.end_time)}
                    </td>
                    <td className="py-3 pr-4 font-mono font-semibold text-[var(--ink)]">
                      {formatIDR(st.price)}
                    </td>
                    <td className="py-3 pr-4 font-mono">{st.paid_count}</td>
                    <td className="py-3">
                      <button
                        type="button"
                        onClick={() => deleteMutation.mutate(st.id)}
                        title={
                          st.paid_count > 0
                            ? "Jadwal berbayar tidak dapat dihapus"
                            : "Hapus jadwal"
                        }
                        className="rounded-lg p-1.5 text-[var(--status-error)] hover:bg-[var(--status-error-soft)] cursor-pointer"
                      >
                        <Trash2 className="h-4 w-4" />
                      </button>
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
