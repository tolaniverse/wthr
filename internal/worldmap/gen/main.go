//go:build ignore

// Command gen converts Natural Earth data (public domain,
// https://www.naturalearthdata.com) into the compact files worldmap embeds.
//
//	base=https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson
//	for f in ne_110m_coastline ne_50m_coastline ne_110m_admin_0_boundary_lines_land \
//	         ne_50m_admin_0_boundary_lines_land ne_50m_admin_0_countries; do
//	    curl -fsSLO $base/$f.geojson
//	done
//	go run gen/main.go ne_110m_coastline.geojson coast_110m.bin
//	go run gen/main.go ne_50m_coastline.geojson coast_50m.bin
//	go run gen/main.go ne_110m_admin_0_boundary_lines_land.geojson borders_110m.bin
//	go run gen/main.go ne_50m_admin_0_boundary_lines_land.geojson borders_50m.bin
//	go run gen/main.go -countries ne_50m_admin_0_countries.geojson countries_50m.bin
//
// Both formats are gzipped and store points as zigzag-varint deltas of
// lon×100 and lat×100 from the previous point (the first of each line or
// ring from 0,0); 0.01° is about 1 km.
//
// Lines: uvarint line count; per line a uvarint point count, then the points.
//
// Countries: uvarint country count; per country its name and ISO 3166-1
// alpha-2 code (each a uvarint length and bytes), a uvarint polygon count;
// per polygon a uvarint ring count (outer ring first, then holes); per ring
// a uvarint point count, then the points.
package main

import (
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
)

type feature struct {
	Properties map[string]any `json:"properties"`
	Geometry   struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	} `json:"geometry"`
}

type ring = [][2]float64

func main() {
	countries := flag.Bool("countries", false, "convert country polygons instead of lines")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run gen/main.go [-countries] in.geojson out.bin")
		os.Exit(2)
	}
	raw, err := os.ReadFile(flag.Arg(0))
	check(err)
	var g struct {
		Features []feature `json:"features"`
	}
	check(json.Unmarshal(raw, &g))

	var buf []byte
	var summary string
	if *countries {
		buf, summary = encodeCountries(g.Features)
	} else {
		buf, summary = encodeLines(g.Features)
	}

	out, err := os.Create(flag.Arg(1))
	check(err)
	zw, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	check(err)
	_, err = zw.Write(buf)
	check(err)
	check(zw.Close())
	check(out.Close())
	st, _ := os.Stat(flag.Arg(1))
	fmt.Printf("%s: %s, %d bytes\n", flag.Arg(1), summary, st.Size())
}

func encodeLines(features []feature) ([]byte, string) {
	var lines []ring
	for _, f := range features {
		switch f.Geometry.Type {
		case "LineString":
			var l ring
			check(json.Unmarshal(f.Geometry.Coordinates, &l))
			lines = append(lines, l)
		case "MultiLineString":
			var ml []ring
			check(json.Unmarshal(f.Geometry.Coordinates, &ml))
			lines = append(lines, ml...)
		}
	}
	buf := binary.AppendUvarint(nil, uint64(len(lines)))
	points := 0
	for _, l := range lines {
		buf = appendRing(buf, l)
		points += len(l)
	}
	return buf, fmt.Sprintf("%d lines, %d points", len(lines), points)
}

func encodeCountries(features []feature) ([]byte, string) {
	buf := binary.AppendUvarint(nil, uint64(len(features)))
	points := 0
	for _, f := range features {
		name, _ := f.Properties["NAME"].(string)
		iso, _ := f.Properties["ISO_A2_EH"].(string)
		if iso == "-99" {
			iso = ""
		}
		buf = appendString(buf, name)
		buf = appendString(buf, iso)

		var polygons [][]ring
		switch f.Geometry.Type {
		case "Polygon":
			var p []ring
			check(json.Unmarshal(f.Geometry.Coordinates, &p))
			polygons = [][]ring{p}
		case "MultiPolygon":
			check(json.Unmarshal(f.Geometry.Coordinates, &polygons))
		}
		buf = binary.AppendUvarint(buf, uint64(len(polygons)))
		for _, p := range polygons {
			buf = binary.AppendUvarint(buf, uint64(len(p)))
			for _, r := range p {
				buf = appendRing(buf, r)
				points += len(r)
			}
		}
	}
	return buf, fmt.Sprintf("%d countries, %d points", len(features), points)
}

func appendRing(buf []byte, r ring) []byte {
	buf = binary.AppendUvarint(buf, uint64(len(r)))
	var plon, plat int64
	for _, p := range r {
		lon, lat := int64(math.Round(p[0]*100)), int64(math.Round(p[1]*100))
		buf = binary.AppendVarint(buf, lon-plon)
		buf = binary.AppendVarint(buf, lat-plat)
		plon, plat = lon, lat
	}
	return buf
}

func appendString(buf []byte, s string) []byte {
	buf = binary.AppendUvarint(buf, uint64(len(s)))
	return append(buf, s...)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
