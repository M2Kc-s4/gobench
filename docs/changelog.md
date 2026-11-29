# Changelog

Формат: [Keep a Changelog](https://keepachangelog.com/ru/1.1.0/),
версионирование: [SemVer](https://semver.org/lang/ru/).

## [Unreleased][Unreleased]

## [0.1.0][0.1.0] - 2026-11-29

Первый релиз:  утилита нагрузочного тестирования HTTP API.

### Added

- Конфигурирование прогона флагами: `-c` (число соединений), `-d` (длительность), `-m` (HTTP-метод).
- Генерация нагрузки: пул воркеров с keep-alive, остановка по времени или по Ctrl+C с выводом итогов.
- Метрики: RPS, latency (avg, stdev, max, p50, p95, p99), число запросов и ошибок, Transfer/sec.
- Консольный вывод.
- HTML-отчёт с графиками (RPS, latency, ошибки по секундам), флаг `-html`.
- Пороговые значения для CI: `--max-p95` и `--max-errors`, код выхода 1 при их превышении, 2 при неверных параметрах.
- Интеграция с GitHub Actions: нагрузочный прогон демо-API как quality gate, отчёт сохраняется как артефакт.
- Демо-API.
- Каркас проекта: CI (lint, test, build), pre-commit, шаблоны PR и Issue.

### Known limitations

- Все замеры хранятся в памяти, на очень длинных прогонах расход памяти растёт.
- Таймаут запроса фиксирован (5 секунд), заголовки и тело запроса не настраиваются.
- Нет учёта coordinated omission: при замедлении сервера нагрузка снижается вместе с ним.
- Пороги только по p95 и доле ошибок.
- JSON-отчёта нет, только консоль и HTML.


[Unreleased]: https://github.com/OWNER/gobench/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/OWNER/gobench/releases/tag/v0.1.0
