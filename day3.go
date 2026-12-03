package main

import (
	"fmt"
	"strings"
)

func main() {
	field := make([][]string, 0)
	Reader(func(s string) {
		field = append(field, strings.Split(s, ""))
	})
	sum := 0
	sum2 := 0
	for i, line := range field {
		for j, char := range line {
			if char != "#" {
				continue
			}
			for k := 1; k < (len(line))-j; k++ {
				if i+k >= len(field) {
					continue
				}
				for l := 1; l < len(field)-i; l++ {
					if field[i+l][j+k] == "#" {
						corner3 := []int{(i+l)+k, (j+k)-l} //i,j  i+l,j+k  (i+l)-k, j+k+l
						corner4 := []int{i+k, j-l}
						if check(field, corner3[0], corner3[1]) && check(field, corner4[0], corner4[1]) {
							sum2 += 1
						}
					}
				}
				if line[j+k] == "#" {
					if check(field, i+k, j) && check(field, i+k, j+k) {
						sum += 1
						sum2 += 1
					}
				}
			}
		}
	}

	fmt.Println(sum, sum2)
}

func check(field [][]string, i,j int) bool {
	if i < 0 || j < 0 {
		return false
	}
	if i >= len(field) || j >= len(field[0]) {
		return false
	}
	return field[i][j] == "#"
}

