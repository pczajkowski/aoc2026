package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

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
	fmt.Println(connections)
}
