# gobench

[![CI](https://github.com/M2Kc-s4/gobench/actions/workflows/ci.yaml/badge.svg)](https://github.com/M2Kc-s4/gobench/actions/workflows/ci.yaml)
[![codecov](https://codecov.io/gh/OWNER/gobench/graph/badge.svg)](https://codecov.io/gh/OWNER/gobench)

Утилита нагрузочного тестирования HTTP API на Go.
Собирает метрики (RPS, latency p50/p95/p99, ошибки), строит HTML-отчёт с графиками
и возвращает код выхода для CI по пороговым значениям.

## Возможности
- Конфигурирование прогона: число соединений, длительность, HTTP-метод
- Метрики: RPS, latency (avg, stdev, max, p50, p95, p99), число ошибок, Transfer/sec
- Вывод в консоль
- HTML-отчёт с графиками (RPS, latency, ошибки по секундам), без внешних зависимостей
- Пороги `--max-p95` и `--max-errors` с кодом выхода для CI

## Быстрый старт
Нужен Go 1.22 или новее.
```bash
git clone https://github.com/M2Kc-s4/gobench
cd gobench
go build -o bin/gobench ./cmd
```

Запуск демо-API и нагрузки:
```bash
go run ./test_api.go                       # в первом терминале
./bin/gobench -c 50 -d 10s http://localhost:8080/ping
```

## Параметры
| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-c` | 10 | число соединений (виртуальных пользователей) |
| `-d` | 10s | длительность теста (`30s`, `2m`) |
| `-m` | GET | HTTP-метод (GET, POST, PUT, PATCH, DELETE, HEAD) |
| `-html` | нет | путь для сохранения HTML-отчёта |
| `--max-p95` | нет | порог p95 latency, например `200ms` |
| `--max-errors` | нет | порог доли ошибочных запросов в процентах |

URL указывается последним, после всех флагов.

## Примеры
```bash
# простой прогон
gobench -c 100 -d 30s http://localhost:8080/ping

# POST и HTML-отчёт
gobench -c 20 -d 10s -m POST -html report.html http://localhost:8080/ping

# quality gate для CI
gobench -c 20 -d 10s --max-p95 100ms --max-errors 1 http://localhost:8080/ping
```

Пример вывода (значения зависят от машины):
```
Running 10s test @ http://localhost:8080/ping
  50 connections, method GET
  Latency   avg 3.12ms  stdev 2.40ms  max 41.20ms
  Latency Distribution
     50%  2.60ms
     95%  7.10ms
     99%  12.40ms
  52310 requests in 10.00s, 1.20MB read
Requests/sec: 5231.00
Transfer/sec: 122.80KB
```

![HTML-отчёт](/docs/report.png)

## Коды выхода
| Код | Значение |
|-----|----------|
| 0 | тест выполнен, пороги не заданы или соблюдены |
| 1 | превышен хотя бы один порог |
| 2 | неверные параметры или ошибка записи отчёта |

## Интеграция с CI
В `.github/workflows/ci.yml` после тестов и сборки запускается демо-API и нагрузочный прогон
с порогами. При превышении порога шаг падает, и Pull Request нельзя смержить.
HTML-отчёт сохраняется как артефакт запуска (`load-test-report`).

## Архитектура
```
cmd/main.go    точка входа: разбор флагов, запуск, вывод, код выхода
config.go      флаги и валидация
loadtest.go    генерация нагрузки, метрики, пороги, HTML-отчёт
test_api.go    демо-API для проверки
```

Поток данных:
```
флаги -> Parse -> Run (воркеры, keep-alive)
      -> []Sample -> Summary (процентили, RPS, ошибки)
      -> консоль / HTML-отчёт / проверка порогов -> код выхода
```
Каждый воркер пишет замеры в свой срез без блокировок, после остановки срезы объединяются.
Графики в отчёте рисуются как встроенный SVG, поэтому отчёт открывается без интернета.

## Разработка
```bash
go test -race -cover ./...
```
история изменений в [CHANGELOG.md](CHANGELOG.md).

## Ограничения
См. раздел Known limitations в [CHANGELOG.md](CHANGELOG.md).
