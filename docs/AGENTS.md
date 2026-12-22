# Правила работы с репозиторием «Электик»

Файл лежит в `docs/`: пути к коду указаны от `docs/` (`../cmd/server/main.go`), документы – от корня репозитория (`docs/API.md`).

## Стек и раскладка

- Go 1.27, `module electik.local/returns`, PostgreSQL 16, Vue 3 + Vite 8 + TypeScript, nginx, Docker Compose; деплой – Render Blueprint (`../render.yaml`).
- `../cmd/` – точка входа сервера (`../cmd/server/main.go`).
- `../internal/` – домен, репозиторий PostgreSQL (`../internal/repository/postgres.go`), HTTP API и расчёты (`../internal/service/`).
- `../web/` – фронтенд Vue: страницы, маршруты, компоненты, стили; `../web/public/` – статика (фавикон, og-image, robots.txt).
- `../db/init/` – схема `001-schema.sql` и сид `003-my-seed.sql`.
- `../docker/` – шаблон `nginx.conf` и `entrypoint.web.sh`.
- `docs/` – документы: `docs/API.md`, `docs/SPEC.md`, `docs/STRUCTURE.md`, `docs/DECISIONS.md`, `docs/PLAN.md`, `docs/PROGRESS.md`, `docs/AGENTS.md`, `docs/CONTEXT.md`, `docs/ANSWER.md`.
- Служебные отчёты (CHECKLIST, AUDIT) – в `docs/audit/`, в продукт не входят.

## Команды

- `go test ./...` – тесты расчётов, HTTP API и репозитория (32 теста, без реальной БД).
- `go vet ./...` – статическая проверка Go.
- `npm --prefix web run build` – проверка типов и сборка фронтенда.
- `docker compose down -v && docker compose up --build` – пересоздать volume и поднять стенд.

## Запреты и правила

- Не запускать `docker`, `go`, `npm` и тесты без явной просьбы пользователя; по умолчанию только чтение и правка файлов.
- Не менять контрольные цифры данных: 240 возвратов, 130 отправок, 24 отказа, 160 позиций на складе, 2 400 000 ₽; они зафиксированы в `../README.md`, `docs/ANSWER.md` и `docs/CONTEXT.md`.
- `../db/init` применяется только на пустом volume: после правок схемы или сида нужен `docker compose down -v`.
- Не трогать `.env`, `pg_data/`, `docs/audit/AUDIT.md`, `../web/node_modules/`, `../web/dist/`.
- Стиль текстов: русский язык в интерфейсе и документации, короткое тире `–`, без длинного тире (U+2014) и без AI-штампов.
- Не выдумывать команды и результаты: то, что не запускалось, помечать «не запускалось локально (нет Docker и Go), проверка в Codespaces».

## Порядок коммита

1. Сначала код и тесты.
2. Затем документы.
3. Затем мета и деплой.
4. Один коммит – одна тема.

## Проверка перед сдачей

- Убедиться, что новые файлы сохранены с переводами строк LF.
- Проверить, что в изменённых текстах нет длинного тире (U+2014) и запрещённых оборотов.
- Указать, какие проверки запускались, а какие перенесены в Codespaces.
