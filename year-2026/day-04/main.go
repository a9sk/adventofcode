package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	tot := 0

	s := strings.Fields(string(in))
	for _, l := range s {
		tot += aux(l)
	}

	fmt.Println(tot)

	fmt.Println(aux(strings.Join(s, "")))
}

func aux(s string) int {
ext:
	for i := 1; ; i++ {
		m := map[int]rune{}

		for j, c := range s {
			if c == '?' {
				continue
			}
			if _, ok := m[j%i]; !ok {
				m[j%i] = c
			}
			if m[j%i] != c {
				continue ext
			}
		}
		return i
	}
}
