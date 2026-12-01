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

func part1and2(frequencies map[int]int) (int, int) {
	var ids []ID
	for value, count := range frequencies {
		ids = append(ids, ID{Value: value, Count: count})
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i].Count > ids[j].Count
	})

	part1 := 1
	for i := 0; i < 3; i++ {
		part1 *= ids[i].Value
	}

	part2 := 1
	last := len(ids) - 1
	for i := 0; i < 3; i++ {
		part2 *= ids[last-i].Value
	}

	return part1, part2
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
	part1, part2 := part1and2(frequencies)
	fmt.Println("Part1:", part1)
	fmt.Println("Part2:", part2)
}
