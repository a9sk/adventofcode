package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	in, _ := os.ReadFile("input.txt")
	m := c(in)
	fmt.Println("part 1:", m)

	for i := range 26 {
		l := bytes.ReplaceAll(bytes.ReplaceAll(in, []byte{byte(65 + i + 32)}, []byte("")), []byte{byte(65 + i)}, []byte(""))
		if c(l) < m {
			m = c(l)
		}
	}

	fmt.Println("part 2:", m)

}

func r(a, b byte) bool {
	return a+32 == b || a-32 == b
}

func c(in []byte) int {

	s := make([]byte, 0, len(in))

	for _, c := range in {
		if len(s) > 0 && r(s[len(s)-1], c) {
			s = s[:len(s)-1]
		} else {
			s = append(s, c)
		}
	}

	return len(s) - 1
}
