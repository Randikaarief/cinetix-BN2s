"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Search,
  Star,
  Clock,
  Play,
  Ticket,
  ChevronLeft,
  ChevronRight,
  MapPin,
  AlertCircle,
  UserCheck,
  ShieldCheck,
} from "lucide-react";
import { apiFetch, Cinema, Movie, User } from "@/lib/api";
import { formatDuration } from "@/lib/format";
import { MoviePoster } from "@/components/MoviePoster";
import { TrailerDialog } from "@/components/TrailerDialog";
import { AmbientTrailerHero } from "@/components/AmbientTrailerHero";
import { useAuth } from "@/components/Providers";

export default function HomePage() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { user, selectedCity } = useAuth();

  const [searchInput, setSearchInput] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [slideIdx, setSlideIdx] = useState(0);
  const [showAllNowPlaying, setShowAllNowPlaying] = useState(false);
  const [trailerMovie, setTrailerMovie] = useState<Movie | null>(null);
  const [demoLoading, setDemoLoading] = useState(false);

  const nowPlayingQuery = useQuery({
    queryKey: ["movies", "now_playing", searchQuery],
    queryFn: () =>
      apiFetch<{ movies: Movie[] }>(
        `/movies?status=now_playing&q=${encodeURIComponent(searchQuery)}&limit=24`
      ),
  });

  const comingSoonQuery = useQuery({
    queryKey: ["movies", "coming_soon", searchQuery],
    queryFn: () =>
      apiFetch<{ movies: Movie[] }>(
        `/movies?status=coming_soon&q=${encodeURIComponent(searchQuery)}&limit=12`
      ),
  });

  const cinemasQuery = useQuery({
    queryKey: ["cinemas", selectedCity],
    queryFn: () =>
      apiFetch<{ cinemas: Cinema[] }>(
        selectedCity
          ? `/cinemas?city=${encodeURIComponent(selectedCity)}`
          : "/cinemas"
      ),
  });

  const nowPlaying = nowPlayingQuery.data?.movies ?? [];
  const comingSoon = comingSoonQuery.data?.movies ?? [];
  const cinemas = cinemasQuery.data?.cinemas ?? [];

  const spotlightMovies = nowPlaying.slice(0, 6);
  const activeSlide =
    spotlightMovies.length > 0
      ? spotlightMovies[slideIdx % spotlightMovies.length]
      : undefined;

  const quickDemoLogin = async (role: "customer" | "admin") => {
    setDemoLoading(true);
    try {
      const res = await apiFetch<{ user: User }>("/auth/demo", {
        method: "POST",
        body: JSON.stringify({ role }),
      });
      queryClient.setQueryData(["auth", "me"], res.user);
      await queryClient.invalidateQueries({ queryKey: ["auth", "me"] });
      if (role === "admin") router.push("/admin");
    } finally {
      setDemoLoading(false);
    }
  };

  const visibleNowPlaying = showAllNowPlaying
    ? nowPlaying
    : nowPlaying.slice(0, 10);

  return (
    <div className="pb-16">
      {/* Full-Bleed Cinematic Hero with Muted Autoplay Trailer */}
      {!searchQuery && activeSlide && (
        <AmbientTrailerHero
          title={activeSlide.title}
          backdropUrl={activeSlide.backdrop_url}
          fallbackBackdropUrl={activeSlide.poster_url}
          trailerKey={activeSlide.trailer_key}
          onWatchWithSound={() => setTrailerMovie(activeSlide)}
        >
          <div className="mx-auto flex min-h-[380px] max-w-7xl flex-col justify-between px-4 py-10 sm:min-h-[440px] sm:px-6 sm:py-12">
            <div className="max-w-2xl space-y-4">
              <div className="inline-flex items-center gap-2 rounded-lg bg-[var(--accent)] px-2.5 py-1 font-mono text-[11px] font-bold uppercase tracking-wider text-[var(--accent-ink)]">
                SEDANG TAYANG
              </div>

              <h1 className="text-3xl font-bold tracking-tight sm:text-5xl">
                {activeSlide.title}
              </h1>

              <div className="flex flex-wrap items-center gap-3 font-mono text-xs sm:text-sm">
                <span className="inline-flex items-center gap-1 font-bold">
                  <Star className="h-4 w-4 fill-current text-[var(--accent)]" />
                  {activeSlide.rating.toFixed(1)}
                </span>
                {activeSlide.release_date && (
                  <span className="opacity-85">
                    {activeSlide.release_date.slice(0, 4)}
                  </span>
                )}
                <span className="inline-flex items-center gap-1 opacity-85">
                  <Clock className="h-3.5 w-3.5" />
                  {formatDuration(activeSlide.duration_mins)}
                </span>
                <span className="opacity-85">
                  · {activeSlide.upcoming_showtime_count} Jadwal WIB
                </span>
              </div>

              <p className="text-sm leading-relaxed opacity-90 sm:text-base line-clamp-3">
                {activeSlide.overview}
              </p>

              <div className="flex flex-wrap items-center gap-3 pt-1">
                <Link
                  href={`/movies/${activeSlide.id}`}
                  className="inline-flex items-center gap-2 rounded-lg bg-[var(--accent)] px-6 py-2.5 text-sm font-bold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)] transition-colors"
                >
                  <Ticket className="h-4 w-4" />
                  Beli Tiket
                </Link>
                {activeSlide.trailer_key && (
                  <button
                    type="button"
                    onClick={() => setTrailerMovie(activeSlide)}
                    className="inline-flex items-center gap-2 rounded-lg border border-white/30 bg-[var(--brand-navy)]/70 px-5 py-2.5 text-sm font-semibold text-[var(--accent-ink)] hover:bg-[var(--brand-navy)] cursor-pointer transition-colors"
                  >
                    <Play className="h-4 w-4" />
                    Tonton Trailer (Suara)
                  </button>
                )}
              </div>
            </div>

            {/* Dot Pagination & Slide Arrows */}
            {spotlightMovies.length > 1 && (
              <div className="mt-8 flex items-center gap-4">
                <div className="flex items-center gap-1.5">
                  {spotlightMovies.map((m, idx) => (
                    <button
                      key={m.id}
                      type="button"
                      aria-label={`Pilih film spotlight ${idx + 1}: ${m.title}`}
                      onClick={() => setSlideIdx(idx)}
                      className={`h-2 rounded-full transition-all cursor-pointer ${
                        idx === slideIdx % spotlightMovies.length
                          ? "w-7 bg-[var(--accent)]"
                          : "w-2 bg-white/40 hover:bg-white/70"
                      }`}
                    />
                  ))}
                </div>
                <div className="flex items-center gap-1">
                  <button
                    type="button"
                    aria-label="Film sebelumnya"
                    onClick={() =>
                      setSlideIdx(
                        (i) =>
                          (i - 1 + spotlightMovies.length) %
                          spotlightMovies.length
                      )
                    }
                    className="rounded-lg border border-white/25 p-1 hover:bg-white/15 cursor-pointer"
                  >
                    <ChevronLeft className="h-4 w-4" />
                  </button>
                  <button
                    type="button"
                    aria-label="Film berikutnya"
                    onClick={() =>
                      setSlideIdx((i) => (i + 1) % spotlightMovies.length)
                    }
                    className="rounded-lg border border-white/25 p-1 hover:bg-white/15 cursor-pointer"
                  >
                    <ChevronRight className="h-4 w-4" />
                  </button>
                </div>
              </div>
            )}
          </div>
        </AmbientTrailerHero>
      )}

      {/* TIX ID Search & Quick Demo Bar */}
      <section className="border-b border-[var(--border)] bg-[var(--surface)]">
        <div className="mx-auto flex max-w-7xl flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <form
            onSubmit={(e) => {
              e.preventDefault();
              setSearchQuery(searchInput.trim());
            }}
            className="relative flex w-full sm:max-w-md items-center"
          >
            <Search className="pointer-events-none absolute left-3.5 h-4 w-4 text-[var(--ink-subtle)]" />
            <input
              type="search"
              value={searchInput}
              onChange={(e) => {
                setSearchInput(e.target.value);
                if (e.target.value === "") setSearchQuery("");
              }}
              placeholder="Cari film yang sedang tayang atau akan datang..."
              aria-label="Cari film"
              className="w-full rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] py-2 pl-10 pr-16 text-sm text-[var(--ink)] placeholder:text-[var(--ink-subtle)] focus:border-[var(--accent)] focus:bg-[var(--surface)] focus:outline-none"
            />
            <button
              type="submit"
              className="absolute right-1.5 rounded-lg bg-[var(--brand-navy)] px-3 py-1 text-xs font-semibold text-[var(--accent-ink)] cursor-pointer"
            >
              Cari
            </button>
          </form>

          {!user && (
            <div className="flex flex-wrap items-center gap-2 text-xs">
              <span className="font-mono uppercase tracking-wider text-[var(--ink-subtle)]">
                Demo 1-Klik:
              </span>
              <button
                type="button"
                disabled={demoLoading}
                onClick={() => quickDemoLogin("customer")}
                className="inline-flex items-center gap-1 rounded-lg bg-[var(--accent-soft)] px-3 py-1.5 font-semibold text-[var(--accent)] hover:bg-[var(--accent)] hover:text-[var(--accent-ink)] transition-colors cursor-pointer"
              >
                <UserCheck className="h-3.5 w-3.5" />
                Pelanggan
              </button>
              <button
                type="button"
                disabled={demoLoading}
                onClick={() => quickDemoLogin("admin")}
                className="inline-flex items-center gap-1 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-1.5 font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)] transition-colors cursor-pointer"
              >
                <ShieldCheck className="h-3.5 w-3.5 text-[var(--brand-navy)]" />
                Admin
              </button>
            </div>
          )}
        </div>
      </section>

      {/* Section 1: Sedang Tayang */}
      <section className="mx-auto max-w-7xl px-4 pt-8 sm:px-6">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-xl font-bold text-[var(--ink)] sm:text-2xl">
              Sedang Tayang
            </h2>
            <p className="text-xs text-[var(--ink-muted)]">
              {selectedCity
                ? `Film dengan jadwal aktif di ${selectedCity}`
                : "Klik film untuk melihat trailer & memilih jam tayang WIB"}
            </p>
          </div>
          {nowPlaying.length > 10 && (
            <button
              type="button"
              onClick={() => setShowAllNowPlaying((v) => !v)}
              className="rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3.5 py-1.5 text-xs font-semibold text-[var(--accent)] hover:bg-[var(--accent-soft)] cursor-pointer"
            >
              {showAllNowPlaying ? "Ringkas" : `Lihat Semua (${nowPlaying.length})`}
            </button>
          )}
        </div>

        {nowPlayingQuery.isLoading && (
          <div
            aria-label="Loading film sedang tayang"
            className="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5"
          >
            {Array.from({ length: 5 }).map((_, idx) => (
              <div
                key={idx}
                className="animate-pulse space-y-3 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-2.5"
              >
                <div className="aspect-[2/3] rounded-lg bg-[var(--surface-muted)]" />
                <div className="h-4 w-3/4 rounded-lg bg-[var(--surface-muted)]" />
                <div className="h-8 w-full rounded-lg bg-[var(--surface-muted)]" />
              </div>
            ))}
          </div>
        )}

        {nowPlayingQuery.isError && (
          <div className="mt-5 flex items-center justify-between rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-5 text-sm text-[var(--status-error)]">
            <span className="inline-flex items-center gap-2">
              <AlertCircle className="h-5 w-5" />
              Gagal memuat daftar film sedang tayang.
            </span>
            <button
              type="button"
              onClick={() => nowPlayingQuery.refetch()}
              className="rounded-lg bg-[var(--surface)] px-4 py-1.5 text-xs font-semibold text-[var(--ink)] border border-[var(--border)] cursor-pointer"
            >
              Muat Ulang
            </button>
          </div>
        )}

        {!nowPlayingQuery.isLoading &&
          !nowPlayingQuery.isError &&
          nowPlaying.length === 0 && (
            <div className="mt-5 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-10 text-center">
              <p className="text-lg font-bold text-[var(--ink)]">
                Film tidak ditemukan
              </p>
              <p className="mt-1 text-sm text-[var(--ink-muted)]">
                Tidak ada film sedang tayang yang cocok dengan pencarian Anda.
              </p>
            </div>
          )}

        {!nowPlayingQuery.isLoading &&
          !nowPlayingQuery.isError &&
          visibleNowPlaying.length > 0 && (
            <div className="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
              {visibleNowPlaying.map((movie) => (
                <article
                  key={movie.id}
                  className="poster-tile movie-card-lift group flex flex-col rounded-xl border border-[var(--border)] bg-[var(--surface)] p-2.5"
                >
                  <Link href={`/movies/${movie.id}`} className="relative block">
                    <MoviePoster src={movie.poster_url} title={movie.title} />
                    <span className="absolute left-2 top-2 inline-flex items-center gap-1 rounded-full bg-[var(--brand-navy)] px-2 py-0.5 font-mono text-[11px] font-bold text-[var(--accent-ink)]">
                      <Star className="h-3 w-3 fill-current" />
                      {movie.rating.toFixed(1)}
                    </span>
                  </Link>

                  <div className="mt-3 flex flex-1 flex-col justify-between px-0.5">
                    <div>
                      <Link
                        href={`/movies/${movie.id}`}
                        className="text-sm font-bold leading-snug text-[var(--ink)] group-hover:text-[var(--accent)] line-clamp-2 sm:text-base"
                      >
                        {movie.title}
                      </Link>
                      <p className="mt-1 font-mono text-[11px] text-[var(--ink-muted)]">
                        {formatDuration(movie.duration_mins)} ·{" "}
                        {movie.upcoming_showtime_count} jadwal
                      </p>
                    </div>
                    <Link
                      href={`/movies/${movie.id}`}
                      className="mt-3 block w-full rounded-lg bg-[var(--brand-navy)] py-2 text-center text-xs font-bold tracking-wide text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)] transition-colors"
                    >
                      BELI TIKET
                    </Link>
                  </div>
                </article>
              ))}
            </div>
          )}
      </section>

      {/* Section 2: Bioskop Tersedia */}
      <section className="mx-auto max-w-7xl px-4 pt-10 sm:px-6">
        <div>
          <h2 className="text-xl font-bold text-[var(--ink)] sm:text-2xl">
            Jaringan Bioskop {selectedCity ? `di ${selectedCity}` : "CineTix"}
          </h2>
          <p className="text-xs text-[var(--ink-muted)]">
            Studio berstandar IMAX, Dolby, dan Premiere di kota Anda
          </p>
        </div>

        <div className="mt-4 flex gap-3 overflow-x-auto pb-2">
          {cinemas.map((c) => (
            <div
              key={c.id}
              className="min-w-[240px] flex-1 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-4"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="inline-flex items-center gap-1 rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 text-[11px] font-bold text-[var(--accent)]">
                  <MapPin className="h-3 w-3" />
                  {c.city}
                </span>
                <span className="font-mono text-[11px] text-[var(--ink-muted)]">
                  {c.studio_count} Studio
                </span>
              </div>
              <p className="mt-2 font-bold text-sm text-[var(--ink)]">
                {c.name}
              </p>
              <p className="mt-1 text-xs text-[var(--ink-muted)] line-clamp-1">
                {c.address}
              </p>
            </div>
          ))}
        </div>
      </section>

      {/* Section 3: Akan Datang (Coming Soon) */}
      {comingSoon.length > 0 && (
        <section className="mx-auto max-w-7xl px-4 pt-10 sm:px-6">
          <div>
            <h2 className="text-xl font-bold text-[var(--ink)] sm:text-2xl">
              Akan Datang
            </h2>
            <p className="text-xs text-[var(--ink-muted)]">
              Segera tayang di bioskop CineTix
            </p>
          </div>

          <div className="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-6">
            {comingSoon.map((movie) => (
              <article
                key={movie.id}
                className="poster-tile movie-card-lift group flex flex-col rounded-xl border border-[var(--border)] bg-[var(--surface)] p-2.5"
              >
                <Link href={`/movies/${movie.id}`} className="block">
                  <MoviePoster src={movie.poster_url} title={movie.title} />
                </Link>
                <div className="mt-2.5 flex flex-1 flex-col justify-between">
                  <div>
                    <Link
                      href={`/movies/${movie.id}`}
                      className="text-sm font-bold text-[var(--ink)] group-hover:text-[var(--accent)] line-clamp-2"
                    >
                      {movie.title}
                    </Link>
                    <p className="mt-1 font-mono text-[11px] text-[var(--ink-muted)]">
                      {movie.release_date || "Segera"}
                    </p>
                  </div>
                  {movie.trailer_key && (
                    <button
                      type="button"
                      onClick={() => setTrailerMovie(movie)}
                      className="mt-2.5 inline-flex w-full items-center justify-center gap-1 rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] py-1.5 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--border)] cursor-pointer"
                    >
                      <Play className="h-3 w-3 text-[var(--accent)]" />
                      Trailer
                    </button>
                  )}
                </div>
              </article>
            ))}
          </div>
        </section>
      )}

      <TrailerDialog
        open={Boolean(trailerMovie)}
        onClose={() => setTrailerMovie(null)}
        title={trailerMovie?.title ?? ""}
        trailerKey={trailerMovie?.trailer_key ?? ""}
      />
    </div>
  );
}
