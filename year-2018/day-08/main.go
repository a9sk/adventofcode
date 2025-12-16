package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")
	s := strings.Split(strings.TrimSpace(string(in)), " ")
	n := make([]int, len(s))
	for i, l := range s {
		n[i], _ = strconv.Atoi(l)
	}
	sol1, _ := cal(n)
	fmt.Println("part 1:", sol1)
	sol2, _ := cal2(n)
	fmt.Println("part 2:", sol2)
}

func cal2(tree []int) (s int, t []int) {
	ss, c, m := make([]int, 100), tree[0], tree[1]
	for i := range c {
		ss[i], tree = cal2(tree[2:])
	}

	if c == 0 {
		for i := range m {
			s += tree[i+2]
		}
		return s, tree[m:]
	}

	for i := range m {
		if tree[i+2] >= len(ss) {
			continue
		}
		s += ss[tree[i+2]-1]
	}

	return s, tree[m:]
}

func cal(tree []int) (s int, t []int) {
	ss, c, m := 0, tree[0], tree[1]
	for range c {
		ss, tree = cal(tree[2:])
		s += ss
	}

	for i := range m {
		s += tree[i+2]
	}

	return s, tree[m:]
}
