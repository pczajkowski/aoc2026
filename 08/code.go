package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Password struct {
	seed   string
	start  int
	length int
}

func readInput(file *os.File) Password {
	scanner := bufio.NewScanner(file)
	var password Password

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		if strings.HasPrefix(line, "Seed: ") {
			_, err := fmt.Sscanf(line, "Seed: %s", &password.seed)
			if err != nil {
				log.Fatal("Error reading seed:", err)
			}
		} else if strings.HasPrefix(line, "Password start: ") {
			_, err := fmt.Sscanf(line, "Password start: %d", &password.start)
			if err != nil {
				log.Fatal("Error reading password start:", err)
			}
		} else if strings.HasPrefix(line, "Password length: ") {
			_, err := fmt.Sscanf(line, "Password length: %d", &password.length)
			if err != nil {
				log.Fatal("Error reading password length:", err)
			}
		}
	}

	return password
}

func parts(password Password, modifier int) string {
	password.start += modifier
	need := password.start + password.length
	phrase := []byte(password.seed)
	var index, correction int
	have := len(phrase)

	for have < need {
		for i := index; i >= 0; i-- {
			phrase = append(phrase, phrase[i])
		}

		index++
		correction++
		have += index
		phrase = phrase[1:]
	}

	return string(phrase[password.start-1-correction : password.start+password.length-1-correction])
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

	password := readInput(file)
	fmt.Println("Part1:", parts(password, 0))
	//fmt.Println("Part2:", parts(password, 100000000000000))
}
