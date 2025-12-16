package main

import (
	"fmt"
	"os"
	"strings"
)

type Point struct {
	x, y int
}

func main() {
	in, _ := os.ReadFile("input.txt")
	var s int
	m := make(map[Point]int)
	var az []string
	for _, l := range strings.Split(string(in), "\n") {

		var id, x, y, w, h int
		fmt.Sscanf(l, "#%d @ %d,%d: %dx%d", &id, &x, &y, &w, &h)
		allz := true
		for i := x; i < x+w; i++ {
			for j := y; j < y+h; j++ {
				m[Point{i, j}]++
				if m[Point{i, j}] > 1 {
					allz = false
				}
			}
		}

		if allz {
			az = append(az, l)
		}
	}

	for i := range m {
		if m[i] >= 2 {
			s++
		}
	}
	fmt.Println("part 1:", s)

m:
	for _, l := range az {
		var id, x, y, w, h int
		fmt.Sscanf(l, "#%d @ %d,%d: %dx%d", &id, &x, &y, &w, &h)

		for i := x; i < x+w; i++ {
			for j := y; j < y+h; j++ {
				if m[Point{i, j}] > 1 {
					continue m
				}
			}
		}

		fmt.Println("part 2:", id)
		break
	}
}
