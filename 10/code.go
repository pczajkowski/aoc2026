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

func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.x, p.y)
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

var directions []Point = []Point{
	Point{x: 0, y: 1},  // Down
	Point{x: 1, y: 0},  // Right
	Point{x: -1, y: 0}, // Left
	Point{x: 0, y: -1}, // Up
}

func getSuccessors(p Point, maze [][]byte) []Point {
	var successors []Point

	for _, dir := range directions {
		newX := p.x + dir.x
		newY := p.y + dir.y

		if newY >= 0 && newY < len(maze) && newX >= 0 && newX < len(maze[newY]) {
			if maze[newY][newX] != '#' {
				successors = append(successors, Point{x: newX, y: newY, cost: p.cost + 1})
			}
		}
	}

	return successors
}

func solveMaze(start Point, maze [][]byte) *Point {
	frontier := []Point{start}
	explored := make(map[string]int)

	for {
		if len(frontier) == 0 {
			break
		}

		current := frontier[0]
		frontier = frontier[1:]

		if maze[current.y][current.x] == 'S' {
			return &current
		}

		successors := getSuccessors(current, maze)
		for i := range successors {
			prevCost, exists := explored[successors[i].String()]
			if exists && prevCost < successors[i].cost {
				continue
			}

			explored[successors[i].String()] = successors[i].cost
			frontier = append(frontier, successors[i])
		}
	}

	return nil
}

func part1(regions []Region) int {
	totalCost := 1

	for i, region := range regions {
		var totalCostForRegion int
		for _, robot := range region.robots {
			result := solveMaze(robot, region.maze)
			if result == nil {
				log.Fatalf("No path found for robot at %s in region %d!\n", robot.String(), i)
			}

			totalCostForRegion += result.cost
		}

		totalCost *= totalCostForRegion
	}

	return totalCost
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
	fmt.Println("Part1:", part1(regions))
}
