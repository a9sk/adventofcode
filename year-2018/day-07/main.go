package main

import (
	"fmt"
	"os"
	"slices"

	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	// mnml's nested map structure idea
	steps := map[rune]map[rune]struct{}{}
	for _, s := range strings.Split(strings.TrimSpace(string(in)), "\n") {
		var c1, c2 rune
		fmt.Sscanf(s, "Step %c must be finished before step %c can begin.", &c1, &c2)
		if _, ok := steps[c1]; !ok {
			steps[c1] = map[rune]struct{}{}
		}
		if _, ok := steps[c2]; !ok {
			steps[c2] = map[rune]struct{}{}
		}
		steps[c2][c1] = struct{}{}
	}

	steps2 := make(map[rune]map[rune]struct{}, len(steps))
	for k, v := range steps {
		steps2[k] = make(map[rune]struct{}, len(v))
		for d := range v {
			steps2[k][d] = struct{}{}
		}
	}

	o := []rune{}
	for len(steps) > 0 {
		n := 'Z'
		for k, v := range steps {
			if k < n && len(v) == 0 {
				n = k
			}
		}
		delete(steps, n)
		o = append(o, n)
		for _, v := range steps {
			delete(v, n)
		}
	}

	fmt.Println("part 1:", string(o))

	steps = steps2

	wo, s := map[rune]int{}, 0
	for len(steps) > 0 || len(wo) > 0 {
		l := []rune{}
		for k, v := range steps {
			if _, ok := wo[k]; !ok && len(v) == 0 {
				l = append(l, k)
			}
		}
		slices.Sort(l)
		for len(l) > 0 && len(wo) < 5 {
			wo[l[0]] = int(l[0]) - 4
			l = l[1:]
		}

		for w := range wo {
			if wo[w]--; wo[w] == 0 {
				delete(steps, w)
				for _, v := range steps {
					delete(v, w)
				}
				delete(wo, w)
			}
		}
		s++
	}

	fmt.Println("part 2:", s)
}
