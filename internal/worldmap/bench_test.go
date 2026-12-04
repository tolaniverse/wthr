package worldmap

import "testing"

// CountryAt runs on every mouse move over the map.
func BenchmarkCountryAt(b *testing.B) {
	pts := []Point{{9.06, 7.49}, {55, 60}, {0, -140}, {-26.2, 28}, {39, -95}}
	Countries()
	b.ResetTimer()
	for i := range b.N {
		CountryAt(pts[i%len(pts)])
	}
}
