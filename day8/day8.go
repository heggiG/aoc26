package main

import (
	"aoc26/shared"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const PART2_LEN int64 = 100_000_000_000_000

func main() {
	var seed string
	length := -1
	start := -1
	shared.Reader(func(s string) {
		if seed == "" {
			seed = strings.Split(s, ": ")[1]
			return
		}
		if start == -1 {
			start, _ = strconv.Atoi(strings.Split(s, ": ")[1])
			return
		}
		if length == -1 {
			length, _ = strconv.Atoi(strings.Split(s, ": ")[1])
			return
		}
	})

	fmt.Println(password(seed, int64(start), length))
	fmt.Println(password(seed, PART2_LEN+int64(start), length))
}

func password(seed string, start int64, length int) string {
	pass := ""
	for i := int64(0); i < int64(length); i++ {
		p := findSmallIndex(start+i, int64(len(seed)))
		pass += string(seed[p-1])
	}
	return pass
}

// currentLen = N * (N+1)/2 + seedLen
// currentLen - seedLen = N * (N+1)/2
// (currentLen - seedLen) * 2 = N * (N+1)
func findSmallIndex(p, seedLen int64) int64 {
	for p > seedLen {
		N := int64(math.Floor(math.Sqrt(float64(2*(p-seedLen))))) - 1
		if N < 1 {
			N = 1
		}
		for seedLen+gauss(N) < p {
			N++
		}
		k := p - (seedLen + gauss(N-1))
		p = 2*N - k // umdrehen
	}
	return p
}

func gauss(n int64) int64 {
	return (n * (n + 1)) / 2
}
