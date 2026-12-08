"use client";

import { useEffect, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Camera, CheckCircle2, XCircle, QrCode } from "lucide-react";
import { AdminGuard } from "@/components/AdminGuard";
import { AdminSubNav } from "@/components/AdminSubNav";
import { apiFetch, ApiError } from "@/lib/api";
import { formatDateTimeWIB } from "@/lib/format";

interface CheckInSuccess {
  result: string;
  message: string;
  booking_code: string;
  movie_title: string;
  cinema_name: string;
  studio_name: string;
  start_time: string;
  used_at: string;
  seats: string[];
}

export default function AdminCheckInPage() {
  const [tokenInput, setTokenInput] = useState("");
  const [cameraActive, setCameraActive] = useState(false);
  const [cameraError, setCameraError] = useState("");
  const [successData, setSuccessData] = useState<CheckInSuccess | null>(null);
  const [failData, setFailData] = useState<{
    code: string;
    message: string;
  } | null>(null);

  const scannerRef = useRef<{ stop: () => Promise<void> } | null>(null);

  const checkInMutation = useMutation({
    mutationFn: (qrToken: string) =>
      apiFetch<CheckInSuccess>("/admin/checkin", {
        method: "POST",
        body: JSON.stringify({ qr_token: qrToken }),
      }),
    onSuccess: (res) => {
      setFailData(null);
      setSuccessData(res);
    },
    onError: (err) => {
      setSuccessData(null);
      if (err instanceof ApiError) {
        setFailData({ code: err.code, message: err.message });
      } else {
        setFailData({
          code: "ERROR",
          message: "Gagal memvalidasi tiket.",
        });
      }
    },
  });

  useEffect(() => {
    if (!cameraActive) return;

    let cancelled = false;
    import("html5-qrcode")
      .then(({ Html5Qrcode }) => {
        if (cancelled) return;
        const qr = new Html5Qrcode("cinetix-qr-reader");
        scannerRef.current = qr;
        return qr.start(
          { facingMode: "environment" },
          { fps: 10, qrbox: { width: 240, height: 240 } },
          (decodedText) => {
            setTokenInput(decodedText);
            checkInMutation.mutate(decodedText);
            setCameraActive(false);
          },
          () => {}
        );
      })
      .catch(() => {
        setCameraError(
          "Kamera tidak tersedia atau izin ditolak. Gunakan input manual di bawah."
        );
        setCameraActive(false);
      });

    return () => {
      cancelled = true;
      scannerRef.current?.stop().catch(() => {});
      scannerRef.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cameraActive]);

  return (
    <AdminGuard>
      <AdminSubNav />
      <div className="mx-auto max-w-2xl px-4 py-10 sm:px-6 space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-[var(--ink)]">
            Validasi & Check-In Tiket Pintu Masuk
          </h1>
          <p className="mt-1 text-sm text-[var(--ink-muted)]">
            Pindai QR Code dari e-ticket pelanggan atau masukkan token / kode
            booking secara manual. Check-in bersifat atomik dan menolak scan
            ganda.
          </p>
        </div>

        {/* Camera Scanner Box */}
        <div className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 space-y-4">
          <div className="flex items-center justify-between">
            <span className="inline-flex items-center gap-2 text-sm font-semibold text-[var(--ink)]">
              <Camera className="h-4 w-4 text-[var(--accent)]" />
              Pemindai Kamera QR
            </span>
            <button
              type="button"
              onClick={() => {
                setCameraError("");
                setCameraActive((v) => !v);
              }}
              className="rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] px-4 py-1.5 text-xs font-semibold text-[var(--ink)] hover:bg-[var(--border)] cursor-pointer"
            >
              {cameraActive ? "Matikan Kamera" : "Aktifkan Kamera"}
            </button>
          </div>

          {cameraError && (
            <p className="text-xs text-[var(--status-error)]">{cameraError}</p>
          )}

          {cameraActive && (
            <div
              id="cinetix-qr-reader"
              className="mx-auto max-w-sm overflow-hidden rounded-xl border border-[var(--border)]"
            />
          )}

          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!tokenInput.trim()) return;
              checkInMutation.mutate(tokenInput.trim());
            }}
            className="space-y-3 pt-3 border-t border-[var(--border)]"
          >
            <label
              htmlFor="qr-manual-input"
              className="block text-xs font-semibold text-[var(--ink)]"
            >
              Input Manual Token QR atau Kode Booking (mis. CTX-...)
            </label>
            <div className="flex gap-2">
              <input
                id="qr-manual-input"
                type="text"
                required
                value={tokenInput}
                onChange={(e) => setTokenInput(e.target.value)}
                placeholder="Tempel token QR 64-karakter atau CTX-..."
                className="flex-1 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3.5 py-2.5 font-mono text-xs text-[var(--ink)] focus:border-[var(--accent)] focus:outline-none"
              />
              <button
                type="submit"
                disabled={checkInMutation.isPending}
                className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--accent)] px-5 py-2.5 text-xs font-bold text-[var(--accent-ink)] hover:bg-[var(--accent-hover)] cursor-pointer"
              >
                <QrCode className="h-4 w-4" />
                Validasi
              </button>
            </div>
          </form>
        </div>

        {/* High-Contrast Result Banner (Green / Red per PRD US-A3) */}
        {successData && (
          <div
            role="status"
            className="rounded-xl border-2 border-[var(--status-valid)] bg-[var(--status-valid-soft)] p-6 text-center"
          >
            <CheckCircle2 className="mx-auto h-14 w-14 text-[var(--status-valid)]" />
            <p className="mt-3 font-mono text-2xl font-bold uppercase tracking-wider text-[var(--status-valid)]">
              TIKET VALID · SILAKAN MASUK
            </p>
            <h2 className="mt-2 text-2xl font-bold text-[var(--ink)]">
              {successData.movie_title}
            </h2>
            <p className="mt-1 text-sm text-[var(--ink-muted)]">
              {successData.cinema_name} · {successData.studio_name}
            </p>
            <p className="mt-1 font-mono text-sm font-medium text-[var(--ink)]">
              {formatDateTimeWIB(successData.start_time)}
            </p>
            <div className="mt-4 inline-flex flex-wrap justify-center gap-2 rounded-lg border border-[var(--status-valid-border)] bg-[var(--surface)] px-4 py-2 font-mono text-sm font-bold text-[var(--ink)]">
              <span>Kode: {successData.booking_code}</span>
              <span>·</span>
              <span>Kursi: {successData.seats.join(", ")}</span>
            </div>
          </div>
        )}

        {failData && (
          <div
            role="alert"
            className="rounded-xl border-2 border-[var(--status-error)] bg-[var(--status-error-soft)] p-6 text-center"
          >
            <XCircle className="mx-auto h-14 w-14 text-[var(--status-error)]" />
            <p className="mt-3 font-mono text-2xl font-bold uppercase tracking-wider text-[var(--status-error)]">
              DITOLAK · {failData.code}
            </p>
            <p className="mt-2 text-base font-medium text-[var(--ink)]">
              {failData.message}
            </p>
          </div>
        )}
      </div>
    </AdminGuard>
  );
}
