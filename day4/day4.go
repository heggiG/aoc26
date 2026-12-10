package main

import (
	"aoc26/shared"
	"fmt"
	"slices"
	"strings"
)

func main() {
	lines := make([][]rune, 0, 2048)
	var build strings.Builder
	shared.Reader(func(s string) {
		lines = append(lines, []rune(s))
		build.WriteString(s)
	})
	long := build.String()
	sum := 0
	for _, print := range lines {
		length := checkAllMatch(print)
		sum += length
	}
	longResult := checkAllMatch([]rune(long))
	fmt.Println(sum, longResult)
}

func checkAllMatch(s []rune) int {
	chunks := make([][]rune, 0, len(s))
	for i := range s {
		currLen := i + 1
		chunks = chunks[:0]
		for chunk := range slices.Chunk(s, currLen) {
			chunks = append(chunks, chunk)
		}
		if possible(chunks) {
			return currLen
		}
	}
	panic("None found")
}

func possible(chunks [][]rune) bool {
	guess := make([]rune, len(chunks[0]))
	for i := range chunks[0] {
		for j := range chunks {
			if i >= len(chunks[j]) {
				continue
			}
			if guess[i] == 0 || guess[i] == '?' {
				guess[i] = chunks[j][i]
				continue
			}
			if guess[i] != '?' && chunks[j][i] != '?' && guess[i] != chunks[j][i] {
				return false
			}
		}
	}
	return true
}
