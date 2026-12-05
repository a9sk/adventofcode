package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	c := map[int]int{0: 0}
	q := []int{0}

	tot := 0
	tot2 := 0

	for len(q) > 0 {
		v := q[0]
		q = q[1:]

		for _, l := range strings.Fields(string(in)) {
			n := 0
			switch {
			case l[1] == '/':
				t, _ := strconv.Atoi(string(l[2]))
				n = v / t
			case l[1] == '*':
				t, _ := strconv.Atoi(string(l[2]))
				n = v * t
			case strings.Contains(l, "->"):
				t := strings.Split(l, "->")
				n, _ = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(v), string(t[0][1]), string(t[1][0])))
			case l == "[oct]":
				n, _ = strconv.Atoi(strconv.FormatInt(int64(v), 8))
			case l == "[bksp]":
				n = v / 10
			default:
				t, _ := strconv.Atoi(string(l[1]))
				n = v*10 + t
			}

			if _, ok := c[n]; !ok && n < 10000 {
				q = append(q, n)
				c[n] = c[v] + 1
				if c[n] <= 3 {
					tot += n
				}
				tot2 += n
			}
		}
	}

	fmt.Println(tot)

	fmt.Println(tot2)
}
