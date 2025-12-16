package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")
	var sol1 int
	var f bool = false
	m := make(map[int]bool)
	var iter = false
	for !f {
		for _, l := range strings.Fields(string(in)) {
			s, _ := strconv.Atoi(l)
			sol1 += s

			if !f && m[sol1] {
				fmt.Println("part 2:", sol1)
				f = true
				continue
			}
			m[sol1] = true
		}
		if !iter {
			fmt.Println("part 1:", sol1)
		}
		iter = true
	}
}
