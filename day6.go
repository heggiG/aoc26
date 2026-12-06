package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	lights := make(map[int]map[int]int)

	Reader(func(s string) {
		splitted := strings.Split(s, "-")
		connections := strings.Split(splitted[1], ",")
		id, _ := strconv.Atoi(splitted[0])
		for _, v := range connections {
			con, _ := strconv.Atoi(v)
			if lights[id] == nil {
				lights[id] = make(map[int]int)
			}
			lights[id][con] = 1
			if lights[con] == nil {
				lights[con] = make(map[int]int)
			}
			lights[con][id] = 1
		}
	})

	marked := make([]int, 0, 32)
	for len(lights) > 1 {
		marked = marked[:0]
		for k, v := range lights {
			if len(v) <= 2 {
				if len(lights) == 1 {
					break
				}
				marked = append(marked, k)
			}
		}
		for _, m := range marked {
			for l, _ := range lights[m] {
				delete(lights[l], m)
			}
			delete(lights, m)
		}
	}
	var part1 int
	for k, _ := range lights {
		part1 = k
	}
	fmt.Println(part1)
}

func copyMap(src map[int]map[int]int) map[int]map[int]int {
	ret := make(map[int]map[int]int)
	for k, v := range src {
		if ret[k] == nil {
			ret[k] = make(map[int]int)
		}
		for k1, _ := range v {
			ret[k][k1] = 1
		}
	}
	return ret
}
