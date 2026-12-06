package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Node struct {
	main  int
	edges []int
}

func readInput(file *os.File) map[int][]int {
	scanner := bufio.NewScanner(file)
	connections := make(map[int][]int)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		parts := strings.Split(line, "-")
		if len(parts) != 2 {
			log.Fatal("Bad line:", line)
		}

		main, err := strconv.Atoi(parts[0])
		if err != nil {
			log.Fatal(err)
		}

		nodes := strings.Split(parts[1], ",")
		for _, node := range nodes {
			i, err := strconv.Atoi(node)
			if err != nil {
				log.Fatal(err)
			}

			connections[main] = append(connections[main], i)
			connections[i] = append(connections[i], main)
		}
	}

	return connections
}

func splitNodes(connections map[int][]int) [][]Node {
	nodes := make([][]Node, 3)

	for main, edges := range connections {
		switch len(edges) {
		case 2:
			nodes[0] = append(nodes[0], Node{main: main, edges: edges})
		case 3:
			nodes[1] = append(nodes[1], Node{main: main, edges: edges})
		case 4:
			nodes[2] = append(nodes[2], Node{main: main, edges: edges})
		}
	}

	return nodes
}

func findPath(prev, next int, connections map[int][]int) []int {
	path := []int{prev, next}
	checked := make(map[int]bool)
	checked[prev] = true
	checked[next] = true

	for {
		var end bool

		for _, edge := range connections[next] {
			if checked[edge] {
				continue
			} else if len(connections[edge]) == 4 {
				continue
			} else if len(connections[edge]) == 2 {
				path = append(path, edge)
				end = true
				break
			}

			prev = next
			next = edge
			path = append(path, next)
			checked[next] = true
		}

		if end {
			break
		}
	}

	return path
}

func findPathsFromCorners(corners []Node, connections map[int][]int) map[int][][]int {
	paths := make(map[int][][]int)

	for _, corner := range corners {
		for _, edge := range corner.edges {
			paths[corner.main] = append(paths[corner.main], findPath(corner.main, edge, connections))
		}
	}

	return paths
}

func shareCorners(corners1, corners2 []int) bool {
	for _, corner1 := range corners1 {
		for _, corner2 := range corners2 {
			if corner1 == corner2 {
				return true
			}
		}
	}

	return false
}

type Point struct {
	state  int
	parent *Point
	cost   int
}

func (this *Point) Path() []int {
	path := []int{this.state}
	current := this

	for {
		if current.parent == nil {
			break
		}

		current = current.parent
		path = append(path, current.state)
	}

	return path
}

func findPathTo(start, end Point, connections map[int][]int, maxCost int) *Point {
	frontier := []*Point{&start}
	explored := make(map[int]int)

	for {
		if len(frontier) == 0 {
			break
		}

		last := len(frontier) - 1
		current := frontier[last]
		frontier = frontier[:last]

		if current.state == end.state {
			return current
		}

		successors := connections[current.state]
		for i := range successors {
			exploredCost, exists := explored[successors[i]]
			if exists && exploredCost <= current.cost+1 {
				continue
			}

			if len(connections[successors[i]]) == 3 && successors[i] != end.state {
				continue
			}

			if current.cost+1 > maxCost {
				continue
			}

			explored[successors[i]] = current.cost + 1
			frontier = append(frontier, &Point{state: successors[i], parent: current, cost: current.cost + 1})
		}
	}

	return nil
}

func part1(nodes [][]Node, connections map[int][]int) int {
	pathsFromCorners := findPathsFromCorners(nodes[0], connections)
	middles := make(map[int][]int)

	var maxPathLength int
	for _, cornerPaths := range pathsFromCorners {
		for _, path := range cornerPaths {
			maxPathLength = len(path)
			middle := len(path) / 2
			middles[path[middle]] = append(middles[path[middle]], []int{path[0], path[len(path)-1]}...)
		}
	}

	firstMiddle := -1
	var secondMiddle int
	for middle, corners := range middles {
		if firstMiddle == -1 {
			firstMiddle = middle
			continue
		}

		if !shareCorners(middles[firstMiddle], corners) {
			secondMiddle = middle
			break
		}
	}

	finalPoint := findPathTo(Point{state: firstMiddle, cost: 1}, Point{state: secondMiddle}, connections, maxPathLength)

	path := finalPoint.Path()
	return path[len(path)/2]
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

	connections := readInput(file)
	nodes := splitNodes(connections)
	fmt.Println("Part1:", part1(nodes, connections))
}
