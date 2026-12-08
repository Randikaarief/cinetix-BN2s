import Link from "next/link";

export function Footer() {
  const apiRoot = (
    process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1"
  ).replace(/\/api\/v1$/, "");

  return (
    <footer className="no-print border-t border-[var(--border)] bg-[var(--surface)] py-8 text-sm text-[var(--ink-muted)]">
      <div className="mx-auto flex max-w-7xl flex-col gap-4 px-4 sm:flex-row sm:items-center sm:justify-between sm:px-6">
        <div>
          <p className="text-base font-bold text-[var(--ink)]">
            Cine<span className="text-[var(--accent)]">Tix</span>
          </p>
          <p className="mt-1 text-xs">
            Sistem Pemesanan Tiket Bioskop · Semua jam ditampilkan dalam WIB
            (Asia/Jakarta)
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-4 text-xs">
          <span className="rounded-full border border-[var(--border)] bg-[var(--surface-muted)] px-3 py-1 text-[var(--ink)]">
            Data dari TMDB
          </span>
          <a
            href={`${apiRoot}/swagger`}
            target="_blank"
            rel="noreferrer"
            className="hover:text-[var(--accent)] transition-colors"
          >
            API Docs (Swagger)
          </a>
          <Link
            href="/login"
            className="hover:text-[var(--accent)] transition-colors"
          >
            Login Demo
          </Link>
        </div>
      </div>
    </footer>
  );
}
