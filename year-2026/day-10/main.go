package main

import (
	"fmt"
	"os"
	"strings"
)

type p struct {
	x, y int
}

func main() {
	in, _ := os.ReadFile("input.txt")

	tin := strings.Split(string(in), "\n\n")

	fs := make([]map[p]rune, len(tin))

	for i, t := range tin {
		fs[i] = map[p]rune{}
		for j, l := range strings.Split(t, "\n") {
			for k, c := range l {
				fs[i][p{k, j}] = c
			}
		}
	}

	tot := 1

	for _, f := range fs {
		sum := 0
		for p, c := range f {
			if c != '@' {
				continue
			}
			sum += bfs(p, f)
		}
		tot *= sum
	}

	fmt.Println(tot)
}

func bfs(m p, g map[p]rune) int {
	q := []p{m}
	ds := map[p]int{m: 0}

	for len(q) > 0 {
		t := q[0]
		q = q[1:]

		for _, d := range []p{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			n := p{t.x + d.x, t.y + d.y}
			if _, ok := ds[n]; !ok && g[n] != '#' {
				q = append(q, n)
				ds[n] = ds[t] + 1
				if g[n] == 'S' {
					return ds[n]
				}
			}
		}
	}
	return 0
}
