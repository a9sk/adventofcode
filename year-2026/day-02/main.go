package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	// roygbv

	m := map[rune]int{
		'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6,
	}

	cur := 'r'
	tot := 0

	for _, c := range strings.TrimSpace(string(in)) {
		if c == cur {
			tot += 6
			continue
		}
		tot += (m[c] - m[cur] + 6) % 6
		cur = c
	}

	fmt.Println(tot)
}
