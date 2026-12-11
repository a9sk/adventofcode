package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")
	a := 2026

	for _, line := range strings.Split(strings.TrimSpace(string(in)), "\n") {
		parts := strings.Split(strings.TrimPrefix(line, "acc = "), " if ")

		if len(parts) == 2 {
			c := strings.Fields(parts[1])
			v, _ := strconv.Atoi(c[2])

			if c[1] == "<" && a >= v ||
				c[1] == ">" && a <= v {
				continue
			}
		}

		e := strings.Fields(parts[0])
		if e[0] == "acc" {
			v, _ := strconv.Atoi(e[2])
			if e[1] == "+" {
				a += v
			} else {
				a -= v
			}
		} else {
			v, _ := strconv.Atoi(e[0])
			a = v - a
		}
	}

	fmt.Println(a)
}
