# rainport

HTTP-сервис на Go для приёма и хранения репортов пользователей о дожде.

## Functional requirements

1. Пользователь может отправить репорт. Фронтенд передаёт имя `user-report_<uuid>` и координаты. Сервер добавляет время создания и ID пользователя.
2. Пользователь может удалить свой репорт, нажав на карте «Нет дождя».
3. Сервис отдаёт список репортов за последний час для отображения на карте.

## Non-Functional requirements

1. Репорты хранятся в памяти.
2. ID пользователя передаётся в HTTP-заголовке `X-User-ID` запросов Create и Delete.
3. List принимает обязательный [геохэш](https://en.wikipedia.org/wiki/Geohash) из 5–7 символов для фильтрации по ячейке.


## High-level design

```mermaid
flowchart LR
    subgraph Clients
        CreateReport(["user<br>create report"])
        DeleteReport(["user<br>delete report"])
        ShowMap(["frontend<br>show map with reports"])
    end

    Rainport["rainport"]

    CreateReport -->|POST| Rainport
    DeleteReport -->|DELETE| Rainport
    ShowMap -->|GET| Rainport

    Rainport -.->|created Report| CreateReport
    Rainport -.->|200| DeleteReport
    Rainport -.->|"[]Report"| ShowMap
```

[Команды запуска](Makefile)

[Задание](TASK.md)

[HTTP API в формате OpenAPI](api/openapi.yaml)

[Сценарии e2e-тестов](AUTOTESTS.md)
