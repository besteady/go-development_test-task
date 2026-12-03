package helper_test

import (
	"testing"
	"time"

	"weather-tools/domain"
	"weather-tools/helper"
)

func toTimestamp(dt string) uint {
	t, err := time.Parse(time.DateTime, dt)
	if err != nil {
		panic(err)
	}
	return uint(t.Unix())
}

var (
	temperatureTarget = toTimestamp("2025-01-01 09:15:00")
	pressureTarget    = toTimestamp("2025-01-01 13:30:00")
	rainTarget        = toTimestamp("2025-01-01 17:45:00")
)

var (
	temps = []domain.TempHorizon{
		{Value: -3.2, Timestamp: toTimestamp("2025-01-01 00:00:00")},
		{Value: -3.5, Timestamp: toTimestamp("2025-01-01 01:00:00")},
		{Value: -3.8, Timestamp: toTimestamp("2025-01-01 02:00:00")},
		{Value: -4.0, Timestamp: toTimestamp("2025-01-01 03:00:00")},
		{Value: -4.1, Timestamp: toTimestamp("2025-01-01 04:00:00")},
		{Value: -3.9, Timestamp: toTimestamp("2025-01-01 05:00:00")},
		{Value: -3.4, Timestamp: toTimestamp("2025-01-01 06:00:00")},
		{Value: -2.8, Timestamp: toTimestamp("2025-01-01 07:00:00")},
		{Value: -2.0, Timestamp: toTimestamp("2025-01-01 08:00:00")},
		{Value: -1.1, Timestamp: toTimestamp("2025-01-01 09:00:00")},
		{Value: -0.2, Timestamp: toTimestamp("2025-01-01 10:00:00")},
		{Value: 0.6, Timestamp: toTimestamp("2025-01-01 11:00:00")},
		{Value: 1.2, Timestamp: toTimestamp("2025-01-01 12:00:00")},
		{Value: 1.7, Timestamp: toTimestamp("2025-01-01 13:00:00")},
		{Value: 2.0, Timestamp: toTimestamp("2025-01-01 14:00:00")},
		{Value: 1.8, Timestamp: toTimestamp("2025-01-01 15:00:00")},
		{Value: 1.3, Timestamp: toTimestamp("2025-01-01 16:00:00")},
		{Value: 0.7, Timestamp: toTimestamp("2025-01-01 17:00:00")},
		{Value: 0.1, Timestamp: toTimestamp("2025-01-01 18:00:00")},
		{Value: -0.5, Timestamp: toTimestamp("2025-01-01 19:00:00")},
		{Value: -1.0, Timestamp: toTimestamp("2025-01-01 20:00:00")},
		{Value: -1.5, Timestamp: toTimestamp("2025-01-01 21:00:00")},
		{Value: -2.0, Timestamp: toTimestamp("2025-01-01 22:00:00")},
		{Value: -2.6, Timestamp: toTimestamp("2025-01-01 23:00:00")},
	}

	pressures = []domain.PressureHorizon{
		{Value: 748, Timestamp: toTimestamp("2025-01-01 00:00:00")},
		{Value: 748, Timestamp: toTimestamp("2025-01-01 01:00:00")},
		{Value: 747, Timestamp: toTimestamp("2025-01-01 02:00:00")},
		{Value: 747, Timestamp: toTimestamp("2025-01-01 03:00:00")},
		{Value: 746, Timestamp: toTimestamp("2025-01-01 04:00:00")},
		{Value: 746, Timestamp: toTimestamp("2025-01-01 05:00:00")},
		{Value: 745, Timestamp: toTimestamp("2025-01-01 06:00:00")},
		{Value: 745, Timestamp: toTimestamp("2025-01-01 07:00:00")},
		{Value: 744, Timestamp: toTimestamp("2025-01-01 08:00:00")},
		{Value: 744, Timestamp: toTimestamp("2025-01-01 09:00:00")},
		{Value: 743, Timestamp: toTimestamp("2025-01-01 10:00:00")},
		{Value: 743, Timestamp: toTimestamp("2025-01-01 11:00:00")},
		{Value: 742, Timestamp: toTimestamp("2025-01-01 12:00:00")},
		{Value: 742, Timestamp: toTimestamp("2025-01-01 13:00:00")},
		{Value: 743, Timestamp: toTimestamp("2025-01-01 14:00:00")},
		{Value: 743, Timestamp: toTimestamp("2025-01-01 15:00:00")},
		{Value: 744, Timestamp: toTimestamp("2025-01-01 16:00:00")},
		{Value: 744, Timestamp: toTimestamp("2025-01-01 17:00:00")},
		{Value: 745, Timestamp: toTimestamp("2025-01-01 18:00:00")},
		{Value: 745, Timestamp: toTimestamp("2025-01-01 19:00:00")},
		{Value: 746, Timestamp: toTimestamp("2025-01-01 20:00:00")},
		{Value: 746, Timestamp: toTimestamp("2025-01-01 21:00:00")},
		{Value: 747, Timestamp: toTimestamp("2025-01-01 22:00:00")},
		{Value: 748, Timestamp: toTimestamp("2025-01-01 23:00:00")},
	}

	rains = []domain.RainFlagHorizon{
		{Value: false, Timestamp: toTimestamp("2025-01-01 00:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 01:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 02:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 03:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 04:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 05:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 06:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 07:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 08:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 09:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 10:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 11:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 12:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 13:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 14:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 15:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 16:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 17:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 18:00:00")},
		{Value: true, Timestamp: toTimestamp("2025-01-01 19:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 20:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 21:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 22:00:00")},
		{Value: false, Timestamp: toTimestamp("2025-01-01 23:00:00")},
	}
)

func BenchmarkClosestHorizonNaive(b *testing.B) {
	for b.Loop() {
		_ = helper.ClosestTempHorizon(temps, temperatureTarget)
		_ = helper.ClosestPressureHorizon(pressures, pressureTarget)
		_ = helper.ClosestRainFlagHorizon(rains, rainTarget)
	}
}
