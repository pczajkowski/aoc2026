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
			line = conditionRegex.ReplaceAllString(line, "")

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
		}

		line = strings.TrimPrefix(line, InstructionPrefix)
		var operation byte
		var argument int
		var errInt error
		var parts []string

		if strings.Contains(line, Addition) {
			parts = strings.Split(line, Addition)
			operation = '+'
		} else {
			parts = strings.Split(line, Subtraction)
			operation = '-'
		}

		if parts[0] == Accumulator {
			argument, errInt = strconv.Atoi(parts[1])
			if errInt != nil {
				log.Fatalf("Failed to convert %s to int!\n", parts[1])
			}
		} else {
			argument, errInt = strconv.Atoi(parts[0])
			if errInt != nil {
				log.Fatalf("Failed to convert %s to int!\n", parts[0])
			}
		}

		instruction := Instruction{
			operation: operation,
			argument:  argument,
			condition: condition,
		}

		instructions = append(instructions, instruction)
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
