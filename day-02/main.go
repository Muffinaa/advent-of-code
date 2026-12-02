package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	program := strings.Join(strings.Fields(string(data)), "")
	stations := "roygbv"
	pos := 0
	totalDistance := 0

	for _, instruction := range program {
		target := strings.IndexRune(stations, instruction)
		distance := (target - pos + 6) % 6

		if distance == 0 {
			distance = 6
		}

		totalDistance += distance
		pos = target
	}

	fmt.Printf("Result: %d\n", totalDistance)
}
