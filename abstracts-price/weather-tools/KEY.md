# weather-tools — авторские решения

## Задание 1

`helper/interface.go`

```go
package helper

import (
	"sort"

	"weather-tools/domain"
)

func ClosestAnyHorizon(forecast []domain.IHorizon, target uint) *domain.IHorizon {
	if len(forecast) == 0 {
		return nil
	}
	i := sort.Search(len(forecast), func(i int) bool {
		return forecast[i].GetTimestamp() >= target
	})
	if i == len(forecast) {
		return &forecast[i-1]
	}
	if i > 0 && target-forecast[i-1].GetTimestamp() <= forecast[i].GetTimestamp()-target {
		i--
	}
	return &forecast[i]
}
```

## Задание 2

`helper/generic.go`

```go
package helper

import (
	"sort"

	"weather-tools/domain"
)

func ClosestHorizon[T any](forecast []domain.Horizon[T], target uint) *domain.Horizon[T] {
	if len(forecast) == 0 {
		return nil
	}
	i := sort.Search(len(forecast), func(i int) bool {
		return forecast[i].Timestamp >= target
	})
	if i == len(forecast) {
		return &forecast[i-1]
	}
	if i > 0 && target-forecast[i-1].Timestamp <= forecast[i].Timestamp-target {
		i--
	}
	return &forecast[i]
}
```

## Задание 3

`station/reflect.go`

```go
package station

import (
	"reflect"

	"github.com/google/uuid"
)

func FindUUIDsReflect(v any) []UUIDField {
	var result []UUIDField
	uuidType := reflect.TypeFor[uuid.UUID]()

	var walk func(reflect.Value, string)
	walk = func(v reflect.Value, prefix string) {
		if v.Kind() != reflect.Struct {
			return
		}
		for i := range v.NumField() {
			field := v.Field(i)
			if !field.CanInterface() {
				continue
			}
			path := prefix + v.Type().Field(i).Name

			switch {
			case field.Type() == uuidType:
				result = append(result, UUIDField{
					Path:  path,
					Value: field.Interface().(uuid.UUID),
				})
			case field.Kind() == reflect.Struct:
				walk(field, path+".")
			}
		}
	}

	walk(reflect.Indirect(reflect.ValueOf(v)), "")
	return result
}
```

## Задание 4

Замените функцию `generate` в `station/internal/uuidgen/main.go`.

```go
func generate(buf *bytes.Buffer, name string, model any) {
	fields := station.FindUUIDsReflect(model)

	fmt.Fprintf(buf, "func Find%sUUIDs(v %s) []UUIDField {\n", name, name)
	fmt.Fprintln(buf, "return []UUIDField{")

	for _, field := range fields {
		fmt.Fprintf(buf, "{Path: %q, Value: v.%s},\n", field.Path, field.Path)
	}

	fmt.Fprintln(buf, "}\n}")
}
```
