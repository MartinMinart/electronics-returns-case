# Журнал прогресса

Записи по этапам плана. Локально ничего не запускалось: Docker и Go не установлены, проверка в Codespaces. Статические проверки отмечены отдельно.

## Этап 1. База

**Сделано.** Собран каркас стенда: MySQL 8.4, схема из 10 таблиц, Go API, Vue 3 + Vite + TypeScript, nginx, Docker Compose.
API отдаёт `/api/meta`, `/api/snapshot`, `/api/operations`, `/api/returns`, `/api/returns/{id}`, `/healthz`; UI включает реестр возвратов и операционные показатели.

**Проверки.** Не запускалось локально (нет Docker и Go), проверка в Codespaces: `docker compose down -v && docker compose up --build`, `go test ./internal/service/...`, `npm --prefix web run build`.
Статически: в `db/init/001-schema.sql` 10 таблиц; состав сервисов совпадает с `compose.yaml`.

**Изменено.** `compose.yaml`, `Dockerfile.api`, `Dockerfile.web`, `cmd/server/main.go`, `internal/domain`, `internal/repository`, `internal/httpapi`, `internal/service`, каркас `web/`.

**Создано.** Базовые файлы стенда; сид этого этапа позже заменён на `003-my-seed.sql`.

**Известно.** `assessment` в `compose.yaml` – техническое имя БД и DSN, не бренд.
`db/init` применяется только на пустом volume; после правок схемы или сида нужен `down -v`.

**Следующий шаг.** Ребренд «Электик» (этап 2).

## Этап 2. Ребренд «Электик»

**Сделано.** Добавлен `web/src/assets/electik.svg`; старый логотип удалён; `AppShell.vue` использует новый логотип, `document.title` и `aria-label` с «Электик».
`go.mod` переведён на `module electik.local/returns`, импорты в `.go` обновлены; README и ANSWER переписаны под «Электик».

**Проверки.** Статически: grep не находит `assessment.local/returns`; старый логотип отсутствует (в `git status` видно удаление файла логотипа); SVG разобран как XML.
Не запускалось локально (нет Docker и Go), проверка в Codespaces: `npm --prefix web run build`.

**Изменено.** `go.mod`, импорты Go, `web/src/layouts/AppShell.vue`, страницы UI, `README.md`, `docs/ANSWER.md`.

**Создано.** `web/src/assets/electik.svg`.

**Известно.** Модуль называется `electik.local/returns`; техническое имя `assessment` в `compose.yaml` оставлено.

**Следующий шаг.** Новый электронный сид (этап 3).

## Этап 3. Сид

**Сделано.** `db/init/003-my-seed.sql` заменил `002-seed.sql`: все 10 таблиц в порядке внешних ключей, `COMMIT;` в конце.
8 поставщиков `SUP-A…SUP-H`, 12 электронных товаров, метаданные `electronics-1.0.0`, `as_of = 2026-09-30 23:59:59`, `Europe/Moscow`.

**Проверки.** Статически: в `db/init/` два файла – `001-schema.sql` и `003-my-seed.sql`; INSERT идут в FK-порядке; строк по таблицам 1/8/9/342/190/190/382/570/16/1056.
Не запускалось локально (нет Docker и Go), проверка в Codespaces: `docker compose down -v && docker compose up --build` и сверка `/api/snapshot`.

**Изменено.** `db/init/` – удалён `002-seed.sql`, обновлена схема `001-schema.sql`.

**Создано.** `db/init/003-my-seed.sql`.

**Известно.** Сентябрь: 241 posted-строка возврата, 240 разных `return_id` (у R-110 строки RL-110 и RL-110-B); 28 сырых `rejected` после среза и дедупликации дают 24.
Склад: 160 позиций на 2 400 000 ₽; 135 – сентябрь, 25 – июнь–август; 25 старше 30 дней на 363 065,71 ₽.

**Следующий шаг.** Обновить документы (этап 4).

## Этап 4. Документы

**Сделано.** `README.md` и `docs/ANSWER.md` переписаны под «Электик»: цифры сентября 2026, разбор знаменателя 24/130 против 24/240, первые два дня, первое решение и рискованное предположение.
Создан `docs/CONTEXT.md`: бизнес-контекст, текущее состояние, структура таблиц, контрольные цифры, что проверить в Codespaces.

**Проверки.** Статически: цифры 240/130/24/160/2 400 000 совпадают между README, ANSWER и CONTEXT; длинное тире (U+2014) не используется; старый бренд не найден.
Команды не запускались; проверка документальная.

**Изменено.** `README.md`, `docs/ANSWER.md`.

**Создано.** `docs/CONTEXT.md`.

**Известно.** `docs/API.md` и `docs/SPEC.md` на этом этапе не создавались: каталог `docs/` появился на этапе 6.

**Следующий шаг.** Страница «Возвраты» и API приоритета (этап 5).

## Этап 5. Страница «Возвраты»

**Сделано.** Добавлен `GET /api/returns-priority?from=&to=&supplier_id=`: расчёт в `internal/service/priority.go`, метрики, корзины возраста, причины отказов, 137 приоритетных случаев.
Добавлена страница `web/src/pages/PriorityReturnsPage.vue` на `/returns-priority`, пункт «Возвраты» в сайдбаре, график возраста и причин отказов, `FilterBar`.
`docker/nginx.conf` параметризован через `__API_UPSTREAM__`; `docker/entrypoint.web.sh` подставляет `API_UPSTREAM` (по умолчанию `http://api:8081`); `Dockerfile.web` переведён на entrypoint.

**Проверки.** Статически: в `internal/service/priority_test.go` 13 функций `TestPriority...` (10 расчётных и 3 инварианта), в `internal/httpapi/server_test.go` 7 функций; маршрут `/returns-priority` есть в `web/src/router/index.ts`; плейсхолдер `__API_UPSTREAM__` есть в `docker/nginx.conf` и `docker/entrypoint.web.sh`.
Не запускалось локально (нет Docker и Go), проверка в Codespaces: `go test ./internal/service/...`, `npm --prefix web run build`, `GET /api/returns-priority?from=2026-09-01&to=2026-09-30`.

**Изменено.** `internal/httpapi/server.go`, `internal/repository/mysql.go`, `internal/service/register.go`, `internal/service/filter.go`, `web/src/router/index.ts`, `web/src/layouts/AppShell.vue`, `web/src/api/`, страницы UI, `docker/nginx.conf`, `Dockerfile.web`.

**Создано.** `internal/service/priority.go`, `internal/service/priority_test.go`, `web/src/pages/PriorityReturnsPage.vue`, `docker/entrypoint.web.sh`.

**Известно.** Ожидаемые цифры сентября: решения 125/241 = 51,9%, отказы 18,5% от отправок и 10% от возвратов, корзины 135/4/19/2, `cases.length = 137` (23 `rejected` и 1 `partial` исключены из списка).
Складской срез не зависит от периода, только от поставщика; стартовый период страницы – сентябрь 2026.

**Следующий шаг.** Публикация и мета (этап 6).

## Этап 6. Публикация и мета

**Сделано.** `render.yaml`: два сервиса `type: web` (`electik-api`, `electik-web`), `runtime: docker`, план `free`, регион `frankfurt`, `/healthz`, `DATABASE_DSN` и `API_UPSTREAM` с `sync: false`.
Фавикон `web/public/favicon.svg`, превью `web/public/og-image.svg` 1200×630, Open Graph и Twitter в `web/index.html`, `web/public/robots.txt`, `noindex, nofollow` и `X-Robots-Tag`.
Добавлены CI (`.github/workflows/ci.yml`), `LICENSE` (MIT), `.env.example`, `web/package-lock.json`; `web/src/assets/electik-mark.svg` синхронизирован с `favicon.svg`.

**Проверки.** Статически: `favicon.svg`, `og-image.svg`, `electik.svg` и `electik-mark.svg` разобраны как XML; grep подтвердил `og:image`, `twitter:card`, `Disallow: /`, `noindex, nofollow`, `X-Robots-Tag`; CI содержит `go vet ./...`, `go test ./...`, `npm ci`, `npm run build`.
Не запускалось локально (нет Docker и Go), проверка в Codespaces и GitHub Actions; CI-прогон не выполнялся.

**Изменено.** `web/index.html`, `docker/nginx.conf`.

**Создано.** `render.yaml`, `web/public/favicon.svg`, `web/public/og-image.svg`, `web/public/robots.txt`, `web/src/assets/electik-mark.svg`, `.github/workflows/ci.yml`, `LICENSE`, `.env.example`, `docs/API.md`, `docs/SPEC.md`, `docs/DECISIONS.md`, `docs/PLAN.md`, `docs/PROGRESS.md`, `docs/AGENTS.md`, `internal/httpapi/server_test.go`.

**Известно.** `docs/API.md` описывает 7 маршрутов, коды и формат ошибок; `docs/SPEC.md` – стек, 10 таблиц, правила расчёта и критерии приёмки. `docs/DECISIONS.md` содержит ADR-1…ADR-7, `docs/PLAN.md` – этапы 1–6, `docs/PROGRESS.md` – журнал по ним, `docs/AGENTS.md` – правила работы.
Telegram, WhatsApp, Facebook и X не показывают SVG в `og:image`: нужен PNG 1200×630 и абсолютный URL; пока указан `/og-image.svg`.
На Render нет managed MySQL на free-плане: `db/init` заливается во внешнюю MySQL вручную.

**Следующий шаг.** Подготовить PNG для `og:image`, применить Blueprint и дождаться зелёного CI.

## Этап 7. Миграция на PostgreSQL

**Сделано.** Стенд переведён с MySQL 8.4 на PostgreSQL 16 (ADR-8).
`db/init/001-schema.sql`: типы PostgreSQL (`SMALLINT`, `TIMESTAMP`, `VARCHAR`, `JSONB`, `BOOLEAN`, `BIGINT GENERATED BY DEFAULT AS IDENTITY` для `delivery_id`), убраны `ENGINE`, `CHARSET`, `COLLATE` и обратные кавычки; CHECK (id = 1, quantity > 0, amount_minor >= 0, unit_book_cost_minor >= 0, window_days > 0), внешние ключи и 13 индексов сохранены; порядок таблиц и колонок прежний.
`db/init/003-my-seed.sql`: `BEGIN;` и `COMMIT;` вместо MySQL-настроек сессии, булевы значения `TRUE`/`FALSE`, INSERT с перечислением колонок и данные не менялись, порядок вставки соответствует FK.
`internal/repository/postgres.go` (из `mysql.go`): драйвер `github.com/lib/pq`, `OpenPostgres`, разбор `postgres://`/`postgresql://` и key=value DSN, `$1` в запросе метаданных, `TO_CHAR` для дат и времени, транзакция `REPEATABLE READ READ ONLY`; `cmd/server/main.go` вызывает `repository.OpenPostgres`.
`compose.yaml`: `postgres:16-alpine`, `POSTGRES_DB`/`POSTGRES_USER`/`POSTGRES_PASSWORD`, порт 5433, volume `pg_data`, healthcheck `pg_isready` и `dataset_metadata`; `render.yaml`, `.env.example`, `.gitignore` обновлены под PostgreSQL; `go.mod`/`go.sum` – `github.com/lib/pq v1.10.9`; `internal/repository/postgres_test.go` – 5 тестов без БД; добавлен ADR-8; обновлены `README.md`, `docs/API.md`, `docs/SPEC.md`, `docs/STRUCTURE.md`, `docs/CONTEXT.md`, `docs/DECISIONS.md`, `docs/PLAN.md`, `docs/AGENTS.md`, `docs/audit/AUDIT.md`.

**Проверки.** Статически: grep по коду, SQL и конфигурации пуст по MySQL-драйверу, MySQL-URI, движку InnoDB, MySQL-автоинкременту и MySQL-функциям дат; в `db/init` два файла, 10 таблиц, 13 индексов, `BEGIN;` в начале и `COMMIT;` в конце сида, строки по таблицам 1/8/9/342/190/190/382/570/16/1056; тестов 32 (17 + 10 + 5); в изменённых файлах нет длинного тире и запрещённых оборотов, переводы строк LF. Контрольные цифры в документах и сиде не менялись.
Не запускалось локально (нет Docker и Go), проверка в Codespaces: `go mod tidy`, `go test ./...`, `go vet ./...`, `docker compose down -v && docker compose up --build`, счётчики psql 342/8/382/570/16/1056, `/api/meta`, `/api/returns-priority`, `npm --prefix web run build`.

**Изменено.** `db/init/001-schema.sql`, `db/init/003-my-seed.sql`, `go.mod`, `go.sum`, `compose.yaml`, `.env.example`, `.gitignore`, `render.yaml`, `cmd/server/main.go`, `internal/repository/postgres.go` (из `mysql.go`), `internal/repository/postgres_test.go` (из `mysql_test.go`), `README.md`, `docs/API.md`, `docs/SPEC.md`, `docs/STRUCTURE.md`, `docs/CONTEXT.md`, `docs/DECISIONS.md`, `docs/PLAN.md`, `docs/AGENTS.md`, `docs/audit/AUDIT.md`.

**Создано.** Новых файлов нет; переименованы `internal/repository/mysql.go` → `postgres.go` и `mysql_test.go` → `postgres_test.go`.

**Известно.** Aiven PostgreSQL free: без ограничения по времени, диск 1 GB, бэкапов нет; схему и сид заливают вручную через `psql` с `sslmode=require`. Для URI без `sslmode` код подставляет `require` и `connect_timeout=5`; в локальном compose указан `sslmode=disable`. Идентификаторы в SQL в нижнем регистре, обратные кавычки не используются.

**Следующий шаг.** В Codespaces выполнить `go mod tidy`, `go test ./...` и `docker compose down -v && docker compose up --build`, сверить цифры; затем создать Aiven PostgreSQL free, залить `001-schema.sql` и `003-my-seed.sql`, обновить `DATABASE_DSN` в Render и передеплоить `electik-api` и `electik-web`.

## Состояние на 2026-12-22

Осталось:
- в Codespaces выполнить `go mod tidy`, `go test ./...` (32 теста), `go vet ./...`, `docker compose down -v && docker compose up --build`, проверить счётчики psql 342/8/382/570/16/1056 и ответы `/api/meta`, `/api/returns-priority`, `/api/snapshot`;
- создать PostgreSQL 16 free в Aiven, залить `db/init/001-schema.sql` и `db/init/003-my-seed.sql` через `psql`, задать `DATABASE_DSN` с `sslmode=require` и `API_UPSTREAM` в Render, передеплоить `electik-api` и `electik-web`, проверить `/healthz` и `/api/returns-priority` через домен web-сервиса;
- заменить `og:image` и `twitter:image` на PNG 1200×630 с абсолютным URL (сейчас SVG `/og-image.svg`);
- снять скриншоты по `docs/screens/README.md` и добавить ссылки в `README.md`, раздел «Скриншоты»;
- получить зелёный CI-прогон `.github/workflows/ci.yml`;

Не проверено:
- локально не запускались `docker`, `go`, `npm`, `psql` и тесты: нет Docker и Go, проверка в Codespaces;
- не выполнены `go mod tidy`, `go test ./...`, `go vet ./...`, `docker compose down -v && docker compose up --build`, `npm --prefix web run build`;
- не сверены на живой PostgreSQL ожидаемые 240/130/24/160/2 400 000, 25 позиций на 363 065,71 ₽, корзины 135/4/19/2, `cases.length = 137`;
- не проверены UI, графики и шрифты в браузере;
- не проверены деплой на Render, доступность Aiven PostgreSQL и заголовки на публичном домене;
- PNG для `og:image` не подготовлен.
