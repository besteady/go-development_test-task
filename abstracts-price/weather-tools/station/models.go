package station

import "github.com/google/uuid"

//go:generate go run ./internal/uuidgen

type UUIDField struct {
	Path  string
	Value uuid.UUID
}

type (
	Sensor struct {
		ID    uuid.UUID
		Value float64
		Unit  string
	}
	Measurements struct {
		Temperature Sensor
		Humidity    Sensor
		Pressure    Sensor
	}
	WeatherStation struct {
		ID           uuid.UUID
		Name         string
		Measurements Measurements
	}
)

type MarineStation struct {
	ID    uuid.UUID
	Name  string
	Wind  Sensor
	Water Sensor
}
