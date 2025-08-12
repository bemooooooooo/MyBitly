# HTTP-сервер для сокращения ссылок на Go

Проект: Веб-сервер для сокращения ссылок (аналог bit.ly)

## Общее описание

Разработать HTTP-сервер, который принимает длинные URL-ссылки и возвращает короткие (например, <http://localhost/abc123>). Сервер должен сохранять соответствие между короткими и длинными ссылками, а при переходе по короткой ссылке — перенаправлять пользователя на исходный URL.

## Функциональные требования

1. Основные эндпоинты:

- `POST /shorten` — создание короткой ссылки.
  - Принимает JSON:
    ```{"url": "https://example.com/very-long-url..."}```.
  - Возвращает JSON:
    ```{"short_url": "http://localhost/abc123"}```.

- `GET /{short_code}` — перенаправление на исходный URL (код 302).

- `GET /stats/{short_code}` — статистика переходов по ссылке.

### Опционально

- Автоматическое удаление старых ссылок (например, неиспользуемых >30 дней).

- Кастомные короткие коды (POST /shorten?custom=mycode).

- JWT-аутентификация для защиты API.

## Технические требования

1. **Язык**: Golang (стандартная библиотека net/http или фреймворк chi/gin).
2. **Хранение данных**:

   - В памяти (map) — для простой версии.

   - В PostgreSQL/SQLite — для продвинутой версии.

3. **Генерация короткого кода**:

   - Случайные символы (a-zA-Z0-9) длиной 6-8 символов.

   - Проверка на уникальность.

4. **Логирование**: Запись ошибок и запросов в файл/консоль.

5. **Конфигурация**: Порт сервера и базы данных задаются через переменные окружения (.env).

## **Структура** данных

Пример для хранения в памяти:

```go
type ShortURL struct {
    OriginalURL string    `json:"original_url"`
    ShortCode   string    `json:"short_code"`
    CreatedAt   time.Time `json:"created_at"`
    Clicks      int       `json:"clicks"`
}
```

Для базы данных:

```sql
CREATE TABLE short_urls (
    id SERIAL PRIMARY KEY,
    original_url TEXT NOT NULL,
    short_code VARCHAR(10) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    clicks INT DEFAULT 0
);
```

## Пример работы

**Создание короткой ссылки:**

Запрос:

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://google.com/search?q=golang"}'
```

Ответ:

```json
{"short_url": "http://localhost/abc123"}
```

**Переход по короткой ссылке:**

```bash
curl -v http://localhost:8080/abc123
> HTTP/1.1 302 Found
> Location: https://google.com/search?q=golang
```

**Статистика:**

Запрос:

```bash
curl http://localhost:8080/stats/abc123
```

Ответ:

```json
{"original_url": "https://google.com/...", "clicks": 42, "created_at": "2024-05-20T12:00:00Z"}
```

## Этапы разработки

1. Реализовать базовые эндпоинты (/shorten и /{code}) с хранением в памяти.

2. Добавить логирование и обработку ошибок (например, дублирование short_code).

3. Подключить базу данных.
   1. (Опционально) Настроить Docker-контейнер для сервера и БД.

## Критерии успеха

- Сервер обрабатывает 100+ RPS (можно проверить через wrk/ab).

- Нет утечек памяти (профилирование pprof).

- Корректные HTTP-коды ответов (400 для невалидных данных, 404 для неизвестных short_code).

### Дополнительные задания

- Написать unit- и integration-тесты (go test).

- Добавить Prometheus-метрики для мониторинга запросов.

- Реализовать rate-limiting (например, 100 запросов/мин на IP).
