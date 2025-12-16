package main

import (
	"container/ring"
	"fmt"
	"os"
)

func main() {
	in, _ := os.ReadFile("input.txt")
	var p, n int
	fmt.Sscanf(string(in), "%d players; last marble is worth %d points", &p, &n)
	m := ring.New(1)
	m.Value = 0 // i missed this for 5 good minutes
	s := make([]int, p)
	max := 0
	for i := range n * 100 {
		if i%23 == 0 {
			m = m.Move(-6)
			s[i%len(s)] += i + m.Move(-2).Link(m).Value.(int)
			if s[i%len(s)] > max {
				max = s[i%len(s)]
			}
		} else {
			m = m.Next().Link(ring.New(1)).Prev()
			m.Value = i
		}
		if i == n {
			fmt.Println("part 1:", max)
		}

	}

	fmt.Println("part 2:", max)
}
