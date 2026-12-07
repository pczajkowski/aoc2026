package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type ClueType int

const (
	From ClueType = iota
	Between
)

type Clue struct {
	name  string
	kind  ClueType
	x     int
	y     int
	aName string
	bName string
}

type Point struct {
	name  string
	x     int
	y     int
	found bool
	clues []Clue
}

const (
	IsAt       = " is at "
	BetweenStr = " is between "
	Shovel     = "SHOVEL"
)

func GetPointIsAt(line string) Point {
	parts := strings.Split(line, IsAt)
	if len(parts) != 2 {
		log.Fatal("Bad line:", line)
	}

	point := Point{name: parts[0], found: true}
	coords := strings.Split(parts[1], ",")
	if len(coords) != 2 {
		log.Fatal("Bad line:", line)
	}

	x, err := strconv.Atoi(coords[0])
	if err != nil {
		log.Fatal(err)
	}
	point.x = x

	y, err := strconv.Atoi(coords[1])
	if err != nil {
		log.Fatal(err)
	}
	point.y = y

	return point
}

func GetClueBetween(line string) Clue {
	parts := strings.Split(line, BetweenStr)
	if len(parts) != 2 {
		log.Fatal("Bad line:", line)
	}

	clue := Clue{name: parts[0], kind: Between}
	names := strings.Split(parts[1], " and ")
	if len(names) != 2 {
		log.Fatal("Bad line:", line)
	}

	clue.aName = names[0]
	clue.bName = names[1]

	return clue
}

func GetClueFrom(line string) Clue {
	parts := strings.Split(line, " is ")
	if len(parts) != 2 {
		log.Fatal("Bad line:", line)
	}

	clue := Clue{name: parts[0], kind: From}
	nameAndCoords := strings.Split(parts[1], " from ")
	if len(nameAndCoords) != 2 {
		log.Fatal("Bad line:", line)
	}

	coords := strings.Split(nameAndCoords[0], ",")
	if len(coords) != 2 {
		log.Fatal("Bad line:", line)
	}

	x, err := strconv.Atoi(coords[0])
	if err != nil {
		log.Fatal(err)
	}
	clue.x = x

	y, err := strconv.Atoi(coords[1])
	if err != nil {
		log.Fatal(err)
	}
	clue.y = y

	clue.aName = nameAndCoords[1]

	return clue
}

func readInput(file *os.File) map[string]Point {
	scanner := bufio.NewScanner(file)
	points := make(map[string]Point)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		if strings.Contains(line, IsAt) {
			point := GetPointIsAt(line)
			points[point.name] = point
		} else if strings.Contains(line, BetweenStr) {
			clue := GetClueBetween(line)
			point, ok := points[clue.name]
			if !ok {
				point = Point{name: clue.name}
			}

			point.clues = append(point.clues, clue)
			points[point.name] = point
		} else {
			clue := GetClueFrom(line)
			point, ok := points[clue.name]
			if !ok {
				point = Point{name: clue.name}
			}

			point.clues = append(point.clues, clue)
			points[point.name] = point
		}
	}

	return points
}

func solveClues(point Point, points map[string]Point) *Point {
	for _, clue := range point.clues {
		switch clue.kind {
		case From:
			aPoint := findPoint(clue.aName, points)
			if aPoint == nil {
				continue
			}

			if !aPoint.found {
				aPoint = solveClues(*aPoint, points)
			}

			if aPoint.found {
				point.x = aPoint.x + clue.x
				point.y = aPoint.y + clue.y
				point.found = true
				return &point
			}
		case Between:
			aPoint := findPoint(clue.aName, points)
			bPoint := findPoint(clue.bName, points)
			if aPoint == nil || bPoint == nil {
				fmt.Println(aPoint, bPoint)
				continue
			}

			if !aPoint.found {
				aPoint = solveClues(*aPoint, points)
			}

			if !bPoint.found {
				bPoint = solveClues(*bPoint, points)
			}

			if aPoint.found && bPoint.found {
				point.x = (aPoint.x + bPoint.x) / 2
				point.y = (aPoint.y + bPoint.y) / 2
				point.found = true
				return &point
			}
		}
	}

	fmt.Println(point)
	return nil
}

func findPoint(name string, points map[string]Point) *Point {
	point, ok := points[name]
	if !ok {
		return nil
	}

	return &point
}

func part1(points map[string]Point) string {
	shovelPoint, ok := points[Shovel]
	if !ok {
		log.Fatal("No SHOVEL point found!")
	}

	if !shovelPoint.found {
		solvedPoint := solveClues(shovelPoint, points)
		if solvedPoint == nil || !solvedPoint.found {
			return "Not found!"
		}

		return fmt.Sprintf("%d,%d", solvedPoint.x, solvedPoint.y)
	}

	return "Not found!"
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

	points := readInput(file)
	fmt.Println("Part 1:", part1(points))
}
