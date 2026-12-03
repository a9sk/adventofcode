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
	tot2 := 0

	for i, p := range m {
		if !p {
			continue
		}

		r, c := i/mod, i%mod

		for j, q := range m {
			if !q || i == j {
				continue
			}
			r2, c2 := j/mod, j%mod

			dr, dc := r2-r, c2-c
			rr, rc := -dc, dr

			// do not look at this
			if r+rr >= 0 && r+rr < mod && c+rc >= 0 && c+rc < mod && r2+rr >= 0 && r2+rr < mod && c2+rc >= 0 && c2+rc < mod && m[(r+rr)*mod+(c+rc)] && m[(r2+rr)*mod+(c2+rc)] {
				tot2++
			}
		}
	}

	fmt.Println(tot2 / 4)
}
