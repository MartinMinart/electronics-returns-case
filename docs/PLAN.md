# План работ

Проект «Электик»: учебный сервис возвратов на Go, PostgreSQL и Vue. Этапы идут по порядку, следующий опирается на предыдущий. Команды проверки перечислены в `docs/AGENTS.md`; локально они не запускались (нет Docker и Go), проверка в Codespaces.

## Зависимости

- Этап 2 опирается на этап 1; этап 3 заменяет сид этапа 1 и не меняет интерфейс.
- Этап 4 фиксирует цифры после этапов 2 и 3; этап 5 использует те же срез и API.
- Этап 6 закрывает публикацию после этапов 1–5 и не меняет расчёты.
- Этап 7 переводит хранилище этапа 1 с MySQL на PostgreSQL и не меняет интерфейс, контракт API и цифры.

## Этап 1. База

- **Цель:** собрать рабочий каркас стенда: база, API, интерфейс, запуск через Docker Compose.
- **Что входит:** MySQL 8.4 в `compose.yaml` (на этапе 7 заменён на PostgreSQL 16), схема `db/init/001-schema.sql` (10 таблиц), Go API (`cmd/server`, `internal/domain`, `internal/repository`, `internal/httpapi`, `internal/service`), каркас Vue 3 + Vite + TypeScript с nginx (`Dockerfile.api`, `Dockerfile.web`), эндпоинты `/api/returns`, `/api/returns/{id}`, `/api/operations`, `/api/meta`, `/api/snapshot`, `/healthz`.
- **Критерий готовности:** в Codespaces `docker compose down -v && docker compose up --build` поднимает `db`, `api` и `web`; `/healthz` отвечает; `GET /api/meta` возвращает метаданные; UI открывается на порту 8080.

## Этап 2. Ребренд «Электик»

- **Цель:** убрать старый бренд из кода, интерфейса и документов, закрепить новый логотип и имя модуля.
- **Что входит:** `web/src/assets/electik.svg`, удаление старого логотипа, `module electik.local/returns` и обновлённые импорты, `AppShell.vue` с логотипом и заголовком «Электик», тексты `README.md` и `docs/ANSWER.md`.
- **Критерий готовности:** grep по репозиторию не находит `assessment.local/returns` и старый логотип; `web/src/assets/electik.svg` на месте; `AppShell.vue` выводит «Электик»; в Codespaces `npm --prefix web run build` проходит без ошибок.

## Этап 3. Сид

- **Цель:** заменить учебный набор на полностью электронный и воспроизводимый.
- **Что входит:** `db/init/003-my-seed.sql` вместо `002-seed.sql`, все 10 таблиц в порядке внешних ключей, `COMMIT;` в конце, 8 поставщиков и 12 электронных товаров, контрольные цифры сентября 2026.
- **Критерий готовности:** в `db/init/` только `001-schema.sql` и `003-my-seed.sql`; `003` содержит INSERT по всем 10 таблицам в FK-порядке и заканчивается `COMMIT;`; после `docker compose down -v && docker compose up --build` в Codespaces `GET /api/snapshot` возвращает 342 `return_lines`, 382 `return_events`, 570 `stock_movements`, 1056 `shipments`, а `GET /api/returns-priority` за сентябрь – 240/130/24/160/2 400 000 и `cases.length = 137`.

## Этап 4. Документы

- **Цель:** объяснить бизнес-контекст, данные и принятые ответы так, чтобы проект можно было проверить без автора.
- **Что входит:** `README.md` (запуск, переменные, сервисы, сдача), `docs/ANSWER.md` (выводы по данным, первые два дня, первое решение, рискованное предположение, ограничения), `docs/CONTEXT.md` (текущее состояние, таблицы, цифры, что проверить в Codespaces).
- **Критерий готовности:** документы описывают «Электик», цифры 240/130/24/160/2 400 000 совпадают между `README.md`, `docs/ANSWER.md` и `docs/CONTEXT.md`; разобраны разные знаменатели 24/130 и 24/240; нет старого бренда и длинного тире (U+2014).

## Этап 5. Страница «Возвраты»

- **Цель:** дать сотруднику склада экран для выбора приоритетных случаев с понятными основаниями.
- **Что входит:** `GET /api/returns-priority`, `internal/service/priority.go`, `web/src/pages/PriorityReturnsPage.vue`, маршрут `/returns-priority`, пункт «Возвраты» в сайдбаре, `internal/service/priority_test.go` (17 тестов: 14 расчётных, включая фильтры срезов, и 3 инварианта), параметризация `docker/nginx.conf` через `API_UPSTREAM` и `docker/entrypoint.web.sh`.
- **Критерий готовности:** в Codespaces `go test ./internal/service/...` проходит 17 тестов; `npm --prefix web run build` без ошибок; `GET /api/returns-priority?from=2026-09-01&to=2026-09-30` отдаёт решения 125/241 = 51,9%, отказы 18,5% от отправок и 10% от возвратов, склад 160 позиций на 2 400 000 ₽, 25 старше 30 дней на 363 065,71 ₽, корзины 135/4/19/2, `cases.length = 137`; страница показывает две метрики не хуже, два графика и таблицу приоритетов.

## Этап 6. Публикация и мета

- **Цель:** подготовить публичный учебный стенд, защитить его от индексации и закрыть инженерные артефакты.
- **Что входит:** `render.yaml` (внешняя БД, `DATABASE_DSN`, `API_UPSTREAM`, `sync: false`; по ADR-8 это PostgreSQL 16 Aiven free), фавикон `web/public/favicon.svg`, `web/public/og-image.svg`, Open Graph и Twitter в `web/index.html`, `robots.txt` + `noindex` + `X-Robots-Tag`, `docs/API.md`, `docs/SPEC.md`, CI, `web/package-lock.json`, `LICENSE`, `.env.example`.
- **Критерий готовности:** `render.yaml` применяется Blueprint на Render; `favicon.svg` и `og-image.svg` валидны как XML; `robots.txt`, `noindex` и `X-Robots-Tag` закрывают индексацию; `docs/API.md` и `docs/SPEC.md` описывают эндпоинты и инварианты; CI выполняет `go vet ./...`, `go test ./...` (включая 10 тестов валидации в `internal/httpapi`), `npm ci` и `npm run build`; в репозитории есть `LICENSE`, `.env.example` и `web/package-lock.json` без секретов.

## Этап 7. Миграция на PostgreSQL

- **Цель:** перевести стенд с MySQL 8.4 на PostgreSQL 16, чтобы на Render использовать Aiven PostgreSQL free без ограничения по времени.
- **Что входит:** DDL и сид под PostgreSQL (`db/init/001-schema.sql`, `db/init/003-my-seed.sql`), драйвер `github.com/lib/pq` и `internal/repository/postgres.go` с разбором `postgres://` и key=value DSN, `compose.yaml` с `postgres:16-alpine`, портом 5433 и healthcheck через `pg_isready`, `render.yaml` и `.env.example` с PostgreSQL, `.gitignore` (`pg_data/`), ADR-8 в `docs/DECISIONS.md`, обновление `README.md`, `docs/SPEC.md`, `docs/STRUCTURE.md`, `docs/CONTEXT.md`, `docs/API.md`, `docs/PROGRESS.md`, `docs/AGENTS.md`, `docs/audit/AUDIT.md`; тесты `internal/repository/postgres_test.go` (5 тестов без БД) и прежние 17 + 10.
- **Критерий готовности:** grep по коду, SQL и конфигурации не находит MySQL-драйвер, MySQL-URI, движок InnoDB, MySQL-автоинкремент и MySQL-функции дат; плейсхолдеры в репозитории – только `$1`; в `internal/repository/postgres_test.go` 5 тестов разбора DSN и синтаксиса запросов, остальные 27 тестов не зависят от MySQL; в Codespaces `go mod tidy`, `go test ./...` (32 теста), `docker compose down -v && docker compose up --build`, счётчики psql 342/8/382/570/16/1056, `GET /api/meta` и `GET /api/returns-priority` дают прежние цифры, `npm --prefix web run build` без ошибок.

## Вне плана

- Авторизация и роли: кейс учебный, стенд без персональных данных, вход не нужен.
- Подключение к 1С: нет доступа к реальной системе, данные синтетические (ADR-4).
- Миграции и версионирование схемы: база пересоздаётся через `docker compose down -v`, схема и сид применяются с нуля.
- Мобильное приложение: интерфейс рассчитан на рабочий экран склада в браузере, отдельная мобильная версия не делалась.
