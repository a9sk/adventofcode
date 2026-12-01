#!/bin/bash

DAY=$(date +%d)
if [ -n "$1" ]; then
    DAY=$(printf "%02d" "$1")
fi

DAY_DIR="year-2026/day-${DAY}"

if [ -d "$DAY_DIR" ]; then
    echo "directory '$DAY_DIR' already exists."
    exit 0
else
    mkdir -p "$DAY_DIR"
    echo "created directory '$DAY_DIR'."
fi

cat <<EOF > "$DAY_DIR/main.go"
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	in, _ := os.ReadFile("input.txt")

	for _, l := range strings.Fields(string(in)) {
		fmt.Println(l)
	}
}
EOF

touch "${DAY_DIR}/input.txt"
echo "initialized input.txt in '$DAY_DIR'."

touch "${DAY_DIR}/test_input.txt"
echo "initialized test_input.txt in '$DAY_DIR'."

echo "setup complete for day ${DAY}!"
