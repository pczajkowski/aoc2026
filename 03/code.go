package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func readInput(file *os.File) ([][]int, []string) {
	scanner := bufio.NewScanner(file)
	var trees [][]int
	var maze []string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		maze = append(maze, line)
		trees = append(trees, []int{})
		for i, char := range line {
			if char == '#' {
				trees[len(trees)-1] = append(trees[len(trees)-1], i)
			}
		}
	}

	return trees, maze
}

func hasTrees(tree, nextTree int, row []int) bool {
	var found1, found2 bool
	for _, t := range row {
		if t == tree {
			found1 = true
		}
		if t == nextTree {
			found2 = true
		}
	}

	return found1 && found2
}

func part1(trees [][]int, maze []string) int {
	var squares int
	maxX := len(maze[0]) - 2
	maxY := len(maze) - 2
	edgeY := maxY + 1

	for row := range trees {
		if row > maxY {
			break
		}

		for col, tree := range trees[row] {
			if tree > maxX {
				break
			}

			for j := col + 1; j < len(trees[row]); j++ {
				nextTree := trees[row][j]
				bottomRow := row + nextTree - tree
				if bottomRow > edgeY {
					break
				}

				if hasTrees(tree, nextTree, trees[bottomRow]) {
					squares++
				}
			}
		}
	}

	return squares
}

func part2(trees [][]int, maze []string) int {
	var squares int
	maxX := len(maze[0]) - 2
	maxY := len(maze) - 2
	edgeY := maxY + 1

	for row := range trees {
		if row > maxY {
			break
		}

		for _, tree := range trees[row] {
			if tree > maxX {
				break
			}

			for y := row; y <= maxY; y++ {
				for _, nextTree := range trees[y] {
					if nextTree <= tree {
						continue
					}

					dx := nextTree - tree
					dy := y - row

					bottomLeftRow := row + dx
					if bottomLeftRow > edgeY {
						continue
					}

					bottomLeftCol := tree - dy
					if bottomLeftCol < 0 || maze[bottomLeftRow][bottomLeftCol] != '#' {
						continue
					}

					bottomRightRow := y + dx
					if bottomRightRow > edgeY {
						continue
					}

					bottomRightCol := nextTree - dy
					if bottomRightCol < 0 || maze[bottomRightRow][bottomRightCol] != '#' {
						continue
					}

					squares++
				}
			}

		}
	}

	return squares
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

	trees, maze := readInput(file)
	fmt.Println("Part1:", part1(trees, maze))
	fmt.Println("Part2:", part2(trees, maze))
}
