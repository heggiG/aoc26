package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	lines := make([][]string, 0)
	var build strings.Builder
	Reader(func(s string) {
		lines = append(lines, strings.Split(s, ""))
		build.WriteString(s)
	})
	long := build.String()
	list := make([]int, 0)
	sum := 0
	for _, print := range lines {
		length := checkAllMatch(print)
		list = append(list, length)
		sum += length
	}
	longResult := checkAllMatch(strings.Split(long, ""))
	fmt.Println(sum, longResult)
}

func checkAllMatch(s []string) int {
	for i := range s {
		currLen := i + 1
		chunks := make([][]string, 0)
		for chunk := range slices.Chunk(s, currLen) {
			chunks = append(chunks, chunk)
		}
		if possible(chunks) {
			return currLen
		}
	}
	panic("None found")
}

func possible(chunks [][]string) bool {
	guess := make([]string, len(chunks[0]))
	for i := range chunks[0] {
		for j := range chunks {
			if i >= len(chunks[j]) {
				continue
			}
			if guess[i] == "" || guess[i] == "?" {
				guess[i] = chunks[j][i]
				continue
			}
			if guess[i] != "?" && chunks[j][i] != "?" && guess[i] != chunks[j][i] {
				return false
			}
		}
	}
	return true
}
