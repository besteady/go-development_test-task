package helper_test

import (
	"weather-tools/domain"
)

var (
	tempsI = []domain.IHorizon{
		domain.TempHorizon{Value: -3.2, Timestamp: toTimestamp("2025-01-01 00:00:00")},
		domain.TempHorizon{Value: -3.5, Timestamp: toTimestamp("2025-01-01 01:00:00")},
		domain.TempHorizon{Value: -3.8, Timestamp: toTimestamp("2025-01-01 02:00:00")},
		domain.TempHorizon{Value: -4.0, Timestamp: toTimestamp("2025-01-01 03:00:00")},
		domain.TempHorizon{Value: -4.1, Timestamp: toTimestamp("2025-01-01 04:00:00")},
		domain.TempHorizon{Value: -3.9, Timestamp: toTimestamp("2025-01-01 05:00:00")},
		domain.TempHorizon{Value: -3.4, Timestamp: toTimestamp("2025-01-01 06:00:00")},
		domain.TempHorizon{Value: -2.8, Timestamp: toTimestamp("2025-01-01 07:00:00")},
		domain.TempHorizon{Value: -2.0, Timestamp: toTimestamp("2025-01-01 08:00:00")},
		domain.TempHorizon{Value: -1.1, Timestamp: toTimestamp("2025-01-01 09:00:00")},
		domain.TempHorizon{Value: -0.2, Timestamp: toTimestamp("2025-01-01 10:00:00")},
		domain.TempHorizon{Value: 0.6, Timestamp: toTimestamp("2025-01-01 11:00:00")},
		domain.TempHorizon{Value: 1.2, Timestamp: toTimestamp("2025-01-01 12:00:00")},
		domain.TempHorizon{Value: 1.7, Timestamp: toTimestamp("2025-01-01 13:00:00")},
		domain.TempHorizon{Value: 2.0, Timestamp: toTimestamp("2025-01-01 14:00:00")},
		domain.TempHorizon{Value: 1.8, Timestamp: toTimestamp("2025-01-01 15:00:00")},
		domain.TempHorizon{Value: 1.3, Timestamp: toTimestamp("2025-01-01 16:00:00")},
		domain.TempHorizon{Value: 0.7, Timestamp: toTimestamp("2025-01-01 17:00:00")},
		domain.TempHorizon{Value: 0.1, Timestamp: toTimestamp("2025-01-01 18:00:00")},
		domain.TempHorizon{Value: -0.5, Timestamp: toTimestamp("2025-01-01 19:00:00")},
		domain.TempHorizon{Value: -1.0, Timestamp: toTimestamp("2025-01-01 20:00:00")},
		domain.TempHorizon{Value: -1.5, Timestamp: toTimestamp("2025-01-01 21:00:00")},
		domain.TempHorizon{Value: -2.0, Timestamp: toTimestamp("2025-01-01 22:00:00")},
		domain.TempHorizon{Value: -2.6, Timestamp: toTimestamp("2025-01-01 23:00:00")},
	}

	pressuresI = []domain.IHorizon{
		domain.PressureHorizon{Value: 748, Timestamp: toTimestamp("2025-01-01 00:00:00")},
		domain.PressureHorizon{Value: 748, Timestamp: toTimestamp("2025-01-01 01:00:00")},
		domain.PressureHorizon{Value: 747, Timestamp: toTimestamp("2025-01-01 02:00:00")},
		domain.PressureHorizon{Value: 747, Timestamp: toTimestamp("2025-01-01 03:00:00")},
		domain.PressureHorizon{Value: 746, Timestamp: toTimestamp("2025-01-01 04:00:00")},
		domain.PressureHorizon{Value: 746, Timestamp: toTimestamp("2025-01-01 05:00:00")},
		domain.PressureHorizon{Value: 745, Timestamp: toTimestamp("2025-01-01 06:00:00")},
		domain.PressureHorizon{Value: 745, Timestamp: toTimestamp("2025-01-01 07:00:00")},
		domain.PressureHorizon{Value: 744, Timestamp: toTimestamp("2025-01-01 08:00:00")},
		domain.PressureHorizon{Value: 744, Timestamp: toTimestamp("2025-01-01 09:00:00")},
		domain.PressureHorizon{Value: 743, Timestamp: toTimestamp("2025-01-01 10:00:00")},
		domain.PressureHorizon{Value: 743, Timestamp: toTimestamp("2025-01-01 11:00:00")},
		domain.PressureHorizon{Value: 742, Timestamp: toTimestamp("2025-01-01 12:00:00")},
		domain.PressureHorizon{Value: 742, Timestamp: toTimestamp("2025-01-01 13:00:00")},
		domain.PressureHorizon{Value: 743, Timestamp: toTimestamp("2025-01-01 14:00:00")},
		domain.PressureHorizon{Value: 743, Timestamp: toTimestamp("2025-01-01 15:00:00")},
		domain.PressureHorizon{Value: 744, Timestamp: toTimestamp("2025-01-01 16:00:00")},
		domain.PressureHorizon{Value: 744, Timestamp: toTimestamp("2025-01-01 17:00:00")},
		domain.PressureHorizon{Value: 745, Timestamp: toTimestamp("2025-01-01 18:00:00")},
		domain.PressureHorizon{Value: 745, Timestamp: toTimestamp("2025-01-01 19:00:00")},
		domain.PressureHorizon{Value: 746, Timestamp: toTimestamp("2025-01-01 20:00:00")},
		domain.PressureHorizon{Value: 746, Timestamp: toTimestamp("2025-01-01 21:00:00")},
		domain.PressureHorizon{Value: 747, Timestamp: toTimestamp("2025-01-01 22:00:00")},
		domain.PressureHorizon{Value: 748, Timestamp: toTimestamp("2025-01-01 23:00:00")},
	}

	rainsI = []domain.IHorizon{
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 00:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 01:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 02:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 03:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 04:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 05:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 06:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 07:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 08:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 09:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 10:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 11:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 12:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 13:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 14:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 15:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 16:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 17:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 18:00:00")},
		domain.RainFlagHorizon{Value: true, Timestamp: toTimestamp("2025-01-01 19:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 20:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 21:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 22:00:00")},
		domain.RainFlagHorizon{Value: false, Timestamp: toTimestamp("2025-01-01 23:00:00")},
	}
)

// TODO: uncomment
// func BenchmarkClosestHorizonInterface(b *testing.B) {
// 	for b.Loop() {
// 		_ = helper.ClosestAnyHorizon(tempsI, temperatureTarget)
// 		_ = helper.ClosestAnyHorizon(pressuresI, pressureTarget)
// 		_ = helper.ClosestAnyHorizon(rainsI, rainTarget)
// 	}
// }
