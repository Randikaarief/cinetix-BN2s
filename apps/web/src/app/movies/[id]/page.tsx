"use client";

import { use, useEffect, useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import {
  Star,
  Clock,
  Calendar,
  MapPin,
  Play,
  ArrowLeft,
  AlertCircle,
  Armchair,
} from "lucide-react";
import { apiFetch, Cinema, CinemaShowtimeGroup, Movie } from "@/lib/api";
import {
  formatDuration,
  formatIDR,
  formatTimeWIB,
  getTodayWIBDateString,
} from "@/lib/format";
import { MoviePoster } from "@/components/MoviePoster";
import { TrailerDialog } from "@/components/TrailerDialog";
import { AmbientTrailerHero } from "@/components/AmbientTrailerHero";
import { useAuth } from "@/components/Providers";

export default function MovieDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const { selectedCity: globalCity } = useAuth();
  const [selectedCity, setSelectedCity] = useState(globalCity);
  const [selectedDate, setSelectedDate] = useState(getTodayWIBDateString(0));
  const [detailTab, setDetailTab] = useState<"schedules" | "synopsis">(
    "schedules"
  );
  const [trailerOpen, setTrailerOpen] = useState(false);

  useEffect(() => {
    setSelectedCity(globalCity);
  }, [globalCity]);

  const dateOptions = Array.from({ length: 7 }).map((_, idx) => {
    const dateStr = getTodayWIBDateString(idx);
    const d = new Date(`${dateStr}T12:00:00+07:00`);
    const label =
      idx === 0
        ? "Hari Ini"
        : idx === 1
          ? "Besok"
          : new Intl.DateTimeFormat("id-ID", {
              timeZone: "Asia/Jakarta",
              weekday: "short",
            }).format(d);
    const sub = new Intl.DateTimeFormat("id-ID", {
      timeZone: "Asia/Jakarta",
      day: "numeric",
      month: "short",
    }).format(d);
    return { dateStr, label, sub };
  });

  const movieQuery = useQuery({
    queryKey: ["movie", id],
    queryFn: () => apiFetch<{ movie: Movie }>(`/movies/${id}`),
  });

  const cinemasQuery = useQuery({
    queryKey: ["cinemas"],
    queryFn: () => apiFetch<{ cinemas: Cinema[]; cities: string[] }>("/cinemas"),
  });

  const showtimesQuery = useQuery({
    queryKey: ["movie-showtimes", id, selectedCity, selectedDate],
    queryFn: () => {
      const qs = new URLSearchParams();
      if (selectedCity) qs.set("city", selectedCity);
      if (selectedDate) qs.set("date", selectedDate);
      return apiFetch<{ cinemas: CinemaShowtimeGroup[] }>(
        `/movies/${id}/showtimes?${qs.toString()}`
      );
    },
  });

  const movie = movieQuery.data?.movie;
  const cities = cinemasQuery.data?.cities ?? ["Jakarta", "Bandung", "Surabaya"];
  const groups = showtimesQuery.data?.cinemas ?? [];

  if (movieQuery.isLoading) {
    return (
      <div
        aria-label="Loading detail film"
        className="mx-auto max-w-6xl px-4 py-12 sm:px-6 animate-pulse space-y-6"
      >
        <div className="h-64 rounded-xl bg-[var(--surface-muted)]" />
        <div className="h-64 rounded-xl bg-[var(--surface)]" />
      </div>
    );
  }

  if (movieQuery.isError || !movie) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-20 text-center">
        <AlertCircle className="mx-auto h-10 w-10 text-[var(--status-error)]" />
        <h1 className="mt-4 text-2xl font-bold text-[var(--ink)]">
          Film tidak ditemukan
        </h1>
        <Link
          href="/"
          className="mt-6 inline-flex items-center gap-2 rounded-lg bg-[var(--brand-navy)] px-5 py-2 text-sm font-semibold text-[var(--accent-ink)]"
        >
          <ArrowLeft className="h-4 w-4" />
          Kembali ke Beranda
        </Link>
      </div>
    );
  }

  return (
    <div className="pb-16">
      {/* Full-Bleed Muted Autoplay Trailer Banner for Selected Movie */}
      <AmbientTrailerHero
        title={movie.title}
        backdropUrl={movie.backdrop_url}
        fallbackBackdropUrl={movie.poster_url}
        trailerKey={movie.trailer_key}
        onWatchWithSound={() => setTrailerOpen(true)}
      >
        <div className="mx-auto max-w-6xl px-4 pb-16 pt-6 sm:px-6 sm:pb-20 sm:pt-8">
          <Link
            href="/"
            className="inline-flex items-center gap-1.5 text-xs font-semibold opacity-90 hover:opacity-100"
          >
            <ArrowLeft className="h-4 w-4" />
            Kembali ke Daftar Film
          </Link>

          <div className="mt-6 flex flex-col gap-5 sm:flex-row sm:items-end">
            <div className="hidden w-36 shrink-0 sm:block">
              <MoviePoster src={movie.poster_url} title={movie.title} priority />
            </div>

            <div className="max-w-2xl space-y-3">
              <div className="flex flex-wrap items-center gap-2">
                <span className="rounded-lg bg-[var(--accent)] px-2.5 py-0.5 font-mono text-[11px] font-bold uppercase text-[var(--accent-ink)]">
                  {movie.status === "coming_soon"
                    ? "Akan Datang"
                    : "Sedang Tayang"}
                </span>
                {movie.release_date && (
                  <span className="inline-flex items-center gap-1 font-mono text-xs opacity-90">
                    <Calendar className="h-3.5 w-3.5" />
                    {movie.release_date}
                  </span>
                )}
              </div>

              <h1 className="text-3xl font-bold tracking-tight sm:text-4xl lg:text-5xl">
                {movie.title}
              </h1>

              <div className="flex flex-wrap items-center gap-4 font-mono text-xs sm:text-sm">
                <span className="inline-flex items-center gap-1.5 font-bold">
                  <Star className="h-4 w-4 fill-current text-[var(--accent)]" />
                  {movie.rating.toFixed(1)} / 10
                </span>
                <span className="inline-flex items-center gap-1.5 opacity-90">
                  <Clock className="h-4 w-4" />
                  {movie.duration_mins} menit ({formatDuration(movie.duration_mins)})
                </span>
              </div>

              <p className="text-xs leading-relaxed opacity-90 sm:text-sm line-clamp-3">
                {movie.overview || "Sinopsis belum tersedia."}
              </p>

              {movie.trailer_key && (
                <button
                  type="button"
                  onClick={() => setTrailerOpen(true)}
                  className="inline-flex items-center gap-2 rounded-lg bg-[var(--accent)] px-4 py-2 text-xs font-bold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)] cursor-pointer sm:text-sm"
                >
                  <Play className="h-4 w-4" />
                  Tonton Trailer (Suara)
                </button>
              )}
            </div>
          </div>
        </div>
      </AmbientTrailerHero>

      {/* Overlapping TIX ID Schedule & Synopsis Card */}
      <section className="relative z-20 mx-auto -mt-8 max-w-6xl px-4 sm:px-6">
        <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 sm:p-6 shadow-sm">
          {/* Two-Tab Switcher: JADWAL vs SINOPSIS */}
          <div
            role="tablist"
            aria-label="Detail Film Tabs"
            className="flex border-b border-[var(--border)]"
          >
            <button
              type="button"
              role="tab"
              aria-selected={detailTab === "schedules"}
              onClick={() => setDetailTab("schedules")}
              className={`border-b-2 px-5 py-2.5 text-sm font-bold transition-colors cursor-pointer ${
                detailTab === "schedules"
                  ? "border-[var(--brand-navy)] text-[var(--brand-navy)]"
                  : "border-transparent text-[var(--ink-muted)] hover:text-[var(--ink)]"
              }`}
            >
              JADWAL TAYANG
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={detailTab === "synopsis"}
              onClick={() => setDetailTab("synopsis")}
              className={`border-b-2 px-5 py-2.5 text-sm font-bold transition-colors cursor-pointer ${
                detailTab === "synopsis"
                  ? "border-[var(--brand-navy)] text-[var(--brand-navy)]"
                  : "border-transparent text-[var(--ink-muted)] hover:text-[var(--ink)]"
              }`}
            >
              SINOPSIS
            </button>
          </div>

          {detailTab === "synopsis" ? (
            <div className="pt-5 text-sm leading-relaxed text-[var(--ink-muted)] sm:text-base">
              <p>{movie.overview || "Sinopsis belum tersedia."}</p>
            </div>
          ) : (
            <div className="pt-5 space-y-5">
              {/* Date Strip & City Selector */}
              <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                <div className="flex gap-2 overflow-x-auto pb-1">
                  {dateOptions.map((d) => {
                    const active = selectedDate === d.dateStr;
                    return (
                      <button
                        key={d.dateStr}
                        type="button"
                        onClick={() => setSelectedDate(d.dateStr)}
                        className={`flex min-w-[82px] flex-col items-center rounded-lg border px-3 py-2 text-center transition-colors cursor-pointer ${
                          active
                            ? "border-[var(--brand-navy)] bg-[var(--brand-navy)] text-[var(--accent-ink)]"
                            : "border-[var(--border)] bg-[var(--surface-muted)] text-[var(--ink-muted)] hover:text-[var(--ink)]"
                        }`}
                      >
                        <span className="text-xs font-bold">{d.label}</span>
                        <span className="mt-0.5 font-mono text-[11px]">
                          {d.sub}
                        </span>
                      </button>
                    );
                  })}
                </div>

                <div className="flex items-center gap-2 shrink-0">
                  <MapPin className="h-4 w-4 text-[var(--accent)]" />
                  <label htmlFor="city-select" className="sr-only">
                    Pilih Kota
                  </label>
                  <select
                    id="city-select"
                    value={selectedCity}
                    onChange={(e) => setSelectedCity(e.target.value)}
                    className="rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3.5 py-2 text-xs font-semibold text-[var(--ink)] focus:border-[var(--accent)] focus:outline-none"
                  >
                    <option value="">Semua Kota</option>
                    {cities.map((c) => (
                      <option key={c} value={c}>
                        {c}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              {/* Showtimes List */}
              <div className="space-y-4">
                {showtimesQuery.isLoading && (
                  <div className="space-y-3">
                    {[1, 2].map((i) => (
                      <div
                        key={i}
                        className="h-32 animate-pulse rounded-xl border border-[var(--border)] bg-[var(--surface-muted)]"
                      />
                    ))}
                  </div>
                )}

                {showtimesQuery.isError && (
                  <div className="rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-6 text-center text-sm text-[var(--status-error)]">
                    Gagal memuat jadwal tayang. Silakan muat ulang halaman.
                  </div>
                )}

                {!showtimesQuery.isLoading &&
                  !showtimesQuery.isError &&
                  groups.length === 0 && (
                    <div className="rounded-xl border border-[var(--border)] bg-[var(--surface-muted)] px-6 py-10 text-center">
                      <p className="text-base font-bold text-[var(--ink)]">
                        Belum ada jadwal tersedia pada tanggal ini
                      </p>
                      <p className="mt-1 text-xs text-[var(--ink-muted)]">
                        Coba pilih tanggal atau kota lainnya.
                      </p>
                    </div>
                  )}

                {groups.map((cinema) => (
                  <article
                    key={cinema.cinema_id}
                    className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-4 sm:p-5"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border)] pb-3">
                      <div>
                        <h3 className="text-lg font-bold text-[var(--ink)]">
                          {cinema.cinema_name}
                        </h3>
                        <p className="text-xs text-[var(--ink-muted)]">
                          {cinema.address}
                        </p>
                      </div>
                      <span className="rounded-full bg-[var(--accent-soft)] px-3 py-0.5 text-xs font-bold text-[var(--accent)]">
                        {cinema.city}
                      </span>
                    </div>

                    <div className="mt-4 space-y-4">
                      {cinema.studios.map((studio) => (
                        <div key={studio.studio_id} className="space-y-2">
                          <div className="flex items-center justify-between text-xs">
                            <span className="font-bold uppercase tracking-wider text-[var(--brand-navy)]">
                              {studio.studio_name}
                            </span>
                            <span className="font-mono font-semibold text-[var(--ink)]">
                              {formatIDR(studio.showtimes[0]?.price ?? 0)}
                            </span>
                          </div>
                          <div className="flex flex-wrap gap-2">
                            {studio.showtimes.map((st) => {
                              const soldOut = st.available_seats <= 0;
                              if (soldOut) {
                                return (
                                  <span
                                    key={st.id}
                                    aria-disabled="true"
                                    className="flex cursor-not-allowed flex-col items-center rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] px-3.5 py-2 opacity-50"
                                  >
                                    <span className="font-mono text-sm font-bold text-[var(--ink-muted)]">
                                      {formatTimeWIB(st.start_time)}
                                    </span>
                                    <span className="mt-0.5 text-[10px] text-[var(--ink-subtle)]">
                                      Penuh
                                    </span>
                                  </span>
                                );
                              }
                              return (
                                <Link
                                  key={st.id}
                                  href={`/showtimes/${st.id}/seats`}
                                  className="group flex flex-col items-center rounded-lg border border-[var(--border-strong)] bg-[var(--surface)] px-4 py-2 transition-colors hover:border-[var(--brand-navy)] hover:bg-[var(--brand-navy)]"
                                >
                                  <span className="font-mono text-sm font-bold text-[var(--ink)] group-hover:text-[var(--accent-ink)]">
                                    {formatTimeWIB(st.start_time)}
                                  </span>
                                  <span className="mt-0.5 inline-flex items-center gap-1 text-[10px] font-medium text-[var(--ink-muted)] group-hover:text-[var(--accent-ink)]">
                                    <Armchair className="h-3 w-3" />
                                    {st.available_seats} kursi
                                  </span>
                                </Link>
                              );
                            })}
                          </div>
                        </div>
                      ))}
                    </div>
                  </article>
                ))}
              </div>
            </div>
          )}
        </div>
      </section>

      <TrailerDialog
        open={trailerOpen}
        onClose={() => setTrailerOpen(false)}
        title={movie.title}
        trailerKey={movie.trailer_key}
      />
    </div>
  );
}
