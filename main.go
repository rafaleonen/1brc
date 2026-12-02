package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Measruement struct {
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Sum   float64 `json:"sum"`
	Count int64   `json:"count"`
}

func main() {
	start := time.Now()
	measurements, err := os.Open("measurements.txt")

	if err != nil {
		panic(err)
	}

	defer measurements.Close()

	data := make(map[string]Measruement)
	scanner := bufio.NewScanner(measurements)

	for scanner.Scan() {
		rawData := scanner.Text()

		semicolon := strings.Index(rawData, ";")

		location := rawData[:semicolon]
		rawTemp := rawData[semicolon+1:]

		temp, err := strconv.ParseFloat(rawTemp, 64)

		if err != nil {
			panic(err)
		}

		measurement, ok := data[location]

		if !ok {
			measurement = Measruement{
				Min:   temp,
				Max:   temp,
				Sum:   temp,
				Count: 1,
			}
		} else {
			measurement.Min = min(measurement.Min, temp)
			measurement.Max = max(measurement.Max, temp)
			measurement.Sum += temp
			measurement.Count++
		}

		data[location] = measurement
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	locations := make([]string, 0, len(data))

	for name := range data {
		locations = append(locations, name)
	}

	sort.Strings(locations)

	fmt.Printf("{ ")
	for _, name := range locations {
		measurement := data[name]

		fmt.Printf(
			"%s=%.1f/%.1f/%.1f, ",
			name,
			measurement.Min,
			measurement.Sum/float64(measurement.Count),
			measurement.Max,
		)
	}
	fmt.Printf("}\n")

	fmt.Println(time.Since(start))
}
