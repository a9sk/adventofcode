package main

import (
	"fmt"
	"os"
	// "strings"
	"math"
	"slices"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	var s string
	var ps, pl int

	fmt.Sscanf(string(in), "Seed: %s\nPassword start: %d\nPassword length: %d", &s, &ps, &pl)

	s2 := s

	s += string(s[0])

	for i := 1; len(s) < ps+pl; i++ {
		t := []rune(s[i : i+i+1])
		slices.Reverse(t)
		s += string(t)
	}

	fmt.Println(s[ps-1 : ps+pl-1])

	var tot2 string
	ps += 100000000000000

	for i := ps; i < ps+pl; i++ {
		j := i
		for j > len(s2) {
			n := int(math.Round(math.Sqrt(2 * float64(j-len(s2)))))
			j = (n*(n+3))/2 - j + len(s2)
		}
		tot2 += string(s2[j-1])
	}

	fmt.Println(tot2)
}
