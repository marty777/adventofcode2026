package main

import (
	"adventofcode2026/src/days"
	"adventofcode2026/src/util"
	"flag"
	"fmt"
	"strings"
)

type DayMethod func([]string)

const Logo = `    ___       __                 __           ____     
   /   | ____/ /   _____  ____  / /_   ____  / __/     
  / /| |/ __  / | / / _ \/ __ \/ __/  / __ \/ /_       
 / ___ / /_/ /| |/ /  __/ / / / /_   / /_/ / __/       
/_/__|_\__,_/ |___/\___/_/ /_/\__/ __\____/_/_____     
  / ____/___  ____/ /__      |__ \/ __ \__ \/ ___/     
 / /   / __ \/ __  / _ \     __/ / / / /_/ / __ \      
/ /___/ /_/ / /_/ /  __/    / __/ /_/ / __/ /_/ /      
\____/\____/\__,_/\___/    /____|____/____|____/       `
const DefaultInputPath = "./data/day%d/input.txt"

// Return the default input file path for a given day
func DefaultPath(day int) string {
	return fmt.Sprintf(DefaultInputPath, day)
}

// Semi-evenly pad a string to the specified width on the right and left with spaces
func CenterString(str string, width int) string {
	if len(str) >= width {
		return str
	}
	left_padding := (width - len(str)) / 2
	right_padding := width - len(str) - left_padding
	var builder strings.Builder
	for i := 0; i < left_padding; i++ {
		builder.WriteString(" ")
	}
	builder.WriteString(str)
	for i := 0; i < right_padding; i++ {
		builder.WriteString(" ")
	}
	return builder.String()
}

func main() {
	// List references to methods for implemented days
	dayMethods := []DayMethod{
		days.Day1,
		days.Day2,
		days.Day3,
		days.Day4,
		days.Day5,
		days.Day6,
		days.Day7,
		days.Day8,
		days.Day9,
		days.Day10,
		days.Day11,
		days.Day12,
	}
	day := flag.Int("day", 1, fmt.Sprintf("Day solution to run in the range [1, %d]", len(dayMethods)))
	input := flag.String("input", "", fmt.Sprintf("Input source file path. Defaults to %s", strings.ReplaceAll(DefaultInputPath, "%d", "#")))
	flag.Parse()
	if *day < 1 || *day > len(dayMethods) {
		fmt.Printf("Day %d not available\n", *day)
		flag.Usage()
		return
	}
	input_path := *input
	if input_path == "" {
		input_path = DefaultPath(*day)
	}
	lines, err := util.ReadInput(input_path)
	if err != nil {
		fmt.Printf("Unable to read input file from path %s: %s\n", input_path, err)
		flag.Usage()
		return
	}
	fmt.Println(Logo)
	fmt.Printf("-------------------------------------------------\n")
	fmt.Println(CenterString(fmt.Sprintf("DAY %d", *day), 49))
	fmt.Println(CenterString(fmt.Sprintf("INPUT %s", input_path), 49))
	fmt.Printf("-------------------------------------------------\n")
	dayMethods[*day-1](lines)
}
