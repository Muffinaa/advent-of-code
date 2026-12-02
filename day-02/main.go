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

	// Part 1
	pos := 0
	part1 := 0

	for _, instruction := range program {
		target := strings.IndexRune(stations, instruction)
		distance := (target - pos + 6) % 6

		if distance == 0 {
			distance = 6
		}

		part1 += distance
		pos = target
	}

	// Part 2
	var counts [6]int

	for _, instruction := range program {
		target := strings.IndexRune(stations, instruction)
		counts[target]++
	}

	pos = 0
	part2 := 0

	for remaining := len(program); remaining > 0; remaining-- {
		bestTarget := -1
		bestDistance := -1

		for target := 0; target < 6; target++ {
			if counts[target] == 0 {
				continue
			}

			distance := (target - pos + 6) % 6
			if distance == 0 {
				distance = 6
			}

			if distance > bestDistance {
				bestDistance = distance
				bestTarget = target
			}
		}

		part2 += bestDistance
		pos = bestTarget
		counts[bestTarget]--
	}

	fmt.Printf("Part 1: %d\n", part1)
	fmt.Printf("Part 2: %d\n", part2)
}
