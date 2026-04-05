CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Пользователи системы бронирования
CREATE TABLE IF NOT EXISTS users (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email      TEXT UNIQUE NOT NULL,
    password   TEXT NOT NULL DEFAULT '',
    role       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Переговорные комнаты
CREATE TABLE IF NOT EXISTS rooms (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        TEXT NOT NULL,
    description TEXT,
    capacity    INTEGER,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Расписание доступности переговорки (одно на комнату, неизменяемое)
CREATE TABLE IF NOT EXISTS schedules (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    room_id      UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE RESTRICT,
    days_of_week INTEGER[] NOT NULL,
    start_time   TIME NOT NULL,
    end_time     TIME NOT NULL
);

-- 30-минутные слоты, генерируемые из расписания
CREATE TABLE IF NOT EXISTS slots (
    id         UUID PRIMARY KEY,
    room_id    UUID NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
    start_time TIMESTAMPTZ NOT NULL,
    end_time   TIMESTAMPTZ NOT NULL,
    UNIQUE (room_id, start_time)
);

-- Покрывающий индекс для ListAvailable: range scan по (room_id, start_time) + index-only доступ к id и end_time
CREATE INDEX IF NOT EXISTS idx_slots_room_time_covering
    ON slots (room_id, start_time) INCLUDE (id, end_time);

-- Бронирования слотов пользователями
CREATE TABLE IF NOT EXISTS bookings (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slot_id         UUID NOT NULL REFERENCES slots(id) ON DELETE RESTRICT,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status          TEXT NOT NULL DEFAULT 'active',
    conference_link TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Только одна активная бронь на слот
CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_slot_active
    ON bookings (slot_id) WHERE status = 'active';

-- Быстрый поиск броней пользователя
CREATE INDEX IF NOT EXISTS idx_bookings_user_status ON bookings (user_id, status);
