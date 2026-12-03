package geohash

import "strings"

const (
	alphabet     = "0123456789bcdefghjkmnpqrstuvwxyz"
	minPrecision = 5
	maxPrecision = 7
)

// ValidPrefix reports whether prefix is a lowercase geohash of 5–7 characters.
func ValidPrefix(prefix string) bool {
	if len(prefix) < minPrecision || len(prefix) > maxPrecision {
		return false
	}
	for i := range len(prefix) {
		if strings.IndexByte(alphabet, prefix[i]) < 0 {
			return false
		}
	}
	return true
}

// Matches reports whether the coordinates fall in the geohash cell.
func Matches(lat, lon float64, prefix string) bool {
	return prefix != "" && Encode(lat, lon, len(prefix)) == prefix
}

// Encode returns a geohash of 5–7 characters for latitude and longitude in degrees.
// It returns an empty string for invalid coordinates or precision.
//
// Approximate cell width × height at the equator: 5 chars ≈ 4.9 × 4.9 km,
// 6 chars ≈ 1.2 × 0.61 km, 7 chars ≈ 0.15 × 0.15 km.
func Encode(lat, lon float64, precision int) string {
	if precision < minPrecision || precision > maxPrecision ||
		!(lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180) {
		return ""
	}

	var code [maxPrecision]byte
	latMin, latMax := -90.0, 90.0
	lonMin, lonMax := -180.0, 180.0
	longitudeBit := true
	for i := range precision {
		value := 0
		for range 5 {
			value <<= 1
			if longitudeBit {
				mid := (lonMin + lonMax) / 2
				if lon >= mid {
					value |= 1
					lonMin = mid
				} else {
					lonMax = mid
				}
			} else {
				mid := (latMin + latMax) / 2
				if lat >= mid {
					value |= 1
					latMin = mid
				} else {
					latMax = mid
				}
			}
			longitudeBit = !longitudeBit
		}
		code[i] = alphabet[value]
	}
	return string(code[:precision])
}
