package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	t := strings.ReplaceAll(string(in), "\n", "")

	m := make([]bool, len(t))

	for i, c := range t {
		if c == '#' {
			m[i] = true
			continue
		}
		m[i] = false
	}

	tot := 0
	mod := int(math.Sqrt(float64(len(t))))

	for i, v := range m {
		if !v {
			continue
		}

		r, c := i/mod, i%mod

		for j := 1; j < mod; j++ {
			if r+j >= mod || c+j >= mod {
				continue
			}

			if m[i+j] && m[i+mod*j] && m[i+(mod*j)+j] {
				tot++
			}
		}
	}

	fmt.Println(tot)
}
