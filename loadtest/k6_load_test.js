import http from "k6/http";
import { check } from "k6";
import { Trend, Rate } from "k6/metrics";

const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";
const ROOMS_COUNT = 20;

const slotsDuration = new Trend("slots_duration_ms", true);
const slotsErrors = new Rate("slots_errors");

export const options = {
  scenarios: {
    slots_load: {
      executor: "constant-arrival-rate",
      rate: 100,
      timeUnit: "1s",
      duration: "2m",
      preAllocatedVUs: 50,
      maxVUs: 150,
    },
  },
  thresholds: {
    slots_duration_ms: ["p(50)<200", "p(95)<300", "p(99)<500"],
    slots_errors: ["rate<0.001"],
    http_req_failed: ["rate<0.001"],
  },
};

function getNextWeekdays(count) {
  const dates = [];
  const now = new Date();
  let d = new Date(now);
  d.setUTCDate(d.getUTCDate() + 1);

  while (dates.length < count) {
    const day = d.getUTCDay();
    if (day >= 1 && day <= 5) {
      const yyyy = d.getUTCFullYear();
      const mm = String(d.getUTCMonth() + 1).padStart(2, "0");
      const dd = String(d.getUTCDate()).padStart(2, "0");
      dates.push(`${yyyy}-${mm}-${dd}`);
    }
    d.setUTCDate(d.getUTCDate() + 1);
  }
  return dates;
}

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role: "admin" }),
    { headers: { "Content-Type": "application/json" } }
  );
  check(loginRes, { "dummyLogin ok": (r) => r.status === 200 });
  const adminToken = JSON.parse(loginRes.body).token;

  const loginUserRes = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role: "user" }),
    { headers: { "Content-Type": "application/json" } }
  );
  const userToken = JSON.parse(loginUserRes.body).token;

  const headers = {
    "Content-Type": "application/json",
    Authorization: `Bearer ${adminToken}`,
  };

  const roomIds = [];
  for (let i = 0; i < ROOMS_COUNT; i++) {
    const roomRes = http.post(
      `${BASE_URL}/rooms/create`,
      JSON.stringify({ name: `Load Room ${i}`, capacity: 10 + i }),
      { headers }
    );
    if (roomRes.status === 201) {
      const id = JSON.parse(roomRes.body).room.id;
      roomIds.push(id);

      http.post(
        `${BASE_URL}/rooms/${id}/schedule/create`,
        JSON.stringify({
          daysOfWeek: [1, 2, 3, 4, 5],
          startTime: "08:00",
          endTime: "20:00",
        }),
        { headers }
      );
    }
  }

  const testDates = getNextWeekdays(7);

  console.log(`Rooms: ${roomIds.length}`);
  console.log(`Dates: ${testDates.join(", ")}`);

  // Бронируем часть слотов чтобы создать реалистичную нагрузку на LEFT JOIN
  let bookingsCreated = 0;
  for (const roomId of roomIds.slice(0, 5)) {
    const slotsRes = http.get(
      `${BASE_URL}/rooms/${roomId}/slots/list?date=${testDates[0]}`,
      { headers: { Authorization: `Bearer ${adminToken}` } }
    );
    if (slotsRes.status === 200) {
      const slots = JSON.parse(slotsRes.body).slots;
      for (const slot of slots.slice(0, 5)) {
        const bookRes = http.post(
          `${BASE_URL}/bookings/create`,
          JSON.stringify({ slotId: slot.id }),
          {
            headers: {
              "Content-Type": "application/json",
              Authorization: `Bearer ${userToken}`,
            },
          }
        );
        if (bookRes.status === 201) bookingsCreated++;
      }
    }
  }
  console.log(`Bookings created: ${bookingsCreated}`);

  return { adminToken, roomIds, testDates };
}

export default function (data) {
  const roomId =
    data.roomIds[Math.floor(Math.random() * data.roomIds.length)];
  const date =
    data.testDates[Math.floor(Math.random() * data.testDates.length)];

  const res = http.get(
    `${BASE_URL}/rooms/${roomId}/slots/list?date=${date}`,
    {
      headers: { Authorization: `Bearer ${data.adminToken}` },
      tags: { name: "ListAvailableSlots" },
    }
  );

  const ok = check(res, {
    "status 200": (r) => r.status === 200,
    "has slots": (r) => {
      const body = JSON.parse(r.body);
      return body.slots && body.slots.length > 0;
    },
    "response < 200ms": (r) => r.timings.duration < 200,
  });

  slotsDuration.add(res.timings.duration);
  slotsErrors.add(!ok);
}
