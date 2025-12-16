package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	fmt.Println("part 1:", sol1(in))
	fmt.Println("part 2:", sol2(in))
}

func sol1(in []byte) int {
	td, tt := 0, 0
	for _, l := range strings.Fields(string(in)) {
		d, t := false, false
		m := make(map[byte]int)
		for i := range len(l) {
			m[l[i]]++
		}

		for i := range len(l) {
			if !d && m[l[i]] == 2 {
				d = true
				td++
			}
			if !t && m[l[i]] == 3 {
				t = true
				tt++
			}
			if d && t {
				break
			}
		}
	}

	return td * tt
}

func sol2(in []byte) string {
	for _, o := range strings.Fields(string(in)) {
		for _, l := range strings.Fields(string(in)) {
			if o == l {
				continue
			}
			dd := false
			var c int
			for i := 0; i < len(l); i++ {
				if o[i] == l[i] {
					continue
				}
				if dd {
					dd = false
					break
				}
				dd = true
				c = i
			}

			if dd {
				return string(o[:c] + o[c+1:])
			}
		}
	}

	return "no solution"
}
