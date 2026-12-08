#!/usr/bin/env node
/**
 * CineTix Concurrency Proof Script (PRD Section 9.1 & 16)
 *
 * Fires N parallel POST /api/v1/bookings requests targeting the exact same seat
 * on an upcoming showtime and asserts:
 *   - Exactly 1 request succeeds (HTTP 201)
 *   - Exactly N - 1 requests fail with HTTP 409 (SEAT_TAKEN)
 *   - 0 deadlocks / 500 errors
 */

const API_URL = process.env.API_URL || "http://localhost:8080/api/v1";
const CONCURRENCY = Number(process.env.CONCURRENCY || 50);

async function main() {
  console.log(`CineTix Concurrency Test (${CONCURRENCY} parallel requests)`);
  console.log(`Target API: ${API_URL}`);

  // 1. Login as demo customer & grab session cookie
  const loginRes = await fetch(`${API_URL}/auth/demo`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ role: "customer" }),
  });
  if (!loginRes.ok) {
    throw new Error(`Demo login failed (${loginRes.status}): ${await loginRes.text()}`);
  }

  const rawCookies = loginRes.headers.getSetCookie
    ? loginRes.headers.getSetCookie()
    : [loginRes.headers.get("set-cookie")].filter(Boolean);
  const cookieHeader = rawCookies.map((c) => c.split(";")[0]).join("; ");
  if (!cookieHeader) {
    throw new Error("No session cookie returned from /auth/demo");
  }

  // 2. Find an upcoming showtime and an available seat
  const moviesRes = await fetch(`${API_URL}/movies?status=now_playing`);
  const { data: moviesData } = await moviesRes.json();
  if (!moviesData?.movies?.length) {
    throw new Error("No now_playing movies found");
  }

  let targetShowtimeId = null;
  let targetSeat = null;

  for (const movie of moviesData.movies) {
    const stRes = await fetch(`${API_URL}/movies/${movie.id}/showtimes`);
    const { data: stData } = await stRes.json();
    for (const cinema of stData?.cinemas || []) {
      for (const studio of cinema.studios || []) {
        for (const st of studio.showtimes || []) {
          const seatsRes = await fetch(`${API_URL}/showtimes/${st.id}/seats`);
          const { data: seatsData } = await seatsRes.json();
          const avail = (seatsData?.seats || []).find(
            (s) => s.status === "available"
          );
          if (avail) {
            targetShowtimeId = st.id;
            targetSeat = avail;
            break;
          }
        }
        if (targetSeat) break;
      }
      if (targetSeat) break;
    }
    if (targetSeat) break;
  }

  if (!targetShowtimeId || !targetSeat) {
    throw new Error("No available seat found across upcoming showtimes");
  }

  const seatLabel = `${targetSeat.row_label}${targetSeat.seat_number}`;
  console.log(
    `Selected showtime_id=${targetShowtimeId}, seat_id=${targetSeat.id} (${seatLabel})`
  );

  // 3. Fire N concurrent requests simultaneously
  const t0 = performance.now();
  const requests = Array.from({ length: CONCURRENCY }, (_, idx) =>
    fetch(`${API_URL}/bookings`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Cookie: cookieHeader,
      },
      body: JSON.stringify({
        showtime_id: targetShowtimeId,
        seat_ids: [targetSeat.id],
      }),
    }).then(async (res) => {
      const body = await res.json().catch(() => ({}));
      return { idx, status: res.status, body };
    })
  );

  const results = await Promise.all(requests);
  const elapsedMs = Math.round(performance.now() - t0);

  const counts = {};
  let winnerBookingId = null;
  for (const r of results) {
    counts[r.status] = (counts[r.status] || 0) + 1;
    if (r.status === 201) {
      winnerBookingId = r.body?.data?.booking?.id;
    }
  }

  console.log(`Completed in ${elapsedMs} ms`);
  console.log("HTTP status breakdown:", counts);

  const created = counts[201] || 0;
  const conflicts = counts[409] || 0;

  // Clean up test lock so demo seat remains tidy
  if (winnerBookingId) {
    await fetch(`${API_URL}/bookings/${winnerBookingId}/cancel`, {
      method: "POST",
      headers: { Cookie: cookieHeader },
    }).catch(() => {});
  }

  if (created !== 1 || conflicts !== CONCURRENCY - 1) {
    console.error(
      `FAIL: expected 1x 201 and ${CONCURRENCY - 1}x 409, got ${JSON.stringify(counts)}`
    );
    process.exit(1);
  }

  console.log(
    `PASS: Exactly 1 request succeeded (201) and ${conflicts} requests rejected cleanly (409 SEAT_TAKEN).`
  );
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
