package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Point struct {
	x    int
	y    int
	cost int
}

type Region struct {
	maze     [][]byte
	robots   []Point
	shelters []Point
}

func readInput(file *os.File) []Region {
	scanner := bufio.NewScanner(file)
	var regions []Region
	var currentRegion Region

	var y int

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			regions = append(regions, currentRegion)
			currentRegion = Region{}
			y = 0
			continue
		}

		for x, char := range line {
			if char == '@' {
				currentRegion.robots = append(currentRegion.robots, Point{x: x, y: y})
			} else if char == 'S' {
				currentRegion.shelters = append(currentRegion.shelters, Point{x: x, y: y})
			}
		}

		currentRegion.maze = append(currentRegion.maze, []byte(line))
		y++
	}

	regions = append(regions, currentRegion)
	return regions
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

	regions := readInput(file)

	fmt.Println(regions)
}
