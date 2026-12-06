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
	fmt.Println(nodes)
}
