package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("example.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var arr []int
	i := 0
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		arr = append(arr, num)
		if err != nil {
			panic(err)
		}
		i++
	}

	sort.Ints(arr)

	var numbers [1000]int
	curr := arr[0]
	for i := 0; i < len(arr); i++ {
		if curr == arr[i] {
			numbers[curr]++
			continue
		}
		curr = arr[i]
		numbers[curr]++
	}

	result := 0
	for range 3 {
		freq_value := numbers[0]
		freq_index := 0

		for i := 0; i < len(numbers); i++ {
			if numbers[i] < freq_value {
				continue
			}
			freq_value = numbers[i]
			freq_index = i
		}
		if result == 0 {
			result = freq_index
		} else {
			result *= freq_index
		}
		fmt.Printf("numbers[%d] = %d\n", freq_index, freq_value)
		numbers[freq_index] = 0
	}

	fmt.Printf("Result: %d\n", result)
}
