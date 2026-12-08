"use client";

import Link from "next/link";
import { ShieldAlert } from "lucide-react";
import { useAuth } from "./Providers";

export function AdminGuard({ children }: { children: React.ReactNode }) {
  const { user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="mx-auto max-w-6xl px-4 py-12 animate-pulse space-y-4">
        <div className="h-10 w-64 rounded-lg bg-[var(--border)]" />
        <div className="h-64 rounded-xl bg-[var(--surface-muted)]" />
      </div>
    );
  }

  if (!user || user.role !== "admin") {
    return (
      <div className="mx-auto max-w-xl px-4 py-20 text-center">
        <ShieldAlert className="mx-auto h-12 w-12 text-[var(--accent)]" />
        <h1 className="mt-4 text-2xl font-bold text-[var(--ink)]">
          Akses Khusus Admin
        </h1>
        <p className="mt-2 text-sm text-[var(--ink-muted)]">
          Halaman ini memerlukan akun dengan role admin. Gunakan tombol Demo
          Admin di halaman login untuk mencoba.
        </p>
        <Link
          href="/login?next=/admin"
          className="mt-6 inline-block rounded-lg bg-[var(--accent)] px-6 py-2.5 text-sm font-semibold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)]"
        >
          Masuk sebagai Admin
        </Link>
      </div>
    );
  }

  return <>{children}</>;
}
