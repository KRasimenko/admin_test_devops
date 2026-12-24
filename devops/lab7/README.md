# event-service

![CI](https://github.com/triddov/event-service/actions/workflows/ci.yml/badge.svg)
![Docker](https://github.com/triddov/event-service/actions/workflows/docker.yml/badge.svg)

Микросервис «Мероприятия» на Go kit (HTTP :8080, gRPC :9090).

## Запуск

```bash
go run .
docker run --rm -p 8080:8080 -p 9090:9090 triddov/event-service:main
```

## HTTP API

| Метод | Путь | Описание |
|-------|------|----------|
| POST | /events | создать мероприятие |
| GET | /events/{id} | получить мероприятие |
| POST | /events/{id}/buy | купить билет |
