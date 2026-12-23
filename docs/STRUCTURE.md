# Структура проекта «Электик»

Рабочий указатель по репозиторию: где что лежит, каким документом что решается и куда смотреть по типовым вопросам. Подробности – в перечисленных документах.

## 1. Проект

«Электик» – учебный кейс по оптовой торговле электроникой. Компания работает по модели кросс-докинга: товар поставщика проходит через склад компании и передаётся клиенту. Клиентские возвраты частично уходят обратно поставщикам, но часть остаётся на складе: оборотные средства заморожены, растут потери. Задача – сократить финансовые потери от возвратов.

Практическая часть – API на Go и PostgreSQL и страница «Возвраты» на Vue 3: она помогает сотруднику склада выбрать случаи для первоочередного разбора и понять основание выбора. Цифры сентября 2026: 240 возвратов, 130 отправок поставщикам, 24 отказа, 160 позиций на складе на 2 400 000 руб. (см. `README.md`).

Кейс учебный: данные синтетические, реальных организаций, поставщиков и систем учёта (в том числе 1С) нет. Лицензия – MIT (`LICENSE`). Стенд только читает данные, авторизации нет.

## 2. Дерево проекта

```text
electronics-returns-case/
├── README.md                  описание кейса, цифры, запуск, проверка, скриншоты, ограничения
├── LICENSE                    лицензия MIT
├── compose.yaml               Docker Compose: сервисы db (PostgreSQL 16), api, web и volume pg_data
├── Dockerfile.api             образ API: сборка Go и бинарь /app/server
├── Dockerfile.web             образ web: сборка Vue и статика nginx
├── render.yaml                Render Blueprint: electik-api и electik-web, внешняя PostgreSQL
├── go.mod                     модуль electik.local/returns и зависимости Go
├── go.sum                     контрольные суммы зависимостей Go
├── .env.example               пример DATABASE_DSN, LISTEN_ADDR, POSTGRES_*, портов, API_UPSTREAM
├── .gitignore                 исключения Git, в том числе .env
├── .gitattributes             атрибуты файлов репозитория для Git
├── .dockerignore              исключения контекста сборки Docker
├── .github/
│   └── workflows/
│       └── ci.yml             CI: go vet, go test, npm ci, npm run build
├── cmd/
│   └── server/
│       └── main.go            точка входа API и подкоманда healthcheck
├── internal/
│   ├── domain/
│   │   └── model.go           типы датасета, KnownAt и VisibleEvents
│   ├── httpapi/
│   │   ├── server.go          маршруты, параметры, JSON и коды ошибок
│   │   └── server_test.go     тесты валидации: 400, 404, 503, 200
│   ├── repository/
│   │   ├── postgres.go        чтение всех таблиц датасета из PostgreSQL
│   │   └── postgres_test.go   тесты разбора DSN и синтаксиса запросов
│   └── service/
│       ├── filter.go          фильтр периода и поставщика
│       ├── operations.go      операционный отчёт по shipments
│       ├── priority.go        решения, отказы, капитал и приоритетные случаи
│       ├── priority_test.go   тесты расчётов и инвариантов приоритетов
│       └── register.go        реестр возвратов и карточка строки
├── db/
│   └── init/
│       ├── 001-schema.sql     схема: 10 таблиц PostgreSQL, внешние ключи и CHECK
│       └── 003-my-seed.sql    синтетический сид всех 10 таблиц в порядке FK
├── docker/
│   ├── nginx.conf             шаблон nginx с плейсхолдером __API_UPSTREAM__
│   └── entrypoint.web.sh      подстановка API_UPSTREAM и запуск nginx
├── docs/
│   ├── API.md                 маршруты API, параметры, коды и формат ошибок
│   ├── SPEC.md                стек, модель данных, правила расчёта, критерии приёмки
│   ├── STRUCTURE.md           этот указатель по репозиторию
│   ├── DECISIONS.md           ADR-1…ADR-8: контекст, решение, последствия, статус
│   ├── PLAN.md                этапы 1–7 и критерии готовности
│   ├── PROGRESS.md            журнал по этапам плана
│   ├── AGENTS.md              правила работы для агента
│   ├── CONTEXT.md             текущее состояние, таблицы и контрольные цифры
│   ├── ANSWER.md              ответы на вопросы задания
│   ├── screens/
│   │   └── README.md          план скриншотов для ручной съёмки после деплоя
│   └── audit/
│       ├── CHECKLIST.md       служебный чек-лист аудита, в продукт не входит
│       └── AUDIT.md           служебный отчёт аудита, в продукт не входит
└── web/
    ├── index.html             HTML-оболочка: title, meta, Open Graph, noindex
    ├── package.json           скрипты и зависимости Vue 3, Vite, Chart.js
    ├── package-lock.json      lock-файл npm для npm ci в CI и Docker
    ├── tsconfig.json          настройки TypeScript
    ├── vite.config.ts         конфигурация Vite и dev-прокси /api на 127.0.0.1:8081
    ├── public/
    │   ├── favicon.svg        фавикон 32×32 – знак «Э», копия electik-mark.svg
    │   ├── og-image.svg       превью ссылки 1200×630
    │   └── robots.txt         запрет индексации (Disallow: /)
    └── src/
        ├── App.vue            корневой компонент
        ├── main.ts            точка входа Vue
        ├── api/               client.ts, types.ts, workspace.ts – клиент API
        ├── assets/            electik.svg и electik-mark.svg – логотип и знак
        ├── components/        14 компонентов: BaseChart, FilterBar, ColumnFilter, ReturnDialog и др.
        ├── composables/       useMeta.ts
        ├── layouts/           AppShell.vue и DashboardLayout.vue
        ├── pages/             RegisterPage.vue, PriorityReturnsPage.vue, OperationsPage.vue и др.
        ├── router/            index.ts – маршруты, включая /returns-priority
        ├── styles/            main.css
        └── utils/             format.ts – форматирование чисел и дат
```

## 3. Управленческий слой

| Документ | Что это | Зачем нужен | На что ссылается |
|---|---|---|---|
| `README.md` | Описание кейса: контекст, известные цифры, задача, запуск, проверка, скриншоты, ограничения | Точка входа для проверяющего: как поднять стенд и что он должен показать | `compose.yaml`, `db/init/`, `docs/SPEC.md`, `docs/API.md`, `docs/screens/README.md`, `LICENSE` |
| `docs/SPEC.md` | Спецификация: стек, модель данных, правила расчёта, критерии приёмки, ограничения | Единый источник правил и контрольных цифр для кода и проверки | `db/init/001-schema.sql`, `docs/API.md`, `internal/service/priority.go` |
| `docs/API.md` | Контракт API: 7 маршрутов, параметры, коды, формат ошибок, примеры | Проверять запросы и поведение API без чтения кода | `internal/httpapi/server.go`, `docs/SPEC.md` |
| `docs/STRUCTURE.md` | Этот указатель: дерево репозитория, управленческий слой, ключевые решения, карта вопросов | Быстро найти нужный файл или документ | все документы и каталоги репозитория |
| `docs/DECISIONS.md` | ADR-1…ADR-8: контекст, решение, последствия, статус | Объяснить выбор PostgreSQL 16, среза as_of, приоритета, сида, Render, миграции с MySQL | `docs/SPEC.md`, `db/init/`, `render.yaml`, `web/src/assets/electik-mark.svg` |
| `docs/PLAN.md` | Этапы 1–7 с целями, составом работ и критериями готовности | Видеть порядок работ и зависимости этапов | `docs/PROGRESS.md`, `docs/AGENTS.md`, `docs/SPEC.md` |
| `docs/PROGRESS.md` | Журнал по этапам: сделано, проверки, изменено, создано, следующий шаг, состояние на 2026-12-22 | Понимать, что сделано и что осталось проверить | `docs/PLAN.md`, `docs/CONTEXT.md`, `docs/DECISIONS.md` |
| `docs/AGENTS.md` | Правила работы агента: стек и раскладка, команды, запреты, порядок коммита, проверка перед сдачей | Чтобы агент не запускал лишнее и не менял контрольные цифры | `README.md`, `db/init/`, `.github/workflows/ci.yml` |
| `docs/CONTEXT.md` | Текущее состояние: бизнес-контекст, таблицы, строки сида, контрольные цифры, проверка в Codespaces | Ввести в курс дела без чтения всего репозитория | `db/init/003-my-seed.sql`, `docs/SPEC.md`, `docs/ANSWER.md` |
| `docs/ANSWER.md` | Ответы задания: выводы по данным, первые два дня, первое решение, рискованное предположение, ограничения | Проверить аналитическую часть кейса и связь с метриками страницы | `README.md`, `docs/CONTEXT.md` |
| `docs/screens/README.md` | План скриншотов: страницы, действия перед съёмкой, имена файлов и требования к кадру | Снять и добавить скриншоты после запуска стенда или деплоя | `README.md`, `docs/STRUCTURE.md` |
| `docs/audit/CHECKLIST.md` | Служебный чек-лист аудита по SDD/SPEC-подходу; в продукт не входит | Проводить внутренний аудит по слоям документов, кода, тестов, PROGRESS и публикации | нет, внешний шаблон |
| `docs/audit/AUDIT.md` | Служебный отчёт аудита по чек-листу; в продукт не входит | Фиксировать статусы пунктов и пробелы на 2026-12-22 | `docs/audit/CHECKLIST.md`, `README.md`, `docs/SPEC.md` |

## 4. Ключевые решения

Кратко по ADR-1…ADR-8; подробности – `docs/DECISIONS.md`.

- **ADR-1. MySQL 8.4 (заменено ADR-8).** Изначально стенд шёл на MySQL 8.4 в Docker Compose; после миграции используется PostgreSQL 16.
- **ADR-2. Срез `as_of`.** `KnownAt` требует, чтобы `occurred_at` и `recorded_at` были не позже `as_of`; `VisibleEvents` убирает события позже среза, дубликаты по `event_id` и отменённые через `reversal`.
- **ADR-3. Приоритет по сумме и возрасту.** `cases` сортируются по сумме по убыванию, затем по возрасту по убыванию и `id`; решённые позиции (`accepted`, `rejected`, `partial`) в список не входят, но остаются в капитале и графике возраста.
- **ADR-4. Синтетический сид.** `db/init/003-my-seed.sql` содержит 8 поставщиков `SUP-A…SUP-H`, 12 электронных товаров и все 10 таблиц в порядке FK; подключение к 1С не входит в кейс.
- **ADR-5. Render с внешней БД.** Managed MySQL на free-плане недоступен, поэтому `render.yaml` описывает два сервиса `electik-api` и `electik-web`, а `DATABASE_DSN` и `API_UPSTREAM` задаются вручную (`sync: false`); по ADR-8 внешняя БД – PostgreSQL 16 (Aiven free).
- **ADR-6. Закрытие стенда от индексации.** Индексацию закрывают `web/public/robots.txt`, `noindex, nofollow` в `web/index.html` и `X-Robots-Tag` в `docker/nginx.conf`; перед публикацией в портфолио их снимают.
- **ADR-7. Знак «Э».** Источник знака – `web/src/assets/electik-mark.svg`, `web/public/favicon.svg` – его копия; при смене знака обновлять оба файла и сверять diff.
- **ADR-8. PostgreSQL 16 (Aiven free).** Стенд переведён с MySQL 8.4 на PostgreSQL 16 (`postgres:16-alpine`), драйвер `github.com/lib/pq`, схема и сид под PostgreSQL, DSN `postgres://...` или key=value; контракт API и контрольные цифры не менялись.

## 5. Что где искать

- **Где считается доля отказов и почему знаменатель – отправки.** Расчёт – `internal/service/priority.go`; правило и пояснение, что знаменатель – отправки за период, а не все возвраты, – `docs/SPEC.md` (раздел 4) и `docs/ANSWER.md`.
- **Где описаны маршруты API и коды ошибок.** Таблица маршрутов, параметры, коды 400/404/503 и формат `{"error":"…"}` – `docs/API.md`; реализация – `internal/httpapi/server.go`; тесты валидации – `internal/httpapi/server_test.go`.
- **Где правила расчёта и статусы строки.** `docs/SPEC.md` (раздел 4: `KnownAt`, `VisibleEvents`, статусы `on_warehouse`, `pending`, `accepted`, `rejected`, `partial`, корзины возраста); код – `internal/service/priority.go` и `internal/service/register.go`.
- **Как поднять стенд и что делать, если база не пересоздалась.** `README.md` (разделы «Запуск» и «Проверка»): `docker compose up --build`, а после правок схемы или сида – `docker compose down -v` и повторный запуск; состав сервисов – `compose.yaml`.
- **Почему на Render нужна внешняя PostgreSQL.** `docs/DECISIONS.md` (ADR-5, ADR-8) и комментарии в `render.yaml`: managed MySQL на free-плане Blueprint недоступен, managed PostgreSQL на free-плане ограничен по времени, поэтому используется Aiven PostgreSQL 16 free, а `db/init` заливается вручную через `psql`.
- **Где лежат контрольные цифры и почему они не меняются.** `docs/SPEC.md` (раздел 5) и `docs/CONTEXT.md` (контрольные цифры сентября 2026); запрет менять цифры – `docs/AGENTS.md`; источник цифр – `db/init/003-my-seed.sql`.
- **Где скриншоты.** Файлов скриншотов в репозитории пока нет; план съёмки – `docs/screens/README.md`, ссылка и честный статус – `README.md` (раздел «Скриншоты»).
- **Где правила работы для агента.** `docs/AGENTS.md`: стек и раскладка, команды, запреты, порядок коммита, проверка перед сдачей.

## 6. Документы API и спецификации

- `docs/API.md` – 7 маршрутов (`/healthz`, `/api/meta`, `/api/operations`, `/api/returns-priority`, `/api/returns`, `/api/returns/{id}`, `/api/snapshot`), параметры, коды ответов и единый формат ошибок.
- `docs/SPEC.md` – стек, модель данных из 10 таблиц, правила расчёта, критерии приёмки и ограничения.
