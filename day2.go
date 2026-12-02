package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	var t string
	robot := strings.Split("roygbvroygbv", "")
	current := 0
	sum := 0
	prev := 0

	fmt.Println("GO!")
	for input.Scan() {
		t = input.Text()
	}
	splitted := strings.Split(t, "")
	reorder := make([]int, len(splitted))
	for i, c := range splitted {
		for robot[current] != c {
			current++
		}
		if current == prev {
			sum += 6
		} else {
			sum = sum + (current - prev)
		}
		current = current % 6
		prev = current

		switch c {
		case "r":
			reorder[i] = 0
		case "o":
			reorder[i] = 5
		case "y":
			reorder[i] = 4
		case "g":
			reorder[i] = 3
		case "b":
			reorder[i] = 2
		case "v":
			reorder[i] = 1
		}
	}

	slices.Sort(reorder)
	sum2 := 0
	for index, i := range reorder {
		if index == 0 {
			sum2 += 6
		} else {
			if i == reorder[index-1] {
				sum2 += 6
			} else {
				sum2 += 6 - (i - reorder[index-1])
			}
		}
	}
	fmt.Println(sum, sum2)
}
