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

func part1(nodes [][]Node, connections map[int][]int) int {
	pathsFromCorners := findPathsFromCorners(nodes[0], connections)
	middles := make(map[int]bool)

	for _, cornerPaths := range pathsFromCorners {
		for _, path := range cornerPaths {
			middle := len(path) / 2
			middles[path[middle]] = true
		}
	}

	fmt.Println(middles)

	return 0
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
	part1(nodes, connections)
}
