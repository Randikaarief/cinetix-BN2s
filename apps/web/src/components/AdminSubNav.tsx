"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  BarChart3,
  Building2,
  CalendarClock,
  QrCode,
  RefreshCw,
} from "lucide-react";

const items = [
  { href: "/admin", label: "Ringkasan", icon: BarChart3 },
  { href: "/admin/cinemas", label: "Bioskop & Studio", icon: Building2 },
  { href: "/admin/showtimes", label: "Jadwal Tayang", icon: CalendarClock },
  { href: "/admin/checkin", label: "Check-in QR", icon: QrCode },
  { href: "/admin/movies", label: "Sinkron TMDB", icon: RefreshCw },
];

export function AdminSubNav() {
  const pathname = usePathname();

  return (
    <div className="border-b border-[var(--border)] bg-[var(--surface)]">
      <nav
        aria-label="Navigasi Admin"
        className="mx-auto flex max-w-7xl gap-2 overflow-x-auto px-4 py-2.5 sm:px-6"
      >
        {items.map((item) => {
          const active =
            item.href === "/admin"
              ? pathname === "/admin"
              : pathname.startsWith(item.href);
          const Icon = item.icon;
          return (
            <Link
              key={item.href}
              href={item.href}
              className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition-colors ${
                active
                  ? "bg-[var(--brand-navy)] text-[var(--accent-ink)]"
                  : "text-[var(--ink-muted)] hover:bg-[var(--surface-muted)] hover:text-[var(--ink)]"
              }`}
            >
              <Icon className="h-3.5 w-3.5" />
              {item.label}
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
