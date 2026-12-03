package helper

import (
	"sort"
	"weather-tools/domain"
)

func ClosestTempHorizon(forecast []domain.TempHorizon, target uint) *domain.TempHorizon {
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

func ClosestPressureHorizon(forecast []domain.PressureHorizon, target uint) *domain.PressureHorizon {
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

func ClosestRainFlagHorizon(forecast []domain.RainFlagHorizon, target uint) *domain.RainFlagHorizon {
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
