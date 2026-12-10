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
				points[point.name] = point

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
				points[point.name] = point

				return &point
			}
		}
	}

	return nil
}

func findPointInClues(name string, points map[string]Point) *Point {
	for _, point := range points {
		for _, clue := range point.clues {
			switch clue.kind {
			case From:
				if clue.aName != name {
					continue
				}

				mainPoint := &point
				if !mainPoint.found {
					mainPoint = solveClues(*mainPoint, points)
					if mainPoint != nil && mainPoint.found {
						points[mainPoint.name] = *mainPoint
					} else {
						continue
					}
				}

				newPoint := Point{
					name:  name,
					x:     mainPoint.x - clue.x,
					y:     mainPoint.y - clue.y,
					found: true,
				}

				points[newPoint.name] = newPoint
				return &newPoint
			case Between:
				if clue.aName != name && clue.bName != name {
					continue
				}

				mainPoint := &point
				if !mainPoint.found {
					mainPoint = solveClues(*mainPoint, points)
					if mainPoint != nil && mainPoint.found {
						points[mainPoint.name] = *mainPoint
					} else {
						continue
					}
				}

				if clue.aName == name {
					bPoint := findPoint(clue.bName, points)
					if bPoint == nil {
						continue
					}

					if !bPoint.found {
						bPoint = solveClues(*bPoint, points)
						if bPoint != nil && bPoint.found {
							points[bPoint.name] = *bPoint
						} else {
							continue
						}
					}

					newPoint := Point{
						name:  name,
						x:     2*mainPoint.x - bPoint.x,
						y:     2*mainPoint.y - bPoint.y,
						found: true,
					}

					points[newPoint.name] = newPoint
					return &newPoint
				} else {
					aPoint := findPoint(clue.aName, points)
					if aPoint == nil {
						continue
					}

					if !aPoint.found {
						aPoint = solveClues(*aPoint, points)
						if aPoint != nil && aPoint.found {
							points[aPoint.name] = *aPoint
						} else {
							continue
						}
					}

					newPoint := Point{
						name:  name,
						x:     2*mainPoint.x - aPoint.x,
						y:     2*mainPoint.y - aPoint.y,
						found: true,
					}

					points[newPoint.name] = newPoint
					return &newPoint
				}
			}
		}
	}

	return nil
}

func findPoint(name string, points map[string]Point) *Point {
	point, ok := points[name]
	if !ok {
		pointPtr := findPointInClues(name, points)
		if pointPtr != nil {
			fmt.Println(pointPtr)
			return pointPtr
		}

		return nil
	}

	return &point
}

func parts(name string, points map[string]Point) string {
	point, ok := points[name]
	if !ok {
		log.Fatal(name, " not found!")
	}

	if point.found {
		return fmt.Sprintf("%d,%d", point.x, point.y)
	}

	solvedPoint := solveClues(point, points)
	if solvedPoint != nil && solvedPoint.found {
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
	fmt.Println("Part 1:", parts(Shovel, points))
	// fmt.Println("Part 2:", parts("X", points))
}
