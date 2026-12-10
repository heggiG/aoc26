package main

import (
	"aoc26/shared"
	"fmt"
)

func main() {
	field2 := make(map[shared.Vec2i]bool)
	h := 0
	shared.Reader(func(s string) {
		for i, v := range []rune(s) {
			if v == '#' {
				field2[shared.Vec2i{h, i}] = true
			}
		}
		h++
	})
	sum := 0
	sum2 := 0
	for k, _ := range field2 {
		for k2, _ := range field2 {
			if k2.X < k.X || k2.Y <= k.Y {
				continue
			}
			diff := k2.Sub(k)
			diffRotated := shared.Vec2i{diff.Y, -diff.X}
			_, point3 := field2[k2.Add(diffRotated)]
			_, point4 := field2[k.Add(diffRotated)]
			if point3 && point4 {
				if diff.X == 0 {
					sum++
				}
				sum2++
			}
		}
	}
	fmt.Println(sum, sum2)
}
