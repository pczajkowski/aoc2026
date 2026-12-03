package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func readInput(file *os.File) [][]int {
	scanner := bufio.NewScanner(file)
	var trees [][]int

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		trees = append(trees, []int{})
		for i, char := range line {
			if char == '#' {
				trees[len(trees)-1] = append(trees[len(trees)-1], i)
			}
		}
	}

	return trees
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

	trees := readInput(file)
	fmt.Println(trees)
}
