package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func readInput(file *os.File) map[int]int {
	scanner := bufio.NewScanner(file)
	frequencies := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		i, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		frequencies[i]++
	}

	return frequencies
}

type ID struct {
	Value int
	Count int
}

func part1(frequencies map[int]int) int {
	var ids []ID
	for value, count := range frequencies {
		ids = append(ids, ID{Value: value, Count: count})
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i].Count > ids[j].Count
	})

	result := 1
	for i := 0; i < 3; i++ {
		result *= ids[i].Value
	}

	return result
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("You need to specify a file!")
	}

	filePath := os.Args[1]
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("Failed to open %s!\n", filePath)
	}

	frequencies := readInput(file)
	fmt.Println("Part1:", part1(frequencies))
}
