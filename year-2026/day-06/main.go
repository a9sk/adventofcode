package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	x, y int
}

func main() {
	in, _ := os.ReadFile("input.txt")

	l := map[int][]int{}
	for _, s := range strings.Fields(string(in)) {
		t := strings.Split(s, "-")
		a, _ := strconv.Atoi(t[0])
		for _, c := range strings.Split(t[1], ",") {
			b, _ := strconv.Atoi(c)
			l[b] = append(l[b], a)
			l[a] = append(l[a], b)
		}
	}

	pos := map[int]Point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}

	tot, s := 0, 10000000
	for _, ok := pos[2026]; !ok; _, ok = pos[2026] {
		for id := range l {
			d, sum := map[int]int{id: 0}, 0
			for q := []int{id}; len(q) > 0; q = q[1:] {
				v := q[0]
				for _, n := range l[v] {
					if _, ok := d[n]; !ok {
						q, d[n] = append(q, n), d[v]+1
						sum += d[n]
					}
				}
			}
			if _, ok := pos[id]; ok {
				continue
			}

			if sum < s {
				tot, s = id, sum
			}

			ps := map[Point]bool{}
			for dx := -d[1]; dx <= d[1]; dx++ {
				dy := d[1] - max(-dx, dx)
				ps[Point{pos[1].x + dx, pos[1].y + dy}] = true
				ps[Point{pos[1].x + dx, pos[1].y - dy}] = true
			}

			for p := range ps {
				for k, q := range pos {
					if max(-(q.x-p.x), q.x-p.x)+max(-(q.y-p.y), (q.y-p.y)) != d[k] {
						delete(ps, p)
						break
					}
				}
			}
			if len(ps) == 1 {
				for p := range ps {
					pos[id] = p
				}
			}
		}
	}

	fmt.Println(tot)
	fmt.Print(pos[2026].x, ",", pos[2026].y, "\n")
}
