package main

import (
	"bytes"
	"fmt"
	"go/format"
	"log"
	"os"

	"weather-tools/station"
)

func main() {
	var buf bytes.Buffer

	fmt.Fprintln(&buf, "// Code generated; DO NOT EDIT.")
	fmt.Fprintln(&buf, "package station")

	generate(&buf, "WeatherStation", station.WeatherStation{})
	generate(&buf, "MarineStation", station.MarineStation{})

	src, err := format.Source(buf.Bytes())
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile("uuid_generated.go", src, 0644); err != nil {
		log.Fatal(err)
	}
}

func generate(buf *bytes.Buffer, name string, model any) {
	// TODO: implement
}
