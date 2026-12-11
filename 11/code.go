package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	Accumulator       = "acc"
	InstructionPrefix = "acc = "
	Addition          = " + "
	Subtraction       = " - "
)

type Condition struct {
	operator byte
	value    int
}

type Instruction struct {
	operation byte
	argument  int
	condition *Condition
}

func readInput(file *os.File) []Instruction {
	scanner := bufio.NewScanner(file)
	var instructions []Instruction

	conditionRegex := regexp.MustCompile(` if.*`)
	valueRegex := regexp.MustCompile(`\d+$`)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		var condition *Condition
		conditionString := conditionRegex.FindString(line)
		if conditionString != "" {
			conditionRegex.ReplaceAllString(line, "")

			valueString := valueRegex.FindString(conditionString)
			conditionValue, err := strconv.Atoi(valueString)
			if err != nil {
				log.Fatalf("Failed to convert %s to int!\n", valueString)
			}

			if strings.Contains(conditionString, "<") {
				condition = &Condition{
					operator: '<',
					value:    conditionValue,
				}
			} else {
				condition = &Condition{
					operator: '>',
					value:    conditionValue,
				}
			}

			fmt.Println(condition)
		}
	}

	return instructions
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

	instructions := readInput(file)
	fmt.Println(instructions)
}
