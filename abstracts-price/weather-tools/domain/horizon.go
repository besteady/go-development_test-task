package domain

type (
	TempCelsius  = float32 // e.g., 22 °C
	PressureMMHg = int     // e.g., 755 mmHg
	RainFlag     = bool

	TempHorizon struct {
		Value     TempCelsius
		Timestamp uint
	}

	PressureHorizon struct {
		Value     PressureMMHg
		Timestamp uint
	}

	RainFlagHorizon struct {
		Value     RainFlag
		Timestamp uint
	}

	IHorizon interface {
		GetTimestamp() uint
	}

	Horizon[T any] struct {
		Value     T
		Timestamp uint
	}
)

func (h TempHorizon) GetTimestamp() uint {
	return h.Timestamp
}

func (h PressureHorizon) GetTimestamp() uint {
	return h.Timestamp
}

func (h RainFlagHorizon) GetTimestamp() uint {
	return h.Timestamp
}
