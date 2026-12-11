package shared

import (
	"bufio"
	"fmt"
	"os"
)

type Stack[T any] = []T

func Push[T any](val T, s *Stack[T]) {
	*s = append(*s, val)
}

func Pop[T any](s *Stack[T]) (val T, empty bool) {
	if length := len(*s); length > 0 {
		val = (*s)[length-1]
		*s = (*s)[:length-1]
		return val, false
	}
	return val, true
}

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
