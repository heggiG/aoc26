package main

import (
	"aoc26/shared"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	input := make([]string, 0, 16)
	sum := 0
	set := make(map[int]int)
	set2 := make(map[int]int)
	fmt.Println("GO!")
	shared.Reader(func(s string) {
		input = strings.Split(s, " ")
	})

	for _, a := range input {
		for _, b := range input {
			for _, c := range input {
				current := press(press(press("0", c), b), a)
				conv, _ := strconv.Atoi(current)
				set[conv] = 1
			}
		}
	}
	pressButtons(&set2, &input, "0")
	for k, _ := range set {
		sum += k
	}
	sum2 := 0
	for k := range set2 {
		sum2 += k
	}
	fmt.Println(sum, sum2)
}

func pressButtons(set *map[int]int, buttons *[]string, state string) {
	for _, b := range *buttons {
		val := press(state, b)
		num, _ := strconv.Atoi(val)
		if (*set)[num] != 1 {
			(*set)[num] = 1
			pressButtons(set, buttons, val)
		}
	}
}

func press(initial, pressed string) string {
	if pressed[1] == '*' {
		return mult(initial, string(pressed[2]))
	} else if pressed[1] == '/' {
		return div(initial, string(pressed[2]))
	} else if pressed[2] == '-' {
		return replace(initial, string(pressed[1]), string(pressed[4]))
	} else if pressed[1] == 'o' {
		return oct(initial)
	} else if pressed[1] == 'b' {
		return bksp(initial)
	} else {
		return button(initial, string(pressed[1]))
	}
}

func parse(a, b string) (int, int) {
	aVal, err := strconv.Atoi(a)
	bVal, err2 := strconv.Atoi(b)
	if err != nil {
		panic("String conversion failed: " + a)
	}
	if err2 != nil {
		panic("String conversion failed: " + b)
	}
	return aVal, bVal
}

func button(a, b string) string {
	if a == "0" {
		return b
	}
	newVal := a + b
	if len(newVal) > 4 {
		return a
	}
	return newVal
}

func mult(a, b string) string {
	if a == "0" || b == "0" {
		return "0"
	}
	aVal, bVal := parse(a, b)
	newVal := strconv.Itoa(aVal * bVal)
	if len(newVal) > 4 {
		return a
	}
	return newVal
}

func div(a, b string) string {
	if b == "0" {
		panic("Divide by zero")
	}
	c, d := parse(a, b)
	return strconv.Itoa(c / d)
}

func replace(init, from, to string) string {
	return strings.Replace(init, from, to, -1)
}

func oct(a string) string {
	val, _ := strconv.Atoi(a)
	newVal := strconv.FormatInt(int64(val), 8)
	if len(newVal) > 4 {
		return a
	}
	return newVal
}

func bksp(a string) string {
	if a == "0" {
		return "0"
	}
	if len(a) == 1 {
		return "0"
	}
	return a[:len(a)-1]
}
