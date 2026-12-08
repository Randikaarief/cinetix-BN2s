"use client";

import { useEffect, useState } from "react";
import { VolumeX, Volume2 } from "lucide-react";

interface AmbientTrailerHeroProps {
  title: string;
  backdropUrl: string;
  fallbackBackdropUrl?: string;
  trailerKey: string;
  onWatchWithSound?: () => void;
  children: React.ReactNode;
}

export function AmbientTrailerHero({
  title,
  backdropUrl,
  fallbackBackdropUrl,
  trailerKey,
  onWatchWithSound,
  children,
}: AmbientTrailerHeroProps) {
  const [videoReady, setVideoReady] = useState(false);
  const [allowAutoplay, setAllowAutoplay] = useState(false);
  const [bgPaused, setBgPaused] = useState(false);
  const [imgSrc, setImgSrc] = useState(backdropUrl || fallbackBackdropUrl || "");

  useEffect(() => {
    setImgSrc(backdropUrl || fallbackBackdropUrl || "");
  }, [backdropUrl, fallbackBackdropUrl]);

  useEffect(() => {
    setVideoReady(false);
    setBgPaused(false);
    if (typeof window === "undefined") return;
    const reduced = window.matchMedia(
      "(prefers-reduced-motion: reduce)"
    ).matches;
    setAllowAutoplay(!reduced && Boolean(trailerKey));
  }, [trailerKey]);

  const showIframe = allowAutoplay && !bgPaused && Boolean(trailerKey);

  return (
    <section className="relative w-full overflow-hidden bg-[var(--brand-navy)] text-[var(--accent-ink)]">
      {/* Instant Backdrop Image Layer */}
      {imgSrc && (
        <img
          src={imgSrc}
          alt=""
          fetchPriority="high"
          loading="eager"
          onError={() => {
            if (fallbackBackdropUrl && imgSrc !== fallbackBackdropUrl) {
              setImgSrc(fallbackBackdropUrl);
            } else {
              setImgSrc("");
            }
          }}
          className="pointer-events-none absolute inset-0 h-full w-full object-cover object-center"
        />
      )}

      {/* Muted Autoplay YouTube Background Trailer */}
      {showIframe && (
        <div
          aria-hidden="true"
          className={`pointer-events-none absolute inset-0 overflow-hidden transition-opacity duration-700 ${
            videoReady ? "opacity-100" : "opacity-0"
          }`}
        >
          <iframe
            key={trailerKey}
            src={`https://www.youtube.com/embed/${encodeURIComponent(trailerKey)}?autoplay=1&mute=1&controls=0&loop=1&playlist=${encodeURIComponent(trailerKey)}&playsinline=1&rel=0&modestbranding=1&iv_load_policy=3`}
            title={`Background trailer ${title}`}
            allow="autoplay; encrypted-media"
            tabIndex={-1}
            onLoad={() => setVideoReady(true)}
            className="absolute left-1/2 top-1/2 h-[140%] w-[140%] min-h-[100%] min-w-[177.78%] -translate-x-1/2 -translate-y-1/2 border-0"
          />
        </div>
      )}

      {/* Brand Scrim for High-Contrast Foreground Text */}
      <div className="hero-scrim pointer-events-none absolute inset-0" />

      {/* Subtle Bottom-Right Ambient Controls */}
      {trailerKey && (
        <div className="absolute bottom-4 right-4 z-20 flex items-center gap-2 sm:bottom-6 sm:right-6">
          {onWatchWithSound && (
            <button
              type="button"
              onClick={onWatchWithSound}
              title="Putar trailer dengan suara"
              className="inline-flex items-center gap-1.5 rounded-full border border-white/25 bg-[var(--brand-navy)]/80 px-3 py-1.5 text-[11px] font-semibold text-[var(--accent-ink)] hover:bg-[var(--brand-navy)] cursor-pointer"
            >
              <VolumeX className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">Buka Suara Trailer</span>
            </button>
          )}
          {allowAutoplay && (
            <button
              type="button"
              onClick={() => setBgPaused((v) => !v)}
              aria-label={
                bgPaused ? "Putar preview background" : "Jeda preview background"
              }
              className="inline-flex items-center gap-1 rounded-full border border-white/25 bg-[var(--brand-navy)]/80 px-2.5 py-1.5 text-[11px] font-mono font-semibold text-[var(--accent-ink)] hover:bg-[var(--brand-navy)] cursor-pointer"
            >
              <Volume2 className="h-3 w-3 opacity-75" />
              {bgPaused ? "PLAY BG" : "PAUSE BG"}
            </button>
          )}
        </div>
      )}

      {/* Foreground Content */}
      <div className="relative z-10">{children}</div>
    </section>
  );
}
