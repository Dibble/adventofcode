package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	file, _ := os.ReadFile(os.Args[1])

	instr := []rune(string(file))
	waypoints := "roygbv"

	current := "r"
	distance := 0

	slices.SortFunc(instr, func(a, b rune) int {
		if string(a) == "r" {
			return -1
		}
		if string(b) == "r" {
			return 1
		}
		return strings.Index(waypoints, string(b)) - strings.Index(waypoints, string(a))
	})
	instructions := string(instr)
	fmt.Println(instructions)

	for _, i := range instructions {
		// fmt.Printf("current: %s next: %s\n", current, string(i))

		ic := strings.Index(waypoints, current)
		in := strings.Index(waypoints, string(i))

		if ic < in {
			distance += in - ic
		} else {
			distance += len(waypoints) - ic + in
		}

		current = string(i)

		// fmt.Printf("distance: %d\n", distance)
	}

	fmt.Println(distance)
}
