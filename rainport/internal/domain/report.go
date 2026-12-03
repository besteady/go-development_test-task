package domain

import (
	"time"

	"github.com/google/uuid"
)

type Report struct {
	Name       string    `json:"name"`
	UserID     uuid.UUID `json:"userId"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	CreateTime time.Time `json:"createTime"`
}
