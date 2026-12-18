package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.ReadFile(os.Args[1])

	lines := strings.Fields(string(file))

	gizmos := make(map[int]int)
	top := make([]int, 3)
	bottom := make([]int, 3)

	for _, line := range lines {
		num, _ := strconv.Atoi(line)
		gizmos[num]++
	}

	fmt.Println(gizmos)

	for gizmo, count := range gizmos {
		// fmt.Printf("checking gizmo %d with %d\n", gizmo, count)
		// fmt.Print("top", top)
		// fmt.Println()

		if len(top) == 0 {
			top[0] = gizmo
			bottom[0] = gizmo
			continue
		}

		for i, t := range top {
			// fmt.Printf("comparing gizmo %d(%d) against %d(%d)\n", gizmo, count, t, gizmos[t])

			if count > gizmos[t] {
				// fmt.Printf("insert %d\n", gizmo)
				top = slices.Insert(top, i, gizmo)
				top = top[:len(top)-1]

				// fmt.Println(top)
				break
			}
		}

		for i, b := range bottom {
			if count < gizmos[b] || b == 0 {
				// fmt.Printf("insert %d\n", gizmo)
				bottom = slices.Insert(bottom, i, gizmo)
				bottom = bottom[:len(bottom)-1]

				// fmt.Println(top)
				break
			}
		}
	}

	total := 1

	for _, t := range top {
		fmt.Println(t, gizmos[t])
		total *= t
	}

	fmt.Println(total)

	bot_total := 1

	for _, b := range bottom {
		fmt.Println(b, gizmos[b])
		bot_total *= b
	}

	fmt.Println(bot_total)
}
