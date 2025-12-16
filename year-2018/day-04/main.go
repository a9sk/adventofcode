package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	lines := strings.Split(string(in), "\n")
	sort.Strings(lines)

	p := make(map[int]map[int]int) // map an id to a map of minute -> times spent asleep
	gt := make(map[int]int)        // map guard to total minutes slept
	var s, id, max, mm int

	for _, l := range lines {
		var aa int
		if strings.Contains(l, "Guard") {
			fmt.Sscanf(l, "[1518-%d-%d %d:%d] Guard #%d begins shift", &aa, &aa, &aa, &aa, &id)
			if p[id] == nil {
				p[id] = make(map[int]int)
			}
			continue
		}
		if strings.Contains(l, "falls asleep") {
			fmt.Sscanf(l, "[1518-%d-%d %d:%d] falls asleep", &aa, &aa, &aa, &s)
			continue
		}
		if strings.Contains(l, "wakes up") {
			var f int
			fmt.Sscanf(l, "[1518-%d-%d %d:%d] wakes up", &aa, &aa, &aa, &f)
			for i := s; i < f; i++ {
				p[id][i]++
				if gt[id]++; gt[id] > gt[max] {
					max = id
				}
			}
		}
	}

	for i := range p[max] {
		if p[max][i] > p[max][mm] {
			mm = i
		}
	}

	fmt.Println("part 1:", mm*max)

	for i := range p {
		for j := range 60 {
			if p[i][j] > p[max][mm] {
				max = i
				mm = j
			}
		}
	}

	fmt.Println("part 2:", mm*max)
}
