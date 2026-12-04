package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	tot := 0
ext2:
	for _, l := range strings.Fields(string(in)) {
	ext:
		for i := 1; ; i++ {
			m := map[int]rune{}

			for j, c := range l {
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
			tot += i
			continue ext2
		}
	}

	fmt.Println(tot)
}
