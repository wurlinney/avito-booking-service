[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/uvnTmvcw)

# Тестовое задание для стажера Backend

Сервис бронирования переговорок. Администраторы создают переговорки и настраивают расписание их доступности, система сама формирует слоты для бронирования на основе расписания. Сотрудники просматривают свободные слоты и создают или отменяют брони.

## Требования

- Go 1.25 или выше
- PostgreSQL 16 или выше
- Docker и Docker Compose (для запуска через Docker)
- Make (опционально, для удобства использования команд)

## Быстрый старт

### Запуск через Docker Compose

Самый простой способ запустить сервис со всеми зависимостями.

С использованием Makefile:

```bash
make up
```

Или напрямую через Docker Compose:

```bash
docker compose up -d --build
```

Сервис будет доступен на порту 8080. База данных автоматически создается и миграции применяются при старте контейнера.

Для остановки:

```bash
make down
# или
docker compose down -v
```

Наполнение БД тестовыми данными:

```bash
make seed
```

### Локальный запуск

Для запуска на локальной машине:

1. Убедитесь, что PostgreSQL запущен и доступен

2. Создайте базу данных:

```bash
createdb booking_db
```

3. Настройте переменные окружения (см. раздел Конфигурация) или создайте файл `.env` на основе `.env.example`

4. Запустите сервис:

```bash
make build
./service
```

## Конфигурация

Все параметры конфигурации задаются через переменные окружения. Значения по умолчанию подходят для локальной разработки.

- `SERVER_HOST` - хост HTTP-сервера (по умолчанию пустой, слушает все интерфейсы)
- `SERVER_PORT` - порт HTTP-сервера (по умолчанию 8080)
- `SERVER_READ_TIMEOUT` - таймаут чтения запроса в секундах (по умолчанию 15)
- `SERVER_WRITE_TIMEOUT` - таймаут записи ответа в секундах (по умолчанию 15)
- `SERVER_IDLE_TIMEOUT` - таймаут idle-соединений в секундах (по умолчанию 60)
- `SERVER_SHUTDOWN_TIMEOUT` - таймаут graceful shutdown в секундах (по умолчанию 10)
- `SERVER_MAX_HEADER_BYTES` - макс. размер заголовков в байтах (по умолчанию 1048576)
- `SERVER_MAX_BODY_SIZE` - макс. размер тела запроса в байтах (по умолчанию 10485760)
- `DB_HOST` - хост PostgreSQL (по умолчанию localhost)
- `DB_PORT` - порт PostgreSQL (по умолчанию 5432)
- `DB_USER` - пользователь БД (по умолчанию booking)
- `DB_PASSWORD` - пароль БД (по умолчанию booking_secret)
- `DB_NAME` - имя БД (по умолчанию booking_db)
- `DB_SSLMODE` - режим SSL (по умолчанию disable)
- `DB_MIGRATIONS_PATH` - путь к миграциям (по умолчанию migrations)
- `DB_MAX_OPEN_CONNS` - макс. открытых соединений (по умолчанию 50)
- `DB_MAX_IDLE_CONNS` - макс. idle-соединений (по умолчанию 10)
- `DB_CONN_MAX_LIFETIME` - время жизни соединения в минутах (по умолчанию 5)
- `DB_PING_TIMEOUT` - таймаут пинга БД в секундах (по умолчанию 5)
- `JWT_SECRET` - секрет для подписи JWT (см. .env.example)
- `LOG_LEVEL` - уровень логирования: debug, info, warn, error (по умолчанию info)
- `LOG_FORMAT` - формат логов: json или text (по умолчанию json)

## Доступные команды

Полный список команд доступен через `make help`.

### Тестирование

```bash
make test              # запустить unit-тесты
make test-v            # unit-тесты с подробным выводом
make test-cover        # покрытие тестами по слоям
make test-integration  # интеграционные тесты (требуется Docker)
make test-e2e          # E2E тесты (требуется Docker)
```

### Качество кода

```bash
make fmt               # форматировать код
make fmt-check         # проверить форматирование
make vet               # запустить go vet
make lint              # запустить golangci-lint
make check             # все проверки (fmt, vet, lint, test)
```

### Сборка и запуск

```bash
make build             # собрать бинарный файл
make run               # запустить приложение локально
make clean             # удалить сгенерированные файлы
```

### Зависимости

```bash
make deps              # установить зависимости
make mod-tidy          # очистить go.mod
make mocks             # генерация моков (mockgen)
make swagger           # генерация Swagger-документации
```

### CI

```bash
make ci                # CI pipeline (fmt, vet, lint, test, cover)
make pre-commit        # проверки перед коммитом (fmt, vet, test)
```

### Нагрузочное тестирование

```bash
make load-test         # нагрузочное тестирование с k6
make k6-install        # проверить установку k6
```

### Docker

```bash
make up                # запустить проект со всеми зависимостями
make down              # остановить проект
make seed              # наполнить БД тестовыми данными
make docker-restart    # перезапустить контейнеры
make docker-build      # пересобрать образы
make docker-logs       # показать логи контейнеров
make docker-ps         # показать статус контейнеров
make docker-clean      # остановить и удалить все (включая volumes)
```

## API

Сервис предоставляет REST API для работы с переговорками, расписаниями, слотами и бронированиями. Полная спецификация API находится в файле `api.yaml`.

Основные эндпоинты:

- `POST /dummyLogin` - получить тестовый JWT по роли (admin / user)
- `POST /register` - регистрация пользователя (дополнительное задание)
- `POST /login` - авторизация по email и паролю (дополнительное задание)
- `POST /refresh` - обновить access-токен по refresh-токену
- `POST /rooms/create` - создать переговорку (только admin)
- `GET /rooms/list` - список переговорок (admin и user)
- `POST /rooms/{roomId}/schedule/create` - создать расписание (только admin, один раз)
- `GET /rooms/{roomId}/slots/list?date=...` - доступные слоты на дату (admin и user)
- `POST /bookings/create` - забронировать слот (только user)
- `GET /bookings/my` - мои брони (только user)
- `GET /bookings/list?page=1&pageSize=20` - все брони с пагинацией (только admin)
- `POST /bookings/{bookingId}/cancel` - отменить бронь (только user, своя)
- `GET /_info` - проверка здоровья сервиса

Swagger UI после запуска доступен по адресу `http://localhost:8080/swagger/index.html`.

Подробное описание всех эндпоинтов, запросов и ответов смотрите в `api.yaml`.

### Как получить токен

Для работы с API нужен JWT-токен. Самый простой способ - через dummyLogin:

```bash
curl -X POST http://localhost:8080/dummyLogin \
  -d '{"role":"admin"}' \
  -H 'Content-Type: application/json'
```

Для каждой роли возвращается фиксированный UUID пользователя. Полученный токен передается в заголовке:

```
Authorization: Bearer <token>
```

## Архитектура

Проект следует принципам Clean Architecture:

- `cmd/service/` - точка входа приложения, сборка зависимостей
- `internal/domain/` - доменные модели и бизнес-правила
- `internal/usecase/` - бизнес-логика (по папке на каждый сценарий)
- `internal/api/router.go` - маршруты и middleware
- `internal/api/server.go` - создание и graceful shutdown HTTP-сервера
- `internal/api/handler/` - HTTP-хендлеры (по папке на каждый эндпоинт)
- `internal/api/dto/` - DTO для JSON-ответов
- `internal/infrastructure/database/` - репозитории, миграции, подключение к БД
- `internal/infrastructure/middleware/` - auth, logger, recovery, request_id
- `internal/infrastructure/clients/` - мок внешнего сервиса конференций
- `internal/infrastructure/logger/` - настройка slog

Принципы:

- Зависимости направлены внутрь (domain не зависит от infrastructure)
- Usecases содержат бизнес-логику и работают через интерфейсы
- Handlers занимаются только HTTP-задачами (парсинг запроса, формирование ответа)
- Каждый handler и usecase изолирован в своей папке с контрактом и тестами

## Тестирование

Проект включает три уровня тестирования:

1. Unit-тесты - тестирование отдельных компонентов с моками (handlers, usecases, domain, middleware, dto)
2. Интеграционные тесты - тестирование репозиториев и бизнес-сценариев с реальной PostgreSQL через testcontainers
3. E2E тесты - полные сценарии через HTTP-запросы к реальному серверу с БД

### Запуск тестов

```bash
make test              # unit-тесты (без Docker)
make test-v            # unit-тесты с подробным выводом
make test-integration  # интеграционные тесты (требуется Docker)
make test-e2e          # E2E тесты (требуется Docker)
``

Моки генерируются с помощью `go.uber.org/mock`. Для генерации моков используйте команду `make generate`.

### Покрытие тестами

```bash
make test-cover
```

Результаты покрытия unit-тестами (handlers, middleware, domain, usecases):

```
ok  internal/api/handler/cancel_booking        coverage: 100.0%
ok  internal/api/handler/create_booking        coverage: 88.9%
ok  internal/api/handler/create_room           coverage: 84.6%
ok  internal/api/handler/create_schedule       coverage: 100.0%
ok  internal/api/handler/dummy_login           coverage: 85.7%
ok  internal/api/handler/info                  coverage: 100.0%
ok  internal/api/handler/list_available_slots  coverage: 100.0%
ok  internal/api/handler/list_bookings         coverage: 100.0%
ok  internal/api/handler/list_rooms            coverage: 100.0%
ok  internal/api/handler/login                 coverage: 84.6%
ok  internal/api/handler/my_bookings           coverage: 100.0%
ok  internal/api/handler/refresh               coverage: 76.5%
ok  internal/api/handler/register              coverage: 100.0%
ok  internal/infrastructure/middleware         coverage: 95.1%
ok  internal/domain/room                       coverage: 100.0%
ok  internal/domain/schedule                   coverage: 100.0%
ok  internal/domain/slot                       coverage: 100.0%
ok  internal/domain/user                       coverage: 100.0%
ok  internal/usecase/auth                      coverage: 83.9%
ok  internal/usecase/cancel_booking            coverage: 94.4%
ok  internal/usecase/create_booking            coverage: 100.0%
ok  internal/usecase/create_room               coverage: 87.5%
ok  internal/usecase/create_schedule           coverage: 92.6%
ok  internal/usecase/dummy_login               coverage: 86.7%
ok  internal/usecase/list_available_slots      coverage: 80.6%
ok  internal/usecase/list_bookings             coverage: 88.9%
ok  internal/usecase/list_rooms                coverage: 100.0%
ok  internal/usecase/login                     coverage: 90.0%
ok  internal/usecase/my_bookings               coverage: 100.0%
ok  internal/usecase/register                  coverage: 88.2%

total:  (statements)  90.9%
```

Итоги:

- Handlers: 76-100% (от 76.5% до 100% по отдельным хендлерам)
- Domain: 100%
- Usecases: 80-100% (от 80.6% до 100% по отдельным сценариям)
- Middleware: 95.1%
- Общее покрытие ключевых слоев: 90.9%

## Нагрузочное тестирование

Нагрузочное тестирование выполняется с помощью k6. Скрипт находится в `loadtest/k6_load_test.js`.

Профиль нагрузки соответствует требованиям ТЗ:

- RPS: 100
- Длительность: 2 минуты
- Целевой эндпоинт: `GET /rooms/{roomId}/slots/list?date=...`
- SLI времени ответа: p(50) < 200 мс
- SLI успешности: 99.9%

Тестовые данные:

- 20 комнат с расписанием пн-пт 08:00-20:00
- 7 дат (ближайшие рабочие дни) - рандомный выбор комнаты и даты на каждый запрос
- 25 бронирований создаются перед тестом, чтобы LEFT JOIN работал не по пустой таблице

Перед запуском убедитесь, что сервис запущен на http://localhost:8080:

```bash
make up
make load-test
```

Результаты нагрузочного тестирования:

```
 
         /\      Grafana   /‾‾/                                                                                                                    
    /\  /  \     |\  __   /  /                                                                                                                     
   /  \/    \    | |/ /  /   ‾‾\                                                                                                                   
  /          \   |   (  |  (‾)  |                                                                                                                  
 / __________ \  |_|\_\  \_____/ 


     execution: local
        script: loadtest/k6_load_test.js
        output: -

     scenarios: (100.00%) 1 scenario, 150 max VUs, 2m30s max duration (incl. graceful stop):
              * slots_load: 100.00 iterations/s for 2m0s (maxVUs: 50-150, gracefulStop: 30s)

INFO[0000] Rooms: 20                                     source=console
INFO[0000] Dates: 2026-04-06, 2026-04-07, 2026-04-08, 2026-04-09, 2026-04-10, 2026-04-13, 2026-04-14  source=console
INFO[0000] Bookings created: 25                          source=console


  █ THRESHOLDS 

    http_req_failed
    ✓ 'rate<0.001' rate=0.00%

    slots_duration_ms
    ✓ 'p(50)<200' p(50)=1.39ms
    ✓ 'p(95)<300' p(95)=8.01ms
    ✓ 'p(99)<500' p(99)=20.57ms

    slots_errors
    ✓ 'rate<0.001' rate=0.00%


  █ TOTAL RESULTS 

    checks_total.......: 36001   299.568144/s
    checks_succeeded...: 100.00% 36001 out of 36001
    checks_failed......: 0.00%   0 out of 36001

    ✓ dummyLogin ok
    ✓ status 200
    ✓ has slots
    ✓ response < 200ms

    CUSTOM
    slots_duration_ms..............: avg=2.33ms min=497.2µs med=1.39ms max=171.02ms p(90)=3.51ms p(95)=8.01ms
    slots_errors...................: 0.00%  0 out of 12000

    HTTP
    http_req_duration..............: avg=2.33ms min=497.2µs med=1.4ms  max=171.02ms p(90)=3.51ms p(95)=8.01ms
      { expected_response:true }...: avg=2.33ms min=497.2µs med=1.4ms  max=171.02ms p(90)=3.51ms p(95)=8.01ms
    http_req_failed................: 0.00%  0 out of 12072
    http_reqs......................: 12072  100.452394/s

    EXECUTION
    iteration_duration.............: avg=2.5ms  min=497.2µs med=1.5ms  max=171.02ms p(90)=4ms    p(95)=8.51ms
    iterations.....................: 12000  99.853274/s
    vus............................: 0      min=0          max=4 
    vus_max........................: 50     min=50         max=50

    NETWORK
    data_received..................: 46 MB  386 kB/s
    data_sent......................: 4.5 MB 38 kB/s




running (2m00.2s), 000/050 VUs, 12000 complete and 0 interrupted iterations
slots_load ✓ [======================================] 000/050 VUs  2m0s  100.00 iters/s
```

Итоги:

- Все пороги SLI пройдены
- Время ответа: p(50) = 1.39 мс, p(95) = 8.01 мс, p(99) = 20.57 мс (целевой показатель: 200 мс)
- Процент ошибок: 0.00% (целевой показатель: < 0.1%, SLI успешности 99.9%)
- Все проверки пройдены: 36001/36001 (100%)
- Стабильная работа при нагрузке 100 RPS на протяжении 2 минут (12000 итераций)

Результаты соответствуют требованиям ТЗ по всем показателям производительности.

## Работа с базой данных

### Схема и миграции

Структура БД описана в `migrations/000001_init_schema.up.sql`. Ключевые ограничения:

- `UNIQUE (room_id, start_time)` на таблице `slots` - слоты одной переговорки не пересекаются
- `idx_bookings_slot_active` - частичный уникальный индекс `UNIQUE (slot_id) WHERE status = 'active'`, гарантирует максимум одну активную бронь на слот
- `idx_bookings_user_status` - индекс `(user_id, status)` для быстрого поиска броней пользователя
- `idx_slots_room_time_covering` - покрывающий индекс `(room_id, start_time) INCLUDE (id, end_time)` для index-only scan при выборке доступных слотов
- `room_id UUID UNIQUE` на таблице `schedules` - одно расписание на переговорку, изменению не подлежит

### Менеджер транзакций

Для транзакций используется `github.com/avito-tech/go-transaction-manager`. Менеджер хранит транзакцию в `context.Context`, что позволяет переиспользовать соединение между репозиториями и гарантирует атомарность операций (например, при создании расписания сначала проверяется существование комнаты, затем создается расписание).

### Атомарное создание бронирования

Чтобы избежать race condition при одновременном бронировании одного слота, создание брони выполняется одним SQL-запросом через CTE:

```sql
WITH target_slot AS (
    SELECT id, start_time FROM slots WHERE id = $2
)
INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
SELECT $1, $2, $3, $4, $5, $6
FROM target_slot
WHERE start_time >= now()
RETURNING ...
```

Это позволяет в одном запросе проверить существование слота, убедиться что он не в прошлом, и создать бронь. Уникальный частичный индекс `idx_bookings_slot_active` не даст создать вторую активную бронь на тот же слот.

## Вопросы и их решение

### Подход к генерации слотов

Слоты генерируются при первом запросе доступных слотов на конкретную дату. Система нарезает 30-минутные интервалы из расписания, сохраняет в таблицу `slots` (с `ON CONFLICT DO NOTHING`) и возвращает.

Почему именно так:

- Не нужен фоновый процесс для генерации слотов наперед. Меньше движущихся частей, проще деплой.
- Слоты создаются только когда они реально нужны. Нет лишних записей в БД на даты, которые никто не запрашивал.
- UUID слотов детерминированные (UUID v5 от roomID + время начала), поэтому повторная генерация безопасна и идемпотентна.
- На горячем пути (повторные запросы) выполняется только один SELECT - расписание кешируется в памяти, а слоты уже есть в БД.

### Оптимизация эндпоинта списка слотов

Это самый нагруженный эндпоинт по ТЗ (100 RPS, время ответа до 200 мс). Чтобы уложиться в эти требования, я сделал несколько вещей:

- Расписание комнаты загружается из БД только один раз, потом хранится в памяти. Расписание нельзя изменить после создания, поэтому кеш никогда не устаревает.
- Слоты тоже генерируются один раз на каждую дату. Когда пользователь первый раз запрашивает слоты на какой-то день, система создает их и сохраняет в БД. Все следующие запросы на ту же дату просто читают готовые данные.
- В SQL-запросе использую LEFT JOIN вместо подзапроса NOT EXISTS - это позволяет PostgreSQL обработать данные за один проход, а не проверять каждый слот отдельно.
- На таблице слотов добавлен покрывающий индекс, чтобы PostgreSQL мог ответить на запрос не обращаясь к основной таблице, а только по индексу.
- Проверку "существует ли комната" убрал из основного пути. Если расписание для комнаты нашлось, значит комната точно есть (это гарантируется внешним ключом в БД).
- Пул соединений к БД увеличен до 50 открытых и 10 простаивающих, чтобы при 100 запросах в секунду соединения не заканчивались.

В итоге при обычном запросе (расписание уже в кеше, слоты уже в БД) выполняется всего один SQL-запрос.

### Поведение при сбоях Conference Service

При создании брони можно передать `createConferenceLink: true`. В этом случае система обращается к внешнему сервису за ссылкой на конференцию.

Принятое решение - бронь создается в любом случае, даже если сервис конференций недоступен:

- Если сервис ответил - ссылка сохраняется в брони.
- Если сервис упал или вернул ошибку - бронь создается без ссылки, ошибка логируется с уровнем WARN.

Почему: бронирование переговорки - основная операция. Если пользователь хочет забронировать комнату, а сервис конференций временно не работает, правильнее создать бронь без ссылки, чем отказать полностью.

Мок-клиент с вероятностью 10% возвращает ошибку для имитации реальных сбоев.

### Какие брони показывает /bookings/my

Эндпоинт возвращает только активные будущие брони пользователя. Отмененные брони не показываются - пользователю они уже не нужны, а если надо посмотреть историю, для этого есть админский эндпоинт `/bookings/list`.

### Идемпотентность отмены

Повторный вызов `POST /bookings/{id}/cancel` на уже отмененной брони не является ошибкой и возвращает 200 с текущим состоянием (status: cancelled). Это удобно для фронтенда - не нужно обрабатывать race condition, когда пользователь нажал кнопку отмены дважды.

### Refresh token

В ТЗ упоминается только один JWT-токен, но я решила добавить refresh token из соображений безопасности. Без него access token пришлось бы делать долгоживущим (например, 24 часа), и если он утечет, злоумышленник получит доступ на весь этот срок.

С refresh token схема работает так:

- Access token живет 15 минут и используется для авторизации запросов
- Refresh token живет 7 дней и используется только для получения нового access token
- Middleware проверяет поле `type` в JWT и не пропускает refresh token как access - нельзя авторизоваться refresh-токеном

Эндпоинты `/dummyLogin` и `/login` возвращают оба токена: `token` (access) и `refreshToken` (refresh).

## Дополнительные задания

Реализованы все дополнительные задания из ТЗ:

- Регистрация и авторизация по email/паролю (`/register`, `/login`)
- Опциональное создание ссылки на конференцию при бронировании (мок внешнего сервиса)
- Makefile с командами `make up` и `make seed`
- Swagger-документация (swaggo/swag)
- Конфигурация линтера (`.golangci.yml`)
