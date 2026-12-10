package shared

import (
	"bufio"
	"fmt"
	"os"
)

func Reader(f func(string)) {
	input := bufio.NewScanner(os.Stdin)
	fmt.Println("GO!")
	for input.Scan() {
		f(input.Text())
	}
	if input.Err() != nil {
		panic("Error from reader")
	}
}

func ReverseString(s string) (result string) {
	for _, v := range s {
		result = string(v) + result
	}
	return result
}

func PopFront[T any](arr *[]T) (val T, empty bool) {
	empty = true
	if len(*arr) > 0 {
		val = (*arr)[0]
		*arr = (*arr)[1:]
		empty = false
	}
	return val, empty
}

func AccessSafely[T any](arr *[][]T, coords Vec2i) (val T, outside bool) {
	if coords.X < 0 || coords.Y < 0 {
		return val, true
	}
	if len(*arr) == 0 || len((*arr)[0]) == 0 {
		return val, true
	}
	if coords.Y >= len(*arr) || coords.X >= len((*arr)[0]) {
		return val, true
	}
	return (*arr)[coords.Y][coords.X], false
}
