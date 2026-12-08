"use client";

import { useState } from "react";
import { Film } from "lucide-react";

interface MoviePosterProps {
  src: string;
  title: string;
  className?: string;
  priority?: boolean;
}

export function MoviePoster({
  src,
  title,
  className = "",
  priority = false,
}: MoviePosterProps) {
  const [failed, setFailed] = useState(!src);

  if (failed) {
    return (
      <div
        className={`relative flex aspect-[2/3] w-full flex-col justify-between overflow-hidden rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] p-4 ${className}`}
      >
        <div className="flex items-center justify-between text-[var(--accent)]">
          <Film className="h-5 w-5" />
          <span className="font-mono text-[10px] font-semibold uppercase tracking-widest">
            CineTix
          </span>
        </div>
        <div>
          <p className="text-lg font-bold leading-tight text-[var(--ink)] line-clamp-3">
            {title}
          </p>
        </div>
      </div>
    );
  }

  return (
    <div
      className={`relative aspect-[2/3] w-full overflow-hidden rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] ${className}`}
    >
      <img
        src={src}
        alt={`Poster film ${title}`}
        loading={priority ? "eager" : "lazy"}
        fetchPriority={priority ? "high" : "auto"}
        onError={() => setFailed(true)}
        className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
      />
    </div>
  );
}
