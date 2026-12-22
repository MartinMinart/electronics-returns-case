# API

API отдаёт синтетический учебный набор возвратов «Электик» в JSON; все маршруты – только GET.

## Маршруты

| Метод | Путь | Параметры | Ответ | Коды |
|---|---|---|---|---|
| GET | `/healthz` | нет | `{"status":"ok"}` | 200, 503 |
| GET | `/api/meta` | нет | `manifest`, `suppliers` | 200, 503 |
| GET | `/api/operations` | `from`, `to`, `supplier_id`, `q` | `count`, `quantity`, `amount_minor`, `days`, `suppliers` | 200, 400, 503 |
| GET | `/api/returns-priority` | `from`, `to`, `supplier_id`, `q`, `age_bucket`, `reason` | `decisions`, `rejections`, `capital`, `cases` | 200, 400, 503 |
| GET | `/api/returns` | `from`, `to`, `supplier_id`, `q`, `page`, `page_size` | `items`, `total` | 200, 400, 503 |
| GET | `/api/returns/{id}` | `id` в пути | `row`, `policy`, `shipments`, `events`, `financial_entries` | 200, 404, 503 |
| GET | `/api/snapshot` | нет | весь `Dataset` | 200, 503 |

## Эндпоинты

### GET /healthz

Проверяет соединение с БД (Ping с таймаутом 1 с).

```bash
curl 'http://localhost:8080/healthz'
```

```json
{"status": "ok"}
```

### GET /api/meta

Возвращает `manifest` и список поставщиков `suppliers`. Параметров нет.

```bash
curl 'http://localhost:8080/api/meta'
```

```json
{
  "manifest": {"version": "electronics-1.0.0", "as_of": "2026-09-30T23:59:59+03:00", "timezone": "Europe/Moscow", "currency": "RUB", "default_from": "2026-07-01", "default_to": "2026-09-30", "files": {}},
  "suppliers": [{"id": "SUP-A", "name": "ТехноОпт"}]
}
```

Массив `suppliers` содержит 8 поставщиков, здесь показан один элемент.

### GET /api/operations

Операционный отчёт по `shipments` (поступления от поставщиков) за период: итоги, разбивка по дням и поставщикам.

Параметры периода и фильтра (те же у `/api/returns-priority` и `/api/returns`):
- `from`, `to` – даты ГГГГ-ММ-ДД; по умолчанию `manifest.default_from` (2026-07-01) и `manifest.default_to` (2026-09-30); обе даты включены; `to` не раньше `from`, разница не больше 366 суток;
- `supplier_id` – строка; пустое значение – все поставщики;
- `q` – принимается фильтром, но в `/api/operations` и `/api/returns-priority` не используется; в `/api/returns` ищет без учёта регистра по `id`, `return_id`, `product`, `supplier_name`.

```bash
curl 'http://localhost:8080/api/operations?from=2026-09-01&to=2026-09-01&supplier_id=SUP-H'
```

```json
{
  "count": 2, "quantity": 18, "amount_minor": 9944635,
  "days": [{"date": "2026-09-01", "count": 2, "amount_minor": 9944635}],
  "suppliers": [{"id": "SUP-H", "name": "ПроЭлектро", "count": 2, "quantity": 18, "amount_minor": 9944635}]
}
```

### GET /api/returns-priority

Отчёт приоритетов: доля решений за 48 ч, отказы поставщиков, замороженный капитал и приоритетные случаи. Период и `supplier_id` влияют на `decisions` и `rejections`; складской срез `capital` и `cases` от периода не зависит, только от `supplier_id`.

Дополнительные параметры среза (оба необязательны, без них ответ прежний):
- `age_bucket` – корзина возраста складской позиции: `0-30`, `31-60`, `61-90` или `90+`; считает складской срез, `capital` и `cases` только по позициям выбранной корзины;
- `reason` – причина отказа поставщика: `deadline`, `packaging`, `policy` или `other`; считает `decisions` и `rejections` по позициям, у которых есть видимый отказ с этой причиной, а `capital` и `cases` – по тем же позициям.

Если фильтр среза задан, остальные показатели пересчитываются на отобранных позициях (знаменатели долей – тоже). Действительные значения возвращаются в ответе в полях `age_bucket` и `reason`; без фильтра этих полей нет. Некорректное значение – 400.

```bash
curl 'http://localhost:8080/api/returns-priority?from=2026-09-01&to=2026-09-30'
```

Фрагмент ответа: часть полей опущена (в `decisions` нет `decided`), в `cases` показан один элемент из 137.

```json
{
  "from": "2026-09-01",
  "to": "2026-09-30",
  "supplier_id": "",
  "as_of": "2026-09-30T23:59:59+03:00",
  "decisions": {"received": 241, "within_48": 125, "share": 51.9, "note": "Решение – первая отправка поставщику или событие принятия/отказа. Нужны даты поступления и событий; позиции без решения считаются нерешёнными за 48 ч."},
  "rejections": {"dispatched": 130, "received": 240, "rejected": 24, "share_of_dispatched": 18.5, "share_of_received": 10, "reasons": {"deadline": 9, "packaging": 5, "policy": 4, "other": 6}},
  "capital": {"lines": 160, "quantity": 309, "value_minor": 240000000, "over_30_lines": 25, "over_30_value_minor": 36306571, "buckets": [{"key": "0-30", "label": "0–30 дней", "lines": 135}, {"key": "31-60", "label": "31–60 дней", "lines": 4}, {"key": "61-90", "label": "61–90 дней", "lines": 19}, {"key": "90+", "label": "Более 90 дней", "lines": 2}]},
  "cases": [{"id": "RL-240", "return_id": "R-240", "product": "Мышь беспроводная", "supplier_id": "SUP-A", "supplier_name": "ТехноОпт", "quantity": 3, "amount_minor": 1183272, "age_days": 24, "status": "on_warehouse", "reason": "not_sent", "reason_label": "Не отправлен поставщику", "next_action": "Принять решение: вернуть поставщику или списать"}]
}
```

### GET /api/returns

Список строк возврата с пагинацией. Параметры фильтра – как выше, плюс:
- `page` – целое от 1, по умолчанию 1 (код принимает до 10000);
- `page_size` – целое от 1 до 100, по умолчанию 25.

Сортировка – по `warehouse_received_at` по убыванию, затем по `id`. При неверных `page` или `page_size` возвращается 400.

```bash
curl 'http://localhost:8080/api/returns?from=2026-09-01&to=2026-09-30&q=RL-240&page=1&page_size=25'
```

```json
{
  "items": [{"id": "RL-240", "return_id": "R-240", "supplier_id": "SUP-A", "policy_id": "POL-A", "customer_id": "CL-029", "product": "Мышь беспроводная", "quantity": 3, "unit_book_cost_minor": 394424, "supplier_shipped_at": "2026-08-25T12:00:00+03:00", "requested_at": "2026-09-05T12:00:00+03:00", "warehouse_received_at": "2026-09-06T12:00:00+03:00", "packaging_complete": false, "quality": "good", "posted": true, "supplier_name": "ТехноОпт", "book_value_minor": 1183272, "stock_quantity": 3, "stock_value_minor": 1183272, "status": "on_warehouse"}],
  "total": 1
}
```

### GET /api/returns/{id}

Карточка строки возврата по точному `return_lines.id`. Параметров периода нет; если строки нет, возвращается 404.

```bash
curl 'http://localhost:8080/api/returns/RL-001'
```

Фрагмент ответа: часть полей `row` опущена.

```json
{
  "row": {"id": "RL-001", "return_id": "R-001", "supplier_id": "SUP-H", "supplier_name": "ПроЭлектро", "policy_id": "POL-H", "customer_id": "CL-045", "product": "Ноутбук 15.6", "quantity": 2, "unit_book_cost_minor": 389900, "book_value_minor": 779800, "stock_quantity": 0, "stock_value_minor": 0, "warehouse_received_at": "2026-04-01T12:00:00+03:00", "quality": "defective", "posted": true, "status": "accepted"},
  "policy": {"id": "POL-H", "supplier_id": "SUP-H", "valid_from": "2026-01-01", "valid_to": null, "confirmed": true, "window_days": 21, "starts_at": "supplier_shipped_at", "ends_at": "supplier_received_at", "include_first_day": false, "calendar": "calendar_days", "requires_packaging": false, "accepts_good_quality": true},
  "shipments": [{"id": "SR-017", "supplier_id": "SUP-H", "dispatched_at": "2026-04-03T12:00:00+03:00", "posted": true, "lines": [{"id": "AL-017", "return_line_id": "RL-001", "quantity": 2}]}],
  "events": [{"event_id": "EV-0033", "allocation_id": "AL-017", "type": "received", "quantity": 2, "reason": null, "occurred_at": "2026-04-04T12:00:00+03:00", "recorded_at": "2026-04-04T12:00:00+03:00", "reverses_event_id": null}, {"event_id": "EV-0034", "allocation_id": "AL-017", "type": "accepted", "quantity": 2, "reason": null, "occurred_at": "2026-04-06T12:00:00+03:00", "recorded_at": "2026-04-06T12:00:00+03:00", "reverses_event_id": null}],
  "financial_entries": []
}
```

### GET /api/snapshot

Отдаёт весь датасет `Dataset`: `manifest`, `suppliers`, `supplier_policies`, `returns`, `supplier_returns`, `events`, `stock_movements`, `financial_entries`, `shipments`. Параметров нет.

```bash
curl 'http://localhost:8080/api/snapshot'
```

Фрагмент ответа: по одному элементу каждого массива.

```json
{
  "manifest": {"version": "electronics-1.0.0", "as_of": "2026-09-30T23:59:59+03:00", "timezone": "Europe/Moscow", "currency": "RUB", "default_from": "2026-07-01", "default_to": "2026-09-30", "files": {}},
  "suppliers": [{"id": "SUP-A", "name": "ТехноОпт"}],
  "supplier_policies": [{"id": "POL-A", "supplier_id": "SUP-A", "valid_from": "2026-08-01", "valid_to": null, "confirmed": true, "window_days": 14, "starts_at": "supplier_shipped_at", "ends_at": "supplier_received_at", "include_first_day": false, "calendar": "calendar_days", "requires_packaging": false, "accepts_good_quality": true}],
  "returns": [{"id": "RL-001", "return_id": "R-001", "supplier_id": "SUP-H", "policy_id": "POL-H", "customer_id": "CL-045", "product": "Ноутбук 15.6", "quantity": 2, "unit_book_cost_minor": 389900, "supplier_shipped_at": "2026-03-10T12:00:00+03:00", "requested_at": "2026-03-26T12:00:00+03:00", "warehouse_received_at": "2026-04-01T12:00:00+03:00", "packaging_complete": false, "quality": "defective", "posted": true}],
  "supplier_returns": [{"id": "SR-001", "supplier_id": "SUP-F", "dispatched_at": "2026-08-03T12:00:00+03:00", "posted": true, "lines": [{"id": "AL-001", "return_line_id": "RL-081", "quantity": 1}]}],
  "events": [{"event_id": "EV-0001", "allocation_id": "AL-001", "type": "received", "quantity": 1, "reason": null, "occurred_at": "2026-08-04T12:00:00+03:00", "recorded_at": "2026-08-04T12:00:00+03:00", "reverses_event_id": null}],
  "stock_movements": [{"id": "M-0001", "return_line_id": "RL-001", "quantity_delta": 2, "value_delta_minor": 779800, "occurred_at": "2026-04-01T12:00:00+03:00", "recorded_at": "2026-04-01T12:00:00+03:00"}],
  "financial_entries": [{"id": "F-001", "return_line_id": "RL-045", "type": "resale", "amount_minor": 2367600, "occurred_at": "2026-09-29T12:00:00+03:00"}],
  "shipments": [{"id": "SH-0001", "supplier_id": "SUP-C", "shipped_at": "2026-04-01T12:00:00+03:00", "quantity": 7, "amount_minor": 7674973}]
}
```

## Ошибки

Ошибки `/healthz` и `/api/*` возвращаются в одном формате `{"error":"…"}`; успешный ответ – код 200 и JSON по маршруту.

| Код | Сообщение | Когда |
|---|---|---|
| 400 | начало периода должно быть датой ГГГГ-ММ-ДД | `from` не разобран как дата |
| 400 | конец периода должен быть датой не раньше начала | `to` не дата или раньше `from` |
| 400 | период не должен превышать один год | разница `to` и `from` больше 366 суток |
| 400 | Некорректные параметры страницы | `page` или `page_size` не целое, меньше 1, `page` больше 10000 или `page_size` больше 100 |
| 404 | Возврат не найден | `/api/returns/{id}`: строки с таким `id` нет |
| 404 | Маршрут не найден | неизвестный путь под `/api/` |
| 503 | Не удалось получить данные из базы. Повторите запрос. | ошибка чтения датасета на любом `/api/*` |
| 503 | База данных временно недоступна | `/healthz` не смог выполнить Ping |

## Ограничения

- Только `GET`: запись, изменение и удаление через API не предусмотрены.
- Авторизации нет: токены, сессии и проверка прав не используются.
- Все ответы отдаются с `Cache-Control: no-store` и `X-Content-Type-Options: nosniff`; JSON – `application/json; charset=utf-8`.
- Пагинация есть только у `/api/returns`; остальные отчёты и `/api/snapshot` отдают данные целиком.
- Период `from`–`to` ограничен одним годом (не больше 366 суток) и включает обе даты; даты трактуются в зоне Europe/Moscow.
- Данные читаются из PostgreSQL на каждый запрос; запись в БД из API не выполняется.
