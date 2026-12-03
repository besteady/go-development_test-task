# Задания для семинара «Цена абстракций в Go»

## Задание 1. Реализация с помощью интерфейса

### Цель задачи

Научиться применять интерфейсы Go для обработки значений разных типов с общим
поведением. Готовые функции ищут ближайшую точку во временном ряду для трёх
типов погодных данных.

### Условие задачи

1. Изучите функции в `helper/naive.go`. Прогноз отсортирован по возрастанию времени. Для пустого ряда верните `nil`, при равном расстоянии выберите более раннюю точку.
2. В `helper/interface.go` реализуйте `func ClosestAnyHorizon(forecast []domain.IHorizon, target uint) *domain.IHorizon`.
3. Раскомментируйте `BenchmarkClosestHorizonInterface` целиком в `helper/interface_test.go` и добавьте импорты `testing` и `weather-tools/helper`.
4. Запустите бенчмарки `make bench`. Сравните результаты `BenchmarkClosestHorizonInterface` с `BenchmarkClosestHorizonNaive`. Объясните разницу.

### Время на решение

10 минут.

## Задание 2. Реализация с помощью обобщённой функции

### Цель задачи

Устранить дублирование логики с помощью дженериков в Go.

### Условие задачи

1. Реализуйте в `helper/generic.go` функцию `func ClosestHorizon[T any](forecast []domain.Horizon[T], target uint) *domain.Horizon[T]` с теми же правилами поиска.
2. Раскомментируйте `BenchmarkClosestHorizon` целиком в `helper/generic_test.go` и добавьте импорты `testing` и `weather-tools/helper`.
3. Запустите бенчмарки `make bench`. Сравните результаты `BenchmarkClosestHorizonInterface` с `BenchmarkClosestHorizon`. Объясните результаты.

### Время на решение

10 минут.

## Задание 3. Реализация с помощью рефлексии

### Цель задачи

Научиться применять рефлексию в Go для обработки структур разных типов. Для этого вам представлены модели ответов различных погодных станций, содержащие вложенные структуры и поля типа `uuid.UUID`.

### Условие задачи

1. Изучите модели погодных станций в файле `station/models.go`.
2. В `station/reflect.go` реализуйте `func FindUUIDsReflect(v any) []UUIDField`. Для переданной модели станции найдите экспортируемые поля типа `uuid.UUID` во вложенных структурах. Возвращайте пути от корня, например `Measurements.Temperature.ID`, и значения полей.
3. Раскомментируйте `BenchmarkFindUUIDsReflect` целиком в `station/station_test.go` и добавьте импорты `testing` и `weather-tools/station`.
4. Запустите бенчмарки `make bench`.

### Время на решение

10 минут.

## Задание 4. Реализация с помощью генерации кода

### Цель задачи

Научиться применять генерацию кода для устранения накладных расходов рефлексии во время выполнения программы.

### Условие задачи

1. Изучите код генератора в файле `station/internal/uuidgen/main.go`.
2. Реализуйте функцию `generate`, используя функцию `FindUUIDsReflect` из предыдущего задания. Генерируемый код должен обращаться к UUID-полям напрямую, без использования рефлексии.
3. Запустите генерацию кода командой `go generate ./station`.
4. Раскомментируйте `BenchmarkFindUUIDsGenerated` целиком в `station/station_test.go`.
5. Запустите бенчмарки `make bench`. Сравните результаты `BenchmarkFindUUIDsReflect` и `BenchmarkFindUUIDsGenerated`. Объясните разницу.

### Время на решение

10 минут.
