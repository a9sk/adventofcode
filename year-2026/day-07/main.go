package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

type E struct {
	c    map[string]float64
	x, y float64
}

func main() {
	f, _ := os.Open("input.txt")

	e := []E{}
	s := bufio.NewScanner(f)
	v := map[string]bool{}

	for s.Scan() {
		w := strings.Fields(s.Text())

		q := E{c: map[string]float64{}}
		add := func(n string, x float64) {
			q.c[n] += x
		}

		switch w[2] {
		case "at":
			fmt.Sscanf(w[3], "%f,%f", &q.x, &q.y)
			add(w[0], 1)
		case "between":
			add(w[0], 2)
			add(w[3], -1)
			add(w[5], -1)
		default:
			fmt.Sscanf(w[2], "%f,%f", &q.x, &q.y)
			add(w[0], 1)
			add(w[4], -1)
		}

		for n, x := range q.c {
			if x != 0 {
				v[n] = true
			}
		}
		e = append(e, q)
	}

	n := []string{}
	for x := range v {
		n = append(n, x)
	}
	sort.Strings(n)

	m := make([][]float64, len(e))
	for i, q := range e {
		m[i] = make([]float64, len(n)+2)
		for j, x := range n {
			m[i][j] = q.c[x]
		}
		m[i][len(n)] = q.x
		m[i][len(n)+1] = q.y
	}

	p := map[int]int{}
	r := 0

	for c := range n {
		k := r
		for k < len(m) && m[k][c] == 0 {
			k++
		}
		if k == len(m) {
			continue
		}

		m[r], m[k] = m[k], m[r]
		d := m[r][c]
		for j := c; j < len(n)+2; j++ {
			m[r][j] /= d
		}

		for i := range m {
			if i == r {
				continue
			}
			d = m[i][c]
			for j := c; j < len(n)+2; j++ {
				m[i][j] -= d * m[r][j]
			}
		}

		p[c] = r
		r++
	}

	for c, i := range p {
		ok := true
		for j := range n {
			if _, pivot := p[j]; !pivot && m[i][j] != 0 {
				ok = false
			}
		}
		if ok && (n[c] == "SHOVEL" || n[c] == "X") {
			fmt.Printf("%g,%g\n", m[i][len(n)], m[i][len(n)+1])
		}
	}
}
