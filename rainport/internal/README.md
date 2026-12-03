# Внутренние пакеты rainport

- Точка входа собирает сервер, часы и хранилище. [cmd/server](cmd/server/README.md)
- HTTP-слой разбирает запросы и работает с хранилищем через интерфейс `Repository`. [handlers](handlers/README.md)
- Готовый конвертер координат в геохэш. [geohash](geohash/README.md)
- Реализация репозитория в памяти хранит репорты. [repo/inmem](repo/inmem/README.md)
- HTTP-слой и репозиторий используют общую модель репорта. [domain](domain/README.md)
