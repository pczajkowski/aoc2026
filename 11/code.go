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
	value    int64
}

type SubtractionType int

const (
	FromAccumulator SubtractionType = iota
	FromArgument
)

type Instruction struct {
	operation       byte
	argument        int64
	subtractionType SubtractionType
	condition       *Condition
}

func readInput(file *os.File) []Instruction {
	scanner := bufio.NewScanner(file)
	var instructions []Instruction

	conditionRegex := regexp.MustCompile(` if.*`)
	valueRegex := regexp.MustCompile(`-?\d+$`)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		var instruction Instruction
		conditionString := conditionRegex.FindString(line)
		if conditionString != "" {
			line = conditionRegex.ReplaceAllString(line, "")

			valueString := valueRegex.FindString(conditionString)
			conditionValue, err := strconv.Atoi(valueString)
			if err != nil {
				log.Fatalf("Failed to convert %s to int!\n", valueString)
			}

			if strings.Contains(conditionString, "<") {
				instruction.condition = &Condition{
					operator: '<',
					value:    int64(conditionValue),
				}
			} else {
				instruction.condition = &Condition{
					operator: '>',
					value:    int64(conditionValue),
				}
			}
		}

		line = strings.TrimPrefix(line, InstructionPrefix)
		var errInt error
		var parts []string

		if strings.Contains(line, Addition) {
			parts = strings.Split(line, Addition)
			instruction.operation = '+'
		} else {
			parts = strings.Split(line, Subtraction)
			instruction.operation = '-'
		}

		var intValue int
		if parts[0] == Accumulator {
			intValue, errInt = strconv.Atoi(parts[1])
			if errInt != nil {
				log.Fatalf("Failed to convert %s to int!\n", parts[1])
			}

			if instruction.operation == '-' {
				instruction.subtractionType = FromAccumulator
			}
		} else {
			intValue, errInt = strconv.Atoi(parts[0])
			if errInt != nil {
				log.Fatalf("Failed to convert %s to int!\n", parts[0])
			}

			if instruction.operation == '-' {
				instruction.subtractionType = FromArgument
			}
		}

		instruction.argument = int64(intValue)
		instructions = append(instructions, instruction)
	}

	return instructions
}

func part1(instructions []Instruction) int64 {
	var accumulator int64 = 2026

	for _, instruction := range instructions {
		if instruction.condition != nil {
			switch instruction.condition.operator {
			case '<':
				if accumulator >= instruction.condition.value {
					continue
				}
			case '>':
				if accumulator <= instruction.condition.value {
					continue
				}
			}
		}

		switch instruction.operation {
		case '+':
			accumulator += instruction.argument
		case '-':
			if instruction.subtractionType == FromAccumulator {
				accumulator -= instruction.argument
			} else {
				accumulator = instruction.argument - accumulator
			}
		}
	}

	return accumulator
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
	fmt.Println("Part1:", part1(instructions))
}
