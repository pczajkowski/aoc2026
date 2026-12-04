package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func readInput(file *os.File) []string {
	scanner := bufio.NewScanner(file)
	var lines []string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		lines = append(lines, line)
	}

	return lines
}

func shortestPattern(s string) int {
	for size := 1; size <= len(s); size++ {
		pattern := make([]rune, size)
		good := true

		for i, char := range s {
			if char == '?' {
				continue
			}

			index := i % size
			if pattern[index] != 0 && pattern[index] != char {
				good = false
				break
			}

			pattern[index] = char
		}

		if good {
			return size
		}

	}

	return -1
}

func part1(lines []string) int {
	var total int

	for _, line := range lines {
		total += shortestPattern(line)
	}

	return total
}

func part2(lines []string) int {
	bigOne := strings.Join(lines, "")

	return shortestPattern(bigOne)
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

	defer file.Close()

	lines := readInput(file)
	fmt.Println("Part1:", part1(lines))
	fmt.Println("Part2:", part2(lines))
}
