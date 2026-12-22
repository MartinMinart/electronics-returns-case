# Контекст проекта «Электик»

Дата: 2026-12-22. Режим: только чтение и правка файлов; ничего не запускалось (ни docker, ни go, ни psql, ни npm).

## Бизнес-контекст

«Электик» – оптовая торговля электроникой, модель кросс-докинга (товар поставщика передаётся клиенту через наш склад), клиентские возвраты. Цель – сократить финансовые потери от возвратов.

Известные цифры за сентябрь 2026: 240 возвратов поступило на склад; 130 отправлено поставщикам; 24 отказа (9 – нарушение срока / deadline, 5 – упаковка / packaging, 4 – правила поставщика / policy, 6 – прочие / other); 160 позиций остаются на складе на 2,4 млн руб. (часть – с предыдущих месяцев).

## Текущее состояние

- Ребренд: добавлен `../web/src/assets/electik.svg`, старый логотип удалён; `../web/src/layouts/AppShell.vue` – импорт `electik.svg`, `document.title` и `aria-label` с «Электик».
- Фавикон и превью ссылки: `../web/public/favicon.svg` (32×32, «Э» на `#1f3a5f`) и `../web/public/og-image.svg` (1200×630); в `../web/index.html` – title «Электик – управление возвратами», description 140 символов, theme-color, Open Graph и Twitter-мета. Vite копирует `../web/public/` в `dist/` сам (`publicDir` не переопределён). SVG-превью не показывают Telegram, WhatsApp, Facebook и X: для них нужен PNG 1200×630 и абсолютный URL в `og:image`.
- `../web/public/favicon.svg` синхронизирован с `../web/src/assets/electik-mark.svg` (знак «Э», 32×32); при смене знака обновлять оба. Горизонтальный `../web/src/assets/electik.svg` с надписью остаётся для `AppShell.vue`.
- Сборка и документы: добавлен `../web/package-lock.json` (Dockerfile.web делает `npm ci`, без lock образ не собирался), CI `../.github/workflows/ci.yml` (go vet, go test, npm ci, npm run build), `docs/API.md`, `docs/SPEC.md`, `docs/DECISIONS.md`, `docs/PLAN.md`, `docs/PROGRESS.md`, `docs/AGENTS.md`, `../LICENSE` (MIT), `../.env.example`. Схема в `../db/init/001-schema.sql` переведена на `CREATE TABLE IF NOT EXISTS`, сид не менялся: повторное применение требует `docker compose down -v`.
- Стенд закрыт от индексации: `../web/public/robots.txt` (`Disallow: /`), `noindex, nofollow` в `../web/index.html` и `X-Robots-Tag` в `../docker/nginx.conf`; при публикации в портфолио убрать `Disallow` и `noindex`.
- Go: `../go.mod` – `module electik.local/returns`; все импорты в `.go` переписаны на `electik.local/returns/...`; вхождений `assessment.local/returns` нет. Сборка не запускалась (Go локально не установлен).
- Мусор удалён: `.kilo/` (worktree `locrian-zydeco`) и `.gigacode_vsc/`; worktree отвязан. В `.gitignore` добавлены `.kilo/` и `.gigacode_vsc/`.
- `../compose.yaml` сохраняет технические имена `assessment` (`POSTGRES_DB` / `POSTGRES_USER` / `POSTGRES_PASSWORD`, DSN) – не трогать. Контейнер БД – `postgres:16-alpine`, порт `127.0.0.1:${PG_PORT:-5433}:5432`, volume `pg_data`; healthcheck ждёт `pg_isready` и строку `dataset_metadata WHERE id = 1`.
- БД переведена на PostgreSQL 16 (ADR-8): драйвер `github.com/lib/pq`, `../internal/repository/postgres.go` (из `mysql.go`) читает все 10 таблиц, `cmd/server/main.go` вызывает `OpenPostgres`, DSN – `postgres://...` или key=value. `db/init/001-schema.sql` – типы PostgreSQL, 13 индексов и CHECK на месте; сид `db/init/003-my-seed.sql` – `BEGIN;`/`COMMIT;`, булевы значения `TRUE`/`FALSE`, данные не менялись.
- Логика возвратов на месте: `../internal/service/register.go`, `../internal/service/priority.go`, `../internal/httpapi/server.go` (`/api/returns`, `/api/returns/{id}`, `/api/returns-priority`, `/api/operations`, `/api/meta`, `/api/snapshot`, `/healthz`), `../web/src/pages/RegisterPage.vue` («Реестр возвратов»), `PriorityReturnsPage.vue` («Возвраты», `/returns-priority`), `ReturnDialog.vue`, `OperationsPage.vue`.
- БД инициализируется из `../db/init/001-schema.sql` (схема, 10 таблиц) и `../db/init/003-my-seed.sql` (данные, все 10 таблиц в FK-порядке, `COMMIT;` в конце). В `../db/init/` только эти два файла.
- Документация: `../README.md` и `docs/ANSWER.md` переписаны под «Электик» (без старого бренда и отрасли), стиль – короткое тире, без штампов.

## Что требует доработки

1. `../render.yaml` настроен на внешнюю PostgreSQL 16 (Aiven free: без ограничения по времени, диск 1 GB); при деплое нужен DSN с `sslmode=require` и ручной запуск `../db/init` через `psql` – это ожидаемо.
2. Fallback на SQLite/embedded для Render не реализован (SQL в `../db/init` под PostgreSQL 16).

## Тест и Render

- `../internal/service/priority_test.go` – 17 тестов (14 расчётных, включая фильтры `age_bucket`/`reason`, и 3 инварианта), `../internal/httpapi/server_test.go` – 10 тестов валидации маршрутов и `../internal/repository/postgres_test.go` – 5 тестов разбора DSN и синтаксиса запросов; всего 32 теста, все без реальной БД. Изолированные тесты на фикстуре `DatasetSource(sampleDataset())`: решённые позиции (accepted/rejected/partial) не попадают в `cases`, пустой набор не падает и даёт missing-доли, сумма неотрицательна, доля отказов считается от `dispatched` (при `dispatched=0` – missing), отменённые `reversal` отказы не учитываются, складской срез не зависит от периода. Запуск: `go test ./...`.
- `../render.yaml` – два сервиса `type: web` (`electik-api`, `electik-web`), `runtime: docker`, план `free`, регион `frankfurt`, `healthCheckPath: /healthz`. `DATABASE_DSN` и `API_UPSTREAM` – `sync: false`, паролей и ключей нет. Комментарии в `../render.yaml` описывают внешнюю PostgreSQL 16 (Aiven free) и одноразовый запуск `../db/init/001-schema.sql` + `../db/init/003-my-seed.sql` через `psql`.
- `../docker/nginx.conf` – шаблон с плейсхолдером `__API_UPSTREAM__`, `../docker/entrypoint.web.sh` подставляет `API_UPSTREAM` (по умолчанию `http://api:8081` для compose) в `/tmp/nginx.conf` и запускает `nginx -c /tmp/nginx.conf`; `Dockerfile.web` переведён на этот entrypoint.

## Страница «Возвраты» (`/returns-priority`)

- `../web/src/pages/PriorityReturnsPage.vue` + маршрут в `../web/src/router/index.ts` + пункт «Возвраты» в сайдбаре `AppShell.vue`.
- API: `GET /api/returns-priority?from=&to=&supplier_id=` (`../internal/service/priority.go`, расчёт в `Priority.Report`).
- Стартовый период страницы – сентябрь 2026 (последний месяц из `default_to`), дальше выбор периода и поставщика через `FilterBar`.
- Метрики: доля решений за 48 ч (125 из 241 = 51,9% за сентябрь; решение – первая отправка или событие принятия/отказа), доля отказов (24 / 130 = 18,5% от отправок; 24 / 240 = 10% от всех возвратов), замороженный капитал (160 позиций = 2 400 000 ₽; 25 позиций старше 30 дней = 363 065,71 ₽).
- Графики: возраст складских позиций (0–30: 135, 31–60: 4, 61–90: 19, более 90: 2) и причины отказов (deadline 9, packaging 5, policy 4, other 6).
- Таблица приоритетных случаев: 137 позиций (из 160 складских исключены позиции с решением поставщика: 23 rejected и 1 partial), сортировка по сумме или возрасту, причина приоритета и следующее действие; складской срез не зависит от периода, только от поставщика.
- Причины приоритета: позиция не отправлена поставщику (`not_sent`), ожидает ответа (`pending`), не решена более 90 дней (`old`). Позиции с решением поставщика входят в капитал и график возраста, но не в `cases`.

## Данные (`../db/init/003-my-seed.sql`)

Весь набор данных полностью электронный:

- `suppliers.name`: SUP-A ТехноОпт, SUP-B ЭлектроСнаб, SUP-C ЧипТрейд, SUP-D СитиДайн, SUP-E ГлобалЭлектро, SUP-F МикронТрейд, SUP-G ДигиталОпт, SUP-H ПроЭлектро (id `SUP-A…SUP-H`).
- `return_lines.product`: 12 электронных названий – Ноутбук 15.6, SSD 1TB NVMe, Монитор 27", Роутер Wi-Fi 6, Кабель HDMI 2m, Блок питания 750W, Материнская плата, Наушники беспроводные, Планшет 10", Веб-камера HD, Клавиатура механическая, Мышь беспроводная (по 28–29 строк на товар). Все товары в данных – электронные.
- `dataset_metadata`: id=1, version=`electronics-1.0.0`, as_of=`2026-09-30 23:59:59`, timezone=`Europe/Moscow`, currency=`RUB`, default_from=`2026-07-01`, default_to=`2026-09-30`, source_hashes=`{}`.
- `supplier_policies`: `valid_from` NOT NULL у всех; `valid_to` NULL у действующих, `POL-A-OLD` – `2026-07-31`; `POL-A` – `valid_from='2026-08-01'`.

### Строк в 003-my-seed.sql

| Таблица | Строк |
|---|---:|
| dataset_metadata | 1 |
| suppliers | 8 |
| supplier_policies | 9 |
| return_lines | 342 |
| supplier_returns | 190 |
| supplier_return_lines | 190 |
| return_events | 382 |
| stock_movements | 570 |
| financial_entries | 16 |
| shipments | 1056 |

### Контрольные цифры (сентябрь 2026, cutoff as_of 2026-09-30 23:59:59, с учётом reversal)

- `return_lines` всего 342 (апрель–сентябрь); за сентябрь – 241 posted-строка, это 240 разных `return_id` (у R-110 две строки: RL-110 и RL-110-B); `RL-900` имеет `posted=0` и не считается.
- Отправлено поставщикам: 130 `supplier_returns` с `dispatched_at` в сентябре и `posted=1`.
- Отказы: 24 видимых `rejected` события: deadline 9, packaging 5, policy 4, other 6 (сырых rejected-строк 28; cutoff и дедупликация наблюдений `EV-0002/0004/0006` по `event_id` в `VisibleEvents` дают 24).
- Склад: 160 строк `return_lines` с положительным остатком по `stock_movements` (KnownAt), сумма ровно 2 400 000.00 руб. (240 000 000 копеек), 309 шт.
- Нюанс: `default_from` в metadata = 2026-07-01, поэтому период по умолчанию в UI – июль–сентябрь; цифры 240/130 относятся к окну 2026-09-01…2026-09-30. Складские 160/2,4 млн – срез на as_of и от периода не зависят.

## Структура таблиц (из 001-schema.sql)

1. `dataset_metadata` – `id SMALLINT PK CHECK (id=1)`, `version`, `as_of TIMESTAMP`, `timezone`, `currency VARCHAR(3)`, `default_from DATE`, `default_to DATE`, `source_hashes JSONB`.
2. `suppliers` – `id VARCHAR(32) PK`, `name`.
3. `supplier_policies` – `id PK`, `supplier_id FK`, `valid_from DATE NOT NULL`, `valid_to DATE NULL`, `confirmed BOOLEAN`, `window_days INT NULL (>0)`, `starts_at`, `ends_at`, `include_first_day`, `calendar`, `requires_packaging`, `accepts_good_quality`.
4. `return_lines` – `id PK`, `return_id`, `supplier_id FK`, `policy_id FK`, `customer_id`, `product`, `quantity INT (>0)`, `unit_book_cost_minor BIGINT (>=0)`, `supplier_shipped_at TIMESTAMP NULL`, `requested_at TIMESTAMP NULL`, `warehouse_received_at TIMESTAMP NOT NULL`, `packaging_complete BOOLEAN NULL`, `quality`, `posted BOOLEAN`.
5. `supplier_returns` – `id PK`, `supplier_id FK`, `dispatched_at`, `posted`.
6. `supplier_return_lines` – `id PK`, `supplier_return_id FK`, `return_line_id FK`, `quantity INT (>0)`.
7. `return_events` – `delivery_id BIGINT GENERATED BY DEFAULT AS IDENTITY PK`, `event_id`, `allocation_id FK`, `type`, `occurred_at`, `recorded_at`, `quantity INT (>=0)`, `reason NULL`, `reverses_event_id NULL`.
8. `stock_movements` – `id PK`, `return_line_id FK`, `quantity_delta INT`, `value_delta_minor BIGINT`, `occurred_at`, `recorded_at`.
9. `financial_entries` – `id PK`, `return_line_id FK`, `type`, `amount_minor BIGINT (>=0)`, `occurred_at`.
10. `shipments` – `id PK`, `supplier_id FK`, `shipped_at`, `quantity INT (>0)`, `amount_minor BIGINT (>=0)`.

### Порядок FK (он же порядок INSERT в 003)

`dataset_metadata` → `suppliers` → `supplier_policies` → `return_lines` → `supplier_returns` → `supplier_return_lines` → `return_events` → `stock_movements` → `financial_entries` → `shipments`.

### Коды

- `return_events.reason`: `deadline`, `packaging`, `policy`, `other`.
- `return_events.type`: `received`, `accepted`, `rejected`, `reversal`.
- `return_lines.quality`: `good`, `defective`.

### Форматы id

`RL-NNN` (return_lines; есть RL-110-B), `SR-NNN` (supplier_returns), `AL-NNN` (supplier_return_lines), `EV-NNNN` (return_events.event_id), `M-NNNN` (stock_movements), `SH-NNNN` (shipments), `R-NNN` (return_id), `CL-NNN` (customer_id). Поставщики `SUP-A…SUP-H`; политики `POL-A…POL-H` + `POL-A-OLD`.

## Важные ограничения

- Локально Docker и Go не установлены; проверка в Codespaces. Node v24 доступен. В текущей сессии ничего не запускать (ни docker, ни go, ни psql, ни npm).
- Shell-команды с пробелами в пути (`work folder`) не использовать; обращаться к файлам через инструменты с рабочей директорией.
- Техническое имя `assessment` в `../compose.yaml` (БД, пользователь, пароль, DSN) остаётся – это не бренд.

## Что проверить в Codespaces

1. `go mod tidy` – подтянуть `github.com/lib/pq` и обновить `go.sum` при необходимости; затем `docker compose down -v && docker compose up --build` – PostgreSQL инициализируется `001-schema.sql` + `003-my-seed.sql`. Счётчики psql: `return_lines` 342, `suppliers` 8, `return_events` 382, `stock_movements` 570, `financial_entries` 16, `shipments` 1056.
2. `GET /api/meta` – version `electronics-1.0.0`, default_from `2026-07-01`, default_to `2026-09-30`, 8 поставщиков с электронными именами.
3. `GET /api/operations?from=2026-09-01&to=2026-09-30` – поступления за сентябрь.
4. `GET /api/returns?from=2026-09-01&to=2026-09-30` – 240 разных возвратов; `GET /api/returns/RL-001` – детализация с политикой/отгрузками/событиями.
5. `GET /api/snapshot` – 342 return_lines, 382 return_events, 570 stock_movements, 1056 shipments, `source_hashes` = `{}`.
6. `GET /api/returns-priority?from=2026-09-01&to=2026-09-30` – 51,9% решений за 48 ч, 18,5% отказов от отправок, 10% от возвратов, 160 позиций / 2 400 000 ₽, 25 позиций старше 30 дней, причины 9/5/4/6, `cases.length` = 137.
7. UI: бренд «Электик», «Реестр возвратов», «Возвраты», «Операционные показатели»; товары только электронные.
8. `go test ./...` – 32 теста (17 в `priority_test.go`, 10 в `server_test.go`, 5 в `postgres_test.go`) проходят без БД; `go vet ./...` без замечаний.
9. `npm --prefix web run build` – сборка и `vue-tsc --noEmit` без ошибок.
10. Render и Aiven: создать PostgreSQL 16 free в Aiven, залить `../db/init/001-schema.sql` и `../db/init/003-my-seed.sql` через `psql "postgres://...?...sslmode=require" -f ...`, применить Blueprint `../render.yaml`, задать `DATABASE_DSN` (с `sslmode=require`) и `API_UPSTREAM` (например `http://electik-api:8081`), передеплоить `electik-api` и `electik-web`, проверить `/healthz` и `/api/returns-priority` через домен web-сервиса.
