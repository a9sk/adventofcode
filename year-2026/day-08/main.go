package main

import (
	"fmt"
	"os"
	// "strings"
	"slices"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	var s string
	var ps, pl int

	fmt.Sscanf(string(in), "Seed: %s\nPassword start: %d\nPassword length: %d", &s, &ps, &pl)

	s += string(s[0])

	for i := 1; len(s) < ps+pl; i++ {
		t := []rune(s[i : i+i+1])
		slices.Reverse(t)
		s += string(t)
	}

	fmt.Println(s[ps-1 : ps+pl-1])
}
