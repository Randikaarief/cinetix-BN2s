"use client";

import { Suspense, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import {
  Clapperboard,
  UserCheck,
  ShieldCheck,
  AlertCircle,
} from "lucide-react";
import { apiFetch, ApiError, User } from "@/lib/api";

function LoginFormContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const nextUrl = searchParams.get("next") || "/";
  const queryClient = useQueryClient();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errorMsg, setErrorMsg] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSuccess = async (user: User) => {
    queryClient.setQueryData(["auth", "me"], user);
    await queryClient.invalidateQueries({ queryKey: ["auth", "me"] });
    if (nextUrl !== "/") {
      router.push(nextUrl);
    } else if (user.role === "admin") {
      router.push("/admin");
    } else {
      router.push("/");
    }
  };

  const onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg("");
    setLoading(true);
    try {
      const res = await apiFetch<{ user: User }>("/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      await handleSuccess(res.user);
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError
          ? err.message
          : "Gagal masuk. Silakan coba lagi."
      );
    } finally {
      setLoading(false);
    }
  };

  const handleDemoLogin = async (role: "customer" | "admin") => {
    setErrorMsg("");
    setLoading(true);
    try {
      const res = await apiFetch<{ user: User }>("/auth/demo", {
        method: "POST",
        body: JSON.stringify({ role }),
      });
      await handleSuccess(res.user);
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError ? err.message : "Gagal login akun demo."
      );
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-12 sm:px-6">
      <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6 sm:p-8 shadow-sm">
        <div className="flex items-center gap-3">
          <span className="flex h-10 w-10 items-center justify-center rounded-lg bg-[var(--brand-navy)] text-[var(--accent-ink)]">
            <Clapperboard className="h-5 w-5" />
          </span>
          <div>
            <h1 className="text-2xl font-bold text-[var(--ink)]">
              Masuk ke CineTix
            </h1>
            <p className="text-xs text-[var(--ink-muted)]">
              Pesan kursi favorit dan kelola e-ticket Anda
            </p>
          </div>
        </div>

        {/* 1-Click Recruiter Demo Login */}
        <div className="mt-6 rounded-xl border border-[var(--accent-border)] bg-[var(--accent-soft)] p-4">
          <p className="font-mono text-[11px] font-bold uppercase tracking-wider text-[var(--brand-navy)]">
            Login Demo 1-Klik (Rekruter)
          </p>
          <p className="mt-1 text-xs text-[var(--ink-muted)]">
            Coba langsung seluruh alur pemesanan atau panel admin tanpa
            registrasi:
          </p>
          <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
            <button
              type="button"
              disabled={loading}
              onClick={() => handleDemoLogin("customer")}
              className="inline-flex items-center justify-center gap-1.5 rounded-lg bg-[var(--brand-navy)] px-3 py-2 text-xs font-semibold text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)] disabled:opacity-50 cursor-pointer"
            >
              <UserCheck className="h-4 w-4" />
              Masuk sebagai Pelanggan
            </button>
            <button
              type="button"
              disabled={loading}
              onClick={() => handleDemoLogin("admin")}
              className="inline-flex items-center justify-center gap-1.5 rounded-lg border border-[var(--border-strong)] bg-[var(--surface)] px-3 py-2 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)] disabled:opacity-50 cursor-pointer"
            >
              <ShieldCheck className="h-4 w-4 text-[var(--accent)]" />
              Masuk sebagai Admin
            </button>
          </div>
        </div>

        {errorMsg && (
          <div
            role="alert"
            className="mt-4 flex items-start gap-2 rounded-lg border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-3 text-xs text-[var(--status-error)]"
          >
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{errorMsg}</span>
          </div>
        )}

        <form onSubmit={onSubmit} className="mt-6 space-y-4">
          <div>
            <label
              htmlFor="email"
              className="block text-xs font-semibold text-[var(--ink)]"
            >
              Email
            </label>
            <input
              id="email"
              type="email"
              required
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="nama@email.com"
              className="mt-1.5 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3.5 py-2.5 text-sm text-[var(--ink)] placeholder:text-[var(--ink-subtle)] focus:border-[var(--accent)] focus:outline-none"
            />
          </div>

          <div>
            <label
              htmlFor="password"
              className="block text-xs font-semibold text-[var(--ink)]"
            >
              Kata Sandi
            </label>
            <input
              id="password"
              type="password"
              required
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Minimal 8 karakter"
              className="mt-1.5 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3.5 py-2.5 text-sm text-[var(--ink)] placeholder:text-[var(--ink-subtle)] focus:border-[var(--accent)] focus:outline-none"
            />
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-lg bg-[var(--brand-navy)] py-2.5 text-sm font-semibold text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)] disabled:opacity-50 cursor-pointer"
          >
            {loading ? "Memproses..." : "Masuk"}
          </button>
        </form>

        <p className="mt-6 text-center text-xs text-[var(--ink-muted)]">
          Belum punya akun?{" "}
          <Link
            href={`/register?next=${encodeURIComponent(nextUrl)}`}
            className="font-semibold text-[var(--accent)] hover:underline"
          >
            Daftar sekarang
          </Link>
        </p>
      </div>
    </div>
  );
}

export default function LoginPage() {
  return (
    <Suspense
      fallback={
        <div className="py-16 text-center text-sm text-[var(--ink-muted)]">
          Memuat...
        </div>
      }
    >
      <LoginFormContent />
    </Suspense>
  );
}
