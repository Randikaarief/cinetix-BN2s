"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Trash2, Crown, Ban, Check, AlertCircle } from "lucide-react";
import { AdminGuard } from "@/components/AdminGuard";
import { AdminSubNav } from "@/components/AdminSubNav";
import { apiFetch, ApiError, Cinema, Studio } from "@/lib/api";

interface AdminSeat {
  id: number;
  studio_id: number;
  row_label: string;
  seat_number: number;
  type: "regular" | "vip";
  price_multiplier: number;
  is_active: boolean;
}

export default function AdminCinemasPage() {
  const qc = useQueryClient();
  const [selectedCinemaId, setSelectedCinemaId] = useState<number | null>(null);
  const [selectedStudioId, setSelectedStudioId] = useState<number | null>(null);
  const [feedback, setFeedback] = useState("");
  const [errorMsg, setErrorMsg] = useState("");

  const [cName, setCName] = useState("");
  const [cCity, setCCity] = useState("");
  const [cAddress, setCAddress] = useState("");

  const [sName, setSName] = useState("");
  const [sRows, setSRows] = useState(8);
  const [sCols, setSCols] = useState(12);

  const cinemasQuery = useQuery({
    queryKey: ["cinemas"],
    queryFn: () => apiFetch<{ cinemas: Cinema[] }>("/cinemas"),
  });

  const studiosQuery = useQuery({
    queryKey: ["admin-studios", selectedCinemaId],
    queryFn: () =>
      apiFetch<{ studios: Studio[] }>(
        `/admin/cinemas/${selectedCinemaId}/studios`
      ),
    enabled: Boolean(selectedCinemaId),
  });

  const seatsQuery = useQuery({
    queryKey: ["admin-studio-seats", selectedStudioId],
    queryFn: () =>
      apiFetch<{ seats: AdminSeat[] }>(
        `/admin/studios/${selectedStudioId}/seats`
      ),
    enabled: Boolean(selectedStudioId),
  });

  const createCinema = useMutation({
    mutationFn: () =>
      apiFetch("/admin/cinemas", {
        method: "POST",
        body: JSON.stringify({ name: cName, city: cCity, address: cAddress }),
      }),
    onSuccess: () => {
      setCName("");
      setCCity("");
      setCAddress("");
      setErrorMsg("");
      setFeedback("Cabang bioskop berhasil ditambahkan.");
      qc.invalidateQueries({ queryKey: ["cinemas"] });
    },
    onError: (e) =>
      setErrorMsg(e instanceof ApiError ? e.message : "Gagal menambah bioskop."),
  });

  const deleteCinema = useMutation({
    mutationFn: (id: number) =>
      apiFetch(`/admin/cinemas/${id}`, { method: "DELETE" }),
    onSuccess: () => {
      setErrorMsg("");
      setFeedback("Cabang bioskop dihapus.");
      setSelectedCinemaId(null);
      setSelectedStudioId(null);
      qc.invalidateQueries({ queryKey: ["cinemas"] });
    },
    onError: (e) =>
      setErrorMsg(e instanceof ApiError ? e.message : "Gagal menghapus bioskop."),
  });

  const createStudio = useMutation({
    mutationFn: () =>
      apiFetch(`/admin/cinemas/${selectedCinemaId}/studios`, {
        method: "POST",
        body: JSON.stringify({
          name: sName,
          total_rows: Number(sRows),
          total_cols: Number(sCols),
        }),
      }),
    onSuccess: () => {
      setSName("");
      setErrorMsg("");
      setFeedback("Studio dan seluruh kursinya otomatis dibuat.");
      qc.invalidateQueries({ queryKey: ["admin-studios", selectedCinemaId] });
      qc.invalidateQueries({ queryKey: ["cinemas"] });
    },
    onError: (e) =>
      setErrorMsg(e instanceof ApiError ? e.message : "Gagal menambah studio."),
  });

  const patchSeat = useMutation({
    mutationFn: (payload: {
      seatId: number;
      type?: "regular" | "vip";
      is_active?: boolean;
    }) =>
      apiFetch(`/admin/seats/${payload.seatId}`, {
        method: "PATCH",
        body: JSON.stringify({
          type: payload.type,
          is_active: payload.is_active,
        }),
      }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: ["admin-studio-seats", selectedStudioId],
      });
    },
    onError: (e) =>
      setErrorMsg(e instanceof ApiError ? e.message : "Gagal mengubah kursi."),
  });

  const cinemas = cinemasQuery.data?.cinemas ?? [];
  const studios = studiosQuery.data?.studios ?? [];
  const seats = seatsQuery.data?.seats ?? [];

  const seatRows = seats.reduce<Record<string, AdminSeat[]>>((acc, s) => {
    (acc[s.row_label] ||= []).push(s);
    return acc;
  }, {});

  return (
    <AdminGuard>
      <AdminSubNav />
      <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-[var(--ink)]">
            Kelola Bioskop, Studio & Denah Kursi
          </h1>
          <p className="mt-1 text-sm text-[var(--ink-muted)]">
            Tambah cabang, buat studio dengan auto-generate kursi, dan atur
            kursi VIP atau kursi nonaktif (lorong/rusak).
          </p>
        </div>

        {errorMsg && (
          <div
            role="alert"
            className="flex items-center gap-2 rounded-xl border border-[var(--status-error-border)] bg-[var(--status-error-soft)] p-3.5 text-sm text-[var(--status-error)]"
          >
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{errorMsg}</span>
          </div>
        )}
        {feedback && (
          <div className="rounded-xl border border-[var(--status-valid-border)] bg-[var(--status-valid-soft)] p-3.5 text-sm text-[var(--status-valid)]">
            {feedback}
          </div>
        )}

        <div className="grid gap-6 lg:grid-cols-2">
          {/* Cinemas Panel */}
          <section className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 space-y-4">
            <h2 className="text-lg font-bold text-[var(--ink)]">
              1. Daftar Cabang Bioskop
            </h2>

            <form
              onSubmit={(e) => {
                e.preventDefault();
                createCinema.mutate();
              }}
              className="grid gap-2.5 rounded-xl border border-[var(--border)] bg-[var(--surface-muted)] p-3.5 sm:grid-cols-2"
            >
              <input
                required
                placeholder="Nama bioskop (mis. CineTix Kemang)"
                value={cName}
                onChange={(e) => setCName(e.target.value)}
                className="rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--ink)]"
              />
              <input
                required
                placeholder="Kota (mis. Jakarta)"
                value={cCity}
                onChange={(e) => setCCity(e.target.value)}
                className="rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--ink)]"
              />
              <input
                required
                placeholder="Alamat lengkap"
                value={cAddress}
                onChange={(e) => setCAddress(e.target.value)}
                className="sm:col-span-2 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--ink)]"
              />
              <button
                type="submit"
                disabled={createCinema.isPending}
                className="sm:col-span-2 inline-flex items-center justify-center gap-1.5 rounded-lg bg-[var(--accent)] py-2 text-xs font-semibold text-[var(--accent-ink)] cursor-pointer"
              >
                <Plus className="h-3.5 w-3.5" />
                Tambah Cabang
              </button>
            </form>

            {cinemasQuery.isLoading && (
              <div
                aria-label="Loading daftar bioskop"
                className="h-32 animate-pulse rounded-xl bg-[var(--surface-muted)]"
              />
            )}
            {cinemasQuery.isError && (
              <p className="text-xs text-[var(--status-error)]">
                Gagal memuat daftar bioskop.
              </p>
            )}
            {!cinemasQuery.isLoading && cinemas.length === 0 && (
              <p className="text-xs text-[var(--ink-muted)]">
                Belum ada cabang bioskop terdaftar.
              </p>
            )}

            <div className="space-y-2 max-h-96 overflow-y-auto">
              {cinemas.map((ci) => {
                const active = selectedCinemaId === ci.id;
                return (
                  <div
                    key={ci.id}
                    className={`flex items-center justify-between rounded-xl border p-3.5 transition-colors ${
                      active
                        ? "border-[var(--accent)] bg-[var(--accent-soft)]"
                        : "border-[var(--border)] bg-[var(--surface)]"
                    }`}
                  >
                    <button
                      type="button"
                      onClick={() => {
                        setSelectedCinemaId(ci.id);
                        setSelectedStudioId(null);
                      }}
                      className="flex-1 text-left cursor-pointer"
                    >
                      <p className="font-semibold text-sm text-[var(--ink)]">
                        {ci.name}{" "}
                        <span className="text-xs text-[var(--accent)]">
                          · {ci.city}
                        </span>
                      </p>
                      <p className="text-xs text-[var(--ink-muted)]">
                        {ci.studio_count} studio · {ci.address}
                      </p>
                    </button>
                    {!ci.is_core && (
                      <button
                        type="button"
                        aria-label={`Hapus ${ci.name}`}
                        onClick={() => deleteCinema.mutate(ci.id)}
                        className="ml-2 rounded-lg p-1.5 text-[var(--status-error)] hover:bg-[var(--status-error-soft)] cursor-pointer"
                      >
                        <Trash2 className="h-4 w-4" />
                      </button>
                    )}
                  </div>
                );
              })}
            </div>
          </section>

          {/* Studios Panel */}
          <section className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 space-y-4">
            <h2 className="text-lg font-bold text-[var(--ink)]">
              2. Studio di Cabang Terpilih
            </h2>

            {!selectedCinemaId ? (
              <p className="text-sm text-[var(--ink-muted)]">
                Pilih salah satu cabang bioskop di sebelah kiri untuk mengelola
                studio dan kursi.
              </p>
            ) : (
              <>
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    createStudio.mutate();
                  }}
                  className="grid grid-cols-3 gap-2 rounded-xl border border-[var(--border)] bg-[var(--surface-muted)] p-3.5"
                >
                  <input
                    required
                    placeholder="Nama Studio"
                    value={sName}
                    onChange={(e) => setSName(e.target.value)}
                    className="col-span-3 sm:col-span-1 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--ink)]"
                  />
                  <input
                    type="number"
                    min={1}
                    max={26}
                    value={sRows}
                    onChange={(e) => setSRows(Number(e.target.value))}
                    aria-label="Jumlah Baris"
                    className="rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--ink)]"
                  />
                  <input
                    type="number"
                    min={1}
                    max={30}
                    value={sCols}
                    onChange={(e) => setSCols(Number(e.target.value))}
                    aria-label="Jumlah Kolom"
                    className="rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-xs text-[var(--ink)]"
                  />
                  <button
                    type="submit"
                    disabled={createStudio.isPending}
                    className="col-span-3 inline-flex items-center justify-center gap-1.5 rounded-lg bg-[var(--accent)] py-2 text-xs font-semibold text-[var(--accent-ink)] cursor-pointer"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    Buat Studio & Generate {sRows * sCols} Kursi
                  </button>
                </form>

                {studiosQuery.isLoading && (
                  <div className="h-24 animate-pulse rounded-xl bg-[var(--surface-muted)]" />
                )}

                <div className="space-y-2">
                  {studios.map((st) => (
                    <button
                      key={st.id}
                      type="button"
                      onClick={() => setSelectedStudioId(st.id)}
                      className={`flex w-full items-center justify-between rounded-xl border p-3.5 text-left transition-colors cursor-pointer ${
                        selectedStudioId === st.id
                          ? "border-[var(--accent)] bg-[var(--accent-soft)]"
                          : "border-[var(--border)] bg-[var(--surface)]"
                      }`}
                    >
                      <div>
                        <p className="text-sm font-semibold text-[var(--ink)]">
                          {st.name}
                        </p>
                        <p className="font-mono text-xs text-[var(--ink-muted)]">
                          {st.total_rows} baris × {st.total_cols} kolom (
                          {st.seat_count} kursi)
                        </p>
                      </div>
                      <span className="text-xs font-semibold text-[var(--accent)]">
                        Preview Denah →
                      </span>
                    </button>
                  ))}
                </div>
              </>
            )}
          </section>
        </div>

        {/* Live Seat Layout Editor */}
        {selectedStudioId && (
          <section className="rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6 space-y-4">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <h2 className="text-lg font-bold text-[var(--ink)]">
                  3. Preview & Editor Denah Kursi
                </h2>
                <p className="text-xs text-[var(--ink-muted)]">
                  Klik kursi untuk mengubah status: Reguler → VIP (1.5x) →
                  Nonaktif (lorong/rusak).
                </p>
              </div>
              <div className="flex gap-4 text-xs text-[var(--ink)]">
                <span className="inline-flex items-center gap-1">
                  <Check className="h-3.5 w-3.5 text-[var(--status-valid)]" />{" "}
                  Reguler
                </span>
                <span className="inline-flex items-center gap-1">
                  <Crown className="h-3.5 w-3.5 text-[var(--ink)]" /> VIP (1.5x)
                </span>
                <span className="inline-flex items-center gap-1">
                  <Ban className="h-3.5 w-3.5 text-[var(--status-error)]" />{" "}
                  Nonaktif
                </span>
              </div>
            </div>

            {seatsQuery.isLoading ? (
              <div className="h-40 animate-pulse rounded-xl bg-[var(--surface-muted)]" />
            ) : (
              <div className="overflow-x-auto pb-2">
                <div className="mx-auto w-max space-y-1.5">
                  {Object.entries(seatRows).map(([rowLabel, rowList]) => (
                    <div key={rowLabel} className="flex items-center gap-1.5">
                      <span className="w-6 font-mono text-xs font-bold text-[var(--ink-muted)]">
                        {rowLabel}
                      </span>
                      {rowList.map((seat) => {
                        const nextAction = () => {
                          if (!seat.is_active) {
                            patchSeat.mutate({
                              seatId: seat.id,
                              type: "regular",
                              is_active: true,
                            });
                          } else if (seat.type === "regular") {
                            patchSeat.mutate({
                              seatId: seat.id,
                              type: "vip",
                              is_active: true,
                            });
                          } else {
                            patchSeat.mutate({
                              seatId: seat.id,
                              is_active: false,
                            });
                          }
                        };
                        return (
                          <button
                            key={seat.id}
                            type="button"
                            onClick={nextAction}
                            title={`${seat.row_label}${seat.seat_number} - klik untuk ubah`}
                            className={`flex h-8 w-8 items-center justify-center rounded-lg border font-mono text-[10px] font-semibold cursor-pointer ${
                              !seat.is_active
                                ? "border-[var(--status-error-border)] bg-[var(--status-error-soft)] text-[var(--status-error)]"
                                : seat.type === "vip"
                                  ? "border-[var(--ink)] bg-[var(--surface-muted)] text-[var(--ink)]"
                                  : "border-[var(--border-strong)] bg-[var(--surface)] text-[var(--ink)] hover:border-[var(--accent)]"
                            }`}
                          >
                            {!seat.is_active ? (
                              <Ban className="h-3 w-3" />
                            ) : seat.type === "vip" ? (
                              <Crown className="h-3 w-3" />
                            ) : (
                              `${seat.row_label}${seat.seat_number}`
                            )}
                          </button>
                        );
                      })}
                    </div>
                  ))}
                </div>
              </div>
            )}
          </section>
        )}
      </div>
    </AdminGuard>
  );
}
