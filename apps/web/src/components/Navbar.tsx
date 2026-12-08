"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  Clapperboard,
  Ticket,
  ShieldCheck,
  LogOut,
  MapPin,
  Menu,
  X,
} from "lucide-react";
import { apiFetch, Cinema } from "@/lib/api";
import { useAuth } from "./Providers";

export function Navbar() {
  const pathname = usePathname();
  const router = useRouter();
  const { user, logout, selectedCity, setSelectedCity } = useAuth();
  const [mobileOpen, setMobileOpen] = useState(false);

  const citiesQuery = useQuery({
    queryKey: ["navbar-cities"],
    queryFn: () => apiFetch<{ cinemas: Cinema[]; cities: string[] }>("/cinemas"),
    staleTime: 300_000,
  });

  const cities = citiesQuery.data?.cities ?? ["Jakarta", "Bandung", "Surabaya"];

  const handleLogout = async () => {
    await logout();
    setMobileOpen(false);
    router.push("/");
  };

  const navLinkClass = (active: boolean) =>
    `px-3 py-1.5 rounded-lg text-sm font-semibold transition-colors ${
      active
        ? "bg-[var(--accent-soft)] text-[var(--accent)]"
        : "text-[var(--ink-muted)] hover:text-[var(--ink)] hover:bg-[var(--surface-muted)]"
    }`;

  return (
    <header className="no-print sticky top-0 z-40 border-b border-[var(--border)] bg-[var(--surface)]">
      {/* TIX-style slim top location & promo strip */}
      <div className="bg-[var(--brand-navy)] text-[var(--accent-ink)]">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-1.5 text-xs sm:px-6">
          <div className="flex items-center gap-2">
            <MapPin className="h-3.5 w-3.5 shrink-0" />
            <label htmlFor="global-city-select" className="sr-only">
              Pilih Kota Bioskop
            </label>
            <select
              id="global-city-select"
              aria-busy={citiesQuery.isLoading}
              value={selectedCity}
              onChange={(e) => setSelectedCity(e.target.value)}
              className="bg-transparent font-semibold text-[var(--accent-ink)] focus:outline-none cursor-pointer"
            >
              <option value="" className="text-[var(--ink)]">
                {citiesQuery.isLoading ? "Memuat kota..." : "Semua Kota (ID)"}
              </option>
              {!citiesQuery.isError &&
                cities.map((c) => (
                  <option key={c} value={c} className="text-[var(--ink)]">
                    {c}
                  </option>
                ))}
            </select>
          </div>
          <p className="hidden sm:block font-mono text-[11px] opacity-90">
            Jadwal Tayang WIB · E-Ticket QR Instan
          </p>
        </div>
      </div>

      <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-3 sm:px-6">
        <div className="flex items-center gap-6">
          <Link
            href="/"
            className="flex items-center gap-2 text-[var(--brand-navy)]"
          >
            <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-[var(--brand-navy)] text-[var(--accent-ink)]">
              <Clapperboard className="h-5 w-5" />
            </span>
            <span className="text-xl font-bold tracking-tight">
              CINE<span className="text-[var(--accent)]">TIX</span>
            </span>
          </Link>

          <nav
            aria-label="Navigasi Utama"
            className="hidden md:flex items-center gap-1"
          >
            <Link href="/" className={navLinkClass(pathname === "/")}>
              Sedang Tayang
            </Link>
            <Link
              href="/history"
              className={navLinkClass(pathname.startsWith("/history"))}
            >
              <span className="inline-flex items-center gap-1.5">
                <Ticket className="h-4 w-4" />
                Tiket Saya
              </span>
            </Link>
            {user?.role === "admin" && (
              <Link
                href="/admin"
                className={navLinkClass(pathname.startsWith("/admin"))}
              >
                <span className="inline-flex items-center gap-1.5">
                  <ShieldCheck className="h-4 w-4" />
                  Panel Admin
                </span>
              </Link>
            )}
          </nav>
        </div>

        <div className="hidden md:flex items-center gap-3">
          {user ? (
            <div className="flex items-center gap-3">
              <div className="text-right leading-tight">
                <p className="text-xs font-semibold text-[var(--ink)] max-w-[180px] truncate">
                  {user.name}
                </p>
                <p className="text-[11px] font-mono uppercase tracking-wider text-[var(--accent)]">
                  {user.role}
                  {user.is_demo ? " · DEMO" : ""}
                </p>
              </div>
              <button
                type="button"
                onClick={handleLogout}
                className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-1.5 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)] cursor-pointer"
              >
                <LogOut className="h-3.5 w-3.5" />
                Keluar
              </button>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <Link
                href="/login"
                className="rounded-lg border border-[var(--border)] px-3.5 py-1.5 text-sm font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)]"
              >
                Masuk
              </Link>
              <Link
                href="/register"
                className="rounded-lg bg-[var(--brand-navy)] px-4 py-1.5 text-sm font-semibold text-[var(--accent-ink)] hover:bg-[var(--brand-navy-hover)]"
              >
                Daftar Akun
              </Link>
            </div>
          )}
        </div>

        <button
          type="button"
          aria-label="Buka menu navigasi"
          onClick={() => setMobileOpen((v) => !v)}
          className="md:hidden rounded-lg border border-[var(--border)] p-2 text-[var(--ink)]"
        >
          {mobileOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
        </button>
      </div>

      {mobileOpen && (
        <nav
          aria-label="Navigasi Mobile"
          className="md:hidden border-t border-[var(--border)] bg-[var(--surface)] px-4 py-4 space-y-2"
        >
          <Link
            href="/"
            onClick={() => setMobileOpen(false)}
            className="block rounded-lg px-3 py-2 text-sm font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)]"
          >
            Sedang Tayang
          </Link>
          <Link
            href="/history"
            onClick={() => setMobileOpen(false)}
            className="block rounded-lg px-3 py-2 text-sm font-semibold text-[var(--ink)] hover:bg-[var(--surface-muted)]"
          >
            Tiket Saya
          </Link>
          {user?.role === "admin" && (
            <Link
              href="/admin"
              onClick={() => setMobileOpen(false)}
              className="block rounded-lg px-3 py-2 text-sm font-semibold text-[var(--accent)] hover:bg-[var(--accent-soft)]"
            >
              Panel Admin
            </Link>
          )}
          <div className="border-t border-[var(--border)] pt-3">
            {user ? (
              <div className="flex items-center justify-between px-3">
                <div className="min-w-0">
                  <p className="text-sm font-semibold truncate">{user.name}</p>
                  <p className="text-xs font-mono text-[var(--accent)] uppercase">
                    {user.role}
                  </p>
                </div>
                <button
                  type="button"
                  onClick={handleLogout}
                  className="rounded-lg border border-[var(--border)] px-3 py-1.5 text-xs font-semibold"
                >
                  Keluar
                </button>
              </div>
            ) : (
              <div className="flex gap-2">
                <Link
                  href="/login"
                  onClick={() => setMobileOpen(false)}
                  className="flex-1 rounded-lg border border-[var(--border)] py-2 text-center text-sm font-semibold"
                >
                  Masuk / Demo
                </Link>
                <Link
                  href="/register"
                  onClick={() => setMobileOpen(false)}
                  className="flex-1 rounded-lg bg-[var(--brand-navy)] py-2 text-center text-sm font-semibold text-[var(--accent-ink)]"
                >
                  Daftar
                </Link>
              </div>
            )}
          </div>
        </nav>
      )}
    </header>
  );
}
