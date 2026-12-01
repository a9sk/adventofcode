package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	m := map[int]int{}

	for _, l := range strings.Fields(string(in)) {
		n, _ := strconv.Atoi(l)
		m[n]++
	}

	c, cc, ccc := 0, 0, 0
	for i, v := range m {
		if v > m[c] {
			ccc = cc
			cc = c
			c = i
		} else if v > m[cc] {
			ccc = cc
			cc = i
		} else if v > m[ccc] {
			ccc = i
		}
	}
	fmt.Println(c * cc * ccc)

	for i, v := range m {
		if v < m[c] {
			ccc = cc
			cc = c
			c = i
		} else if v < m[cc] {
			ccc = cc
			cc = i
		} else if v < m[ccc] {
			ccc = i
		}
	}
	fmt.Println(c * cc * ccc)
}
