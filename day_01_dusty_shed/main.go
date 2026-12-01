package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"sort"
	"strconv"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func mult(values []int) int {
	r := 1
	for _, value := range values {
		r *= value
	}
	return r
}

func main() {

	dir, err := os.Getwd()
	check(err)

	println(dir)

	file, err := os.Open(dir + "/day_01_dusty_shed/puzzle_input.txt")

	check(err)
	defer file.Close()

	result := make(map[int]int)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		number, err := strconv.Atoi(line)

		check(err)

		result[number]++
	}

	// Extract all values and sort these
	values := make([]int, 0, len(result))
	for _, value := range result {
		values = append(values, value)
	}

	sort.Sort(sort.Reverse(sort.IntSlice(values)))

	original := make(map[int]int)
	maps.Copy(original, result)

	// get the 3 most often appear ids
	top3Ids := make([]int, 0, 3)

	for _, value := range values {
		for k, v := range result {
			if v == value {
				top3Ids = append(top3Ids, k)
				delete(result, k)
				break
			}
		}
		if len(top3Ids) == 3 {
			break
		}
	}

	fmt.Printf("Top 3 Multiply: %d\n", mult(top3Ids))

	// Part 2
	least3 := make([]int, 0, 3)

	for i := len(values) - 1; i >= 0; i-- {
		value := values[i]
		for k, v := range original {
			if v == value {
				least3 = append(least3, k)
				delete(original, k)
				break
			}
		}
		if len(least3) == 3 {
			break
		}
	}

	fmt.Printf("Least 3 Multiply: %d\n", mult(least3))
}
