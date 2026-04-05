-- Тестовые данные для make seed
-- Пользователи (фиксированные UUID совпадают с dummyLogin)
INSERT INTO users (id, email, password, role)
VALUES
    ('00000000-0000-0000-0000-000000000001', 'admin@dummy.local', '', 'admin'),
    ('00000000-0000-0000-0000-000000000002', 'user@dummy.local', '', 'user')
ON CONFLICT (id) DO NOTHING;

-- Переговорки
INSERT INTO rooms (id, name, description, capacity)
VALUES
    ('a0000000-0000-0000-0000-000000000001', 'Комната А', 'Большая переговорка на 3 этаже', 10),
    ('a0000000-0000-0000-0000-000000000002', 'Комната Б', 'Маленькая переговорка на 2 этаже', 4),
    ('a0000000-0000-0000-0000-000000000003', 'Комната В', NULL, NULL)
ON CONFLICT (id) DO NOTHING;

-- Расписания
INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
VALUES
    ('b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', ARRAY[1,2,3,4,5], '09:00', '18:00'),
    ('b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000002', ARRAY[1,3,5], '10:00', '16:00')
ON CONFLICT (room_id) DO NOTHING;
