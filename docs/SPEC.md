# Спецификация

## 1. Назначение и границы

Учебный кейс «Электик»: сократить финансовые потери от клиентских возвратов в оптовой торговле электроникой. Практическая часть – API на Go и страница «Возвраты» для приоритизации складских позиций. Данные синтетические, реальных систем компании (в том числе 1С) нет; полноценная система учёта не требуется.

## 2. Стек

- Backend: Go 1.27, модуль `electik.local/returns`, стандартный `net/http`, драйвер MySQL; строка подключения – `DATABASE_DSN`.
- БД: MySQL 8.4, схема и данные в `db/init/001-schema.sql` и `db/init/003-my-seed.sql`.
- Frontend: Vue 3.5, Vite 8.3, TypeScript 5.9; графики на Chart.js / vue-chartjs.
- Подача: nginx отдаёт статику и проксирует `/api/` и `/healthz` на API; API слушает `:8081` внутри сети, web – `8080`.
- Запуск: Docker Compose, сервисы `db`, `api`, `web`.
- Деплой: Render Blueprint `render.yaml` – два web-сервиса в Docker (`electik-api` и `electik-web`).
- Порты: `web` – 8080 на `127.0.0.1`, `mysql` – 3307 на `127.0.0.1` (внутри сети `db:3306`), `api` – 8081 внутри сети.
- Версии Go, Node-зависимостей и модулей зафиксированы в `go.mod` и `web/package.json`.

## 3. Модель данных

`db/init/001-schema.sql` создаёт 10 таблиц InnoDB; ниже назначение и ключевые поля.

| Таблица | Назначение и ключевые поля |
|---|---|
| `dataset_metadata` | Метаданные набора; одна строка (`CHECK (id = 1)`): `version`, `as_of`, `timezone`, `currency`, `default_from`, `default_to`, `source_hashes` JSON. |
| `suppliers` | Поставщики: `id`, `name`. |
| `supplier_policies` | Правила поставщика: `id`, `supplier_id` FK, `valid_from`, `valid_to`, `confirmed`, `window_days` (`> 0`), `starts_at`, `ends_at`, `include_first_day`, `calendar`, `requires_packaging`, `accepts_good_quality`. |
| `return_lines` | Строки клиентских возвратов: `id`, `return_id`, `supplier_id` FK, `policy_id` FK, `customer_id`, `product`, `quantity` (`> 0`), `unit_book_cost_minor` (`>= 0`), `supplier_shipped_at`, `requested_at`, `warehouse_received_at`, `packaging_complete`, `quality`, `posted`. |
| `supplier_returns` | Отправки поставщикам: `id`, `supplier_id` FK, `dispatched_at`, `posted`. |
| `supplier_return_lines` | Аллокации строк возврата в отправку: `id`, `supplier_return_id` FK, `return_line_id` FK, `quantity` (`> 0`). |
| `return_events` | События поставщика по аллокациям: `delivery_id` PK auto, `event_id`, `allocation_id` FK, `type`, `occurred_at`, `recorded_at`, `quantity` (`>= 0`), `reason`, `reverses_event_id`. |
| `stock_movements` | Складские движения: `id`, `return_line_id` FK, `quantity_delta`, `value_delta_minor`, `occurred_at`, `recorded_at`; остаток – сумма дельт. |
| `financial_entries` | Финансовые записи: `id`, `return_line_id` FK, `type`, `amount_minor` (`>= 0`), `occurred_at`. |
| `shipments` | Поступления от поставщиков: `id`, `supplier_id` FK, `shipped_at`, `quantity` (`> 0`), `amount_minor` (`>= 0`). |

Порядок вставки в сиде совпадает с порядком FK: `dataset_metadata` → `suppliers` → `supplier_policies` → `return_lines` → `supplier_returns` → `supplier_return_lines` → `return_events` → `stock_movements` → `financial_entries` → `shipments`.

Коды в данных: `return_events.type` – `received`, `accepted`, `rejected`, `reversal`; `return_events.reason` – `deadline`, `packaging`, `policy`, `other`; `return_lines.quality` – `good`, `defective`.

## 4. Правила расчёта

- Отсечение по дате среза: `KnownAt` истинно, когда `occurred_at` и `recorded_at` не позже `manifest.as_of`; строки и отправки с `posted = false` не учитываются.
- `VisibleEvents` отбрасывает события, записанные позже `as_of`, дубликаты по `event_id` и события, отменённые через `reverses_event_id`; само событие `reversal` в результат не попадает.
- Статусы строки: `on_warehouse` – поступила, но не отправлена; `pending` – отправлена, ответа поставщика нет; `accepted` и `rejected` – когда количество принятых или отклонённых событий равно количеству строки; `partial` – когда есть принятые или отклонённые события, но ни одно из условий `accepted` / `rejected` не выполнено.
- Доля решений за 48 ч: по строкам, поступившим за период; решение – самая ранняя отправка (`supplier_returns.dispatched_at`) или видимое событие `accepted` / `rejected`; `within_48` – решение не позже 48 ч после `warehouse_received_at`; `share = within_48 / received`, при нулевом знаменателе `null`; `decided` – число строк с любым решением.
- Отказы: видимые события `rejected` за период; причины `deadline`, `packaging`, `policy`, остальные и пустые – `other`. `share_of_dispatched = rejected / dispatched` (отправки за период), `share_of_received = rejected / received` (разные `return_id`, поступившие за период); знаменатель доли отказов – отправки, а не все возвраты; при нулевом знаменателе – `null`.
- Замороженный капитал: положительные остатки по `stock_movements` на `as_of`; возраст – дни от `warehouse_received_at` до `as_of`; корзины `0–30`, `31–60`, `61–90`, `90+`; старше 30 дней – возраст `> 30`. Складской срез не зависит от периода, только от `supplier_id`.
- Приоритетные случаи (`cases`): складские позиции, кроме статусов `accepted`, `rejected`, `partial`. Причина: `old` при возрасте `> 90` дней, `pending` при статусе `pending`, иначе `not_sent`. Сортировка – сумма по убыванию, возраст по убыванию, `id` по возрастанию. Решённые позиции остаются в складском срезе и капитале, но исключены из `cases`.
- Операционный отчёт: `shipments` за период с учётом `KnownAt`; итоги, дни от `from` до минимума из `to` и даты среза, поставщики – по сумме по убыванию, затем по `id`.
- Период: даты `from` и `to` в зоне Europe/Moscow, обе включены (`Until = to + 1 день`), разница не больше 366 суток.
- Валидация периода: `from` и `to` разбираются как даты ГГГГ-ММ-ДД; при ошибке – 400 с текстом «начало периода должно быть датой ГГГГ-ММ-ДД» или «конец периода должен быть датой не раньше начала»; при разнице больше 366 суток – 400 «период не должен превышать один год».
- Значения по умолчанию для `from` и `to` берутся из `manifest.default_from` и `manifest.default_to`; пустой `supplier_id` означает всех поставщиков.
- Поиск `q` нормализуется (обрезка пробелов и нижний регистр) и в `/api/returns` проверяет вхождение в `id`, `return_id`, `product` и `supplier_name`.
- `/api/returns` сортирует строки по `warehouse_received_at` по убыванию, затем по `id`; `page` по умолчанию 1, `page_size` – 25, допустимо 1..100.
- Доли (`share`, `share_of_dispatched`, `share_of_received`) округляются до одного знака после запятой; при нулевом знаменателе возвращается `null`, а не 0.
- `/api/snapshot` отдаёт `Dataset` целиком без фильтрации и пагинации.

## 5. Критерии приёмки

- Сентябрь 2026 (`2026-09-01`–`2026-09-30`, срез `2026-09-30 23:59:59` Europe/Moscow): 240 возвратов (241 строка возврата), 130 отправок поставщикам.
- Отказы за сентябрь: 24 – `deadline` 9, `packaging` 5, `policy` 4, `other` 6; склад: 160 позиций на 2 400 000 ₽, из них 25 позиций старше 30 дней на 363 065,71 ₽.
- Доли за сентябрь: решения за 48 ч – 125 из 241 (51,9%); отказы – 18,5% от отправок (24 из 130) и 10% от возвратов (24 из 240); корзины возраста – 135 / 4 / 19 / 2; `cases.length = 137`.
- `/api/meta`: версия `electronics-1.0.0`, `default_from = 2026-07-01`, `default_to = 2026-09-30`, 8 поставщиков.
- `/api/snapshot`: 342 `return_lines`, 382 `return_events`, 570 `stock_movements`, 1056 `shipments`; `source_hashes` пуст.
- Страница «Возвраты» (`/returns-priority`): стартовый период – сентябрь 2026 (последний месяц `default_to`), выбор периода и поставщика через `FilterBar`.
- Метрики страницы: доля решений за 48 ч, доля отказов поставщиков, замороженный капитал; графики: возраст складских позиций и причины отказов.
- Таблица приоритетных случаев: возврат и позиция, поставщик, сумма, возраст, причина, следующее действие; сортировка по сумме или возрасту.
- `internal/service/priority_test.go` – 13 тестов: исключение решённых позиций из `cases`, сортировка по сумме, доли решений и отказов (включая `null` при нулевом знаменателе и отмену отказа), возрастные корзины, независимость складского среза от периода, пустой набор без падения, неотрицательность сумм и три инварианта: сумма корзин равна итогу, старше 30 дней совпадает с корзинами `31-60` / `61-90` / `90+`, решённые позиции остаются в капитале.
- `internal/httpapi/server_test.go` – 7 тестов валидации: 400 на даты и пагинацию, 404 на неизвестный возврат и маршрут, 503 при недоступной БД, 200 на `/healthz` и `/api/meta`. Запуск: `go test ./...`.
- Проверки локально не запускались (нет Docker и Go); запуск и проверка выполняются в Codespaces.

## 6. Ограничения и открытые вопросы

- Managed MySQL на free-плане Render Blueprint недоступен, поэтому API подключается к внешней MySQL 8.4; `DATABASE_DSN` и `API_UPSTREAM` задаются вручную (`sync: false`), схему и сид применяют до первого деплоя.
- Fallback на SQLite или встроенную БД не реализован: SQL написан под MySQL 8.4.
- Повторный `docker compose up` без `docker compose down -v` не пересоздаёт БД: скрипты из `db/init` выполняются только на пустом volume.
- Авторизации нет, API только читает данные (`GET`); пагинация есть только у `/api/returns`.
- Нет данных о внутреннем времени обработки склада: решение определяется по отправке и событиям; причина `other` не расшифрована.
- Данные учебные и синтетические; выводы и цифры требуют проверки на реальных процессах. Открытые вопросы – подключение реальных данных 1С, расшифровка причины `other` и учёт времени обработки на складе.
- В `render.yaml` нет секретов: `DATABASE_DSN` и `API_UPSTREAM` помечены `sync: false`; на free-плане сервисы засыпают при простое, первый запрос может быть медленным.
- Учебный характер набора и отсутствие авторизации не позволяют использовать стенд как промышленную систему.
