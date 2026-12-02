package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	// roygbv

	fmt.Println(solve(string(in)))

	mm := map[rune]int{}

	for _, c := range strings.TrimSpace(string(in)) {
		mm[c]++
	}

	parts := []string{
		strings.Repeat("r", mm['r']),
		strings.Repeat("v", mm['v']),
		strings.Repeat("b", mm['b']),
		strings.Repeat("g", mm['g']),
		strings.Repeat("y", mm['y']),
		strings.Repeat("o", mm['o']),
	}

	tot2 := strings.Join(parts, "")

	fmt.Println(solve(tot2))
}

func solve(in string) int {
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

	return tot

}
