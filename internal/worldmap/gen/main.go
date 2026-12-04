//go:build ignore

// Command gen converts Natural Earth coastlines (public domain,
// https://www.naturalearthdata.com) into the compact files worldmap embeds.
//
//	base=https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson
//	curl -fsSLO $base/ne_110m_coastline.geojson
//	curl -fsSLO $base/ne_50m_coastline.geojson
//	go run gen/main.go ne_110m_coastline.geojson coast_110m.bin
//	go run gen/main.go ne_50m_coastline.geojson coast_50m.bin
//
// Format, gzipped: uvarint line count; per line a uvarint point count, then
// for each point the zigzag-varint deltas of lon×100 and lat×100 from the
// previous point (the first from 0,0). 0.01° is about 1 km.
package main

import (
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type geojson struct {
	Features []struct {
		Geometry struct {
			Type        string          `json:"type"`
			Coordinates json.RawMessage `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run gen/main.go in.geojson out.bin")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	check(err)
	var g geojson
	check(json.Unmarshal(raw, &g))

	var lines [][][2]float64
	for _, f := range g.Features {
		switch f.Geometry.Type {
		case "LineString":
			var l [][2]float64
			check(json.Unmarshal(f.Geometry.Coordinates, &l))
			lines = append(lines, l)
		case "MultiLineString":
			var ml [][][2]float64
			check(json.Unmarshal(f.Geometry.Coordinates, &ml))
			lines = append(lines, ml...)
		}
	}

	var buf []byte
	buf = binary.AppendUvarint(buf, uint64(len(lines)))
	points := 0
	for _, l := range lines {
		buf = binary.AppendUvarint(buf, uint64(len(l)))
		var plon, plat int64
		for _, p := range l {
			lon, lat := int64(math.Round(p[0]*100)), int64(math.Round(p[1]*100))
			buf = binary.AppendVarint(buf, lon-plon)
			buf = binary.AppendVarint(buf, lat-plat)
			plon, plat = lon, lat
			points++
		}
	}

	out, err := os.Create(os.Args[2])
	check(err)
	zw, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	check(err)
	_, err = zw.Write(buf)
	check(err)
	check(zw.Close())
	check(out.Close())
	st, _ := os.Stat(os.Args[2])
	fmt.Printf("%s: %d lines, %d points, %d bytes\n", os.Args[2], len(lines), points, st.Size())
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
