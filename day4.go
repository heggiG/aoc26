package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

func main() {
	lines := make([][]string, 0)
	var wg sync.WaitGroup
	var build strings.Builder
	var longResult int
	Reader(func(s string) {
		lines = append(lines, strings.Split(s, ""))
		build.WriteString(s)
	})
	long := build.String()
	wg.Add(1)
	go func() {
		defer wg.Done()
		longResult = checkAllMatch(strings.Split(long, ""))
	}()
	sum := 0
	for _, print := range lines {
		length := checkAllMatch(print)
		sum += length
	}
	wg.Wait()
	fmt.Println(sum, longResult)
}

func checkAllMatch(s []string) int {
	for i := range s {
		currLen := i + 1
		chunks := make([][]string, 0, 4096)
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
