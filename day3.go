package main

import (
	"fmt"
)

func main() {
	field2 := make(map[Vec2i]bool)
	h := 0
	Reader(func(s string) {
		for i, v := range []rune(s) {
			if v == '#' {
				field2[Vec2i{h, i}] = true
			}
		}
		h++
	})
	sum := 0
	sum2 := 0
	for k, _ := range field2 {
		for k2, _ := range field2 {
			if k2.x < k.x || k2.y <= k.y {
				continue
			}
			diff := k2.sub(k)
			diffRotated := Vec2i{diff.y, -diff.x}
			_, point3 := field2[k2.add(diffRotated)]
			_, point4 := field2[k.add(diffRotated)]
			if point3 && point4 {
				if diff.x == 0 {
					sum++
				}
				sum2++
			}
		}
	}
	fmt.Println(sum, sum2)
}
