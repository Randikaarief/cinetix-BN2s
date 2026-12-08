export const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

export class ApiError extends Error {
  status: number;
  code: string;
  details?: Record<string, unknown>;

  constructor(
    status: number,
    code: string,
    message: string,
    details?: Record<string, unknown>
  ) {
    super(message);
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

export async function apiFetch<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const url = path.startsWith("http") ? path : `${API_BASE_URL}${path}`;
  const headers = new Headers(options.headers);
  if (!headers.has("Content-Type") && options.body) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(url, {
    ...options,
    headers,
    credentials: "include",
    cache: "no-store",
  });

  let payload: Record<string, unknown> | null = null;
  const contentType = res.headers.get("content-type") || "";
  if (contentType.includes("application/json")) {
    payload = (await res.json()) as Record<string, unknown>;
  }

  if (!res.ok) {
    const errObj = (payload?.error as Record<string, unknown> | undefined) || {};
    throw new ApiError(
      res.status,
      (errObj.code as string) || "HTTP_ERROR",
      (errObj.message as string) || `Terjadi kesalahan (${res.status})`,
      errObj.details as Record<string, unknown> | undefined
    );
  }

  return ((payload?.data as T) ?? (payload as T));
}

export interface User {
  id: number;
  name: string;
  email: string;
  role: "customer" | "admin";
  is_demo: boolean;
  created_at: string;
}

export interface Movie {
  id: number;
  tmdb_id: number;
  title: string;
  overview: string;
  poster_url: string;
  backdrop_url: string;
  trailer_key: string;
  duration_mins: number;
  rating: number;
  release_date: string | null;
  status: "now_playing" | "coming_soon" | "archived";
  synced_at: string;
  upcoming_showtime_count: number;
}

export interface Cinema {
  id: number;
  name: string;
  city: string;
  address: string;
  is_core: boolean;
  studio_count: number;
}

export interface Studio {
  id: number;
  cinema_id: number;
  name: string;
  total_rows: number;
  total_cols: number;
  is_core: boolean;
  seat_count: number;
}

export interface SeatMapItem {
  id: number;
  row_label: string;
  seat_number: number;
  type: "regular" | "vip";
  price_multiplier: number;
  seat_price: number;
  is_active: boolean;
  status: "available" | "locked" | "sold" | "disabled";
}

export interface ShowtimeDetail {
  id: number;
  movie_id: number;
  movie_title: string;
  poster_url: string;
  duration_mins: number;
  cinema_id: number;
  cinema_name: string;
  city: string;
  studio_id: number;
  studio_name: string;
  total_rows: number;
  total_cols: number;
  start_time: string;
  end_time: string;
  base_price: number;
}

export interface CinemaShowtimeGroup {
  cinema_id: number;
  cinema_name: string;
  city: string;
  address: string;
  studios: {
    studio_id: number;
    studio_name: string;
    showtimes: {
      id: number;
      start_time: string;
      end_time: string;
      price: number;
      total_seats: number;
      available_seats: number;
    }[];
  }[];
}

export interface BookingDetail {
  id: number;
  booking_code: string;
  user_id: number;
  showtime_id: number;
  total_price: number;
  status: "pending" | "paid" | "expired";
  qr_token?: string | null;
  is_used: boolean;
  used_at: string | null;
  expires_at: string;
  paid_at: string | null;
  created_at: string;
  movie_id: number;
  movie_title: string;
  poster_url: string;
  cinema_name: string;
  city: string;
  studio_name: string;
  start_time: string;
  end_time: string;
  seats: {
    seat_id: number;
    row_label: string;
    seat_number: number;
    label: string;
    type: "regular" | "vip";
    price: number;
  }[];
}
