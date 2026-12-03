package geohash

import (
	"math"
	"testing"
)

func TestEncode(t *testing.T) {
	for _, tt := range []struct {
		lat, lon  float64
		precision int
		want      string
	}{
		{57.64911, 10.40744, 5, "u4pru"},
		{57.64911, 10.40744, 6, "u4pruy"},
		{57.64911, 10.40744, 7, "u4pruyd"},
		{90, 180, 7, "zzzzzzz"},
		{-90, -180, 7, "0000000"},
		{0, 0, 4, ""},
		{0, 0, 8, ""},
		{91, 0, 5, ""},
		{0, math.NaN(), 5, ""},
	} {
		if got := Encode(tt.lat, tt.lon, tt.precision); got != tt.want {
			t.Errorf("Encode(%g, %g, %d) = %q, want %q", tt.lat, tt.lon, tt.precision, got, tt.want)
		}
	}
}

func TestMatches(t *testing.T) {
	for _, tt := range []struct {
		prefix string
		want   bool
	}{
		{"", false},
		{"u4pru", true},
		{"u4pruyd", true},
		{"u4pruyf", false},
		{"U4PRU", false},
		{"u4pr", false},
	} {
		if got := Matches(57.64911, 10.40744, tt.prefix); got != tt.want {
			t.Errorf("Matches with prefix %q = %t, want %t", tt.prefix, got, tt.want)
		}
	}
}
