# api-bench

Простой бенчмарк для HTTP API: отправляет N запросов к указанному адресу и выводит статистику по времени выполнения.

## Установка и запуск

```bash
go build -o api-bench .
./api-bench -api http://localhost:8080/v1/users
```

Или без сборки:

```bash
go run . -api http://localhost:8080/v1/users
```

## Флаги

| Флаг        | По умолчанию          | Описание                                                  |
|-------------|-----------------------|-----------------------------------------------------------|
| `-api`      | `http://example.com`  | URL, куда отправлять запросы                              |
| `-method`   | `GET`                 | HTTP-метод (GET, POST, PUT, DELETE и т.д.)                |
| `-n`        | `1000`                | Количество запросов                                       |
| `-header`   | —                     | Заголовок в формате `"Key: Value"`, можно указывать несколько раз |
| `-H`        | —                     | Короткий алиас для `-header`                              |

## Примеры

Простой GET-запрос:

```bash
./api-bench -n 100 -api http://localhost:8080/health
```

POST с заголовками:

```bash
./api-bench -n 500 -method POST -api http://localhost:8080/v1/users \
  -header "Authorization: Bearer token" \
  -header "Content-Type: application/json"
```

Заголовки можно задавать как через `-header`, так и через короткий `-H`:

```bash
./api-bench -method PUT -api http://localhost:8080/v1/users/1 \
  -H "Authorization: Bearer token" \
  -H "X-Custom-Header: value"
```

## Пример вывода

```
----- results -----
requests sent:  1000
completed:      1000 (ok: 1000, failed: 0)
total time:     1.234s
requests/sec:   810.37
--- latency ---
  min: 1.2ms
  avg: 5.1ms
  max: 120.4ms
  p50 (median): 4.8ms
  p90: 9.3ms
  p95: 12.7ms
  p99: 38.1ms
```

## Описание статистики

- `requests sent` — сколько запросов было отправлено.
- `completed` — сколько завершилось (`ok` — успешные, `failed` — с ошибкой).
- `total time` — общее время выполнения всего бенчмарка.
- `requests/sec` — пропускная способность (запросов в секунду).
- `latency` — время выполнения запросов:
  - `min` / `max` — минимальное и максимальное;
  - `avg` — среднее;
  - `p50` (медиана), `p90`, `p95`, `p99` — перцентили для оценки разброса задержек.
