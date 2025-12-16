package main

import (
	"fmt"
	"os"
	"strings"
)

const MaxV = int(^uint(0) >> 1)
const MinV = -MaxV + 1

type Point struct {
	x, y int
}

func main() {
	in, _ := os.ReadFile("input.txt")
	tl, br := Point{MaxV, MaxV}, Point{MinV, MinV}
	mp := map[Point]int{}
	infinite := map[Point]bool{}

	for _, l := range strings.Split(strings.TrimSpace(string(in)), "\n") {
		var x, y int
		fmt.Sscanf(l, "%d, %d", &x, &y)
		mp[Point{x, y}] = 0

		tl = Point{Min(tl.x, x), Min(tl.y, y)}
		br = Point{Max(br.x, x), Max(br.y, y)}
	}

	var a int
	for y := tl.y; y <= br.y; y++ {
		for x := tl.x; x <= br.x; x++ {
			mmp, md := Point{MaxV, MaxV}, MaxV
			s := 0

			for p := range mp {
				d := abs(x-p.x) + abs(y-p.y)
				if d < md {
					mmp, md = p, d
				} else if d == md {
					mmp = Point{MinV, MinV}
				}
				s += d
			}

			if _, ok := mp[mmp]; ok && !infinite[mmp] {
				mp[mmp]++
				if x <= tl.x || y <= tl.y || x >= br.x || y >= br.y {
					infinite[mmp] = true
				}
			}

			if s < 10000 {
				a++
			}
		}
	}

	max := 0
	for p, v := range mp {
		if !infinite[p] && v > max {
			max = v
		}
	}

	fmt.Println("part 1:", max+1)
	fmt.Println("part 2:", a)

}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
