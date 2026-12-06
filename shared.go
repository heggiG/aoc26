package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func Reader(f func(string)) {
	input := bufio.NewScanner(os.Stdin)
	fmt.Println("GO!")
	for input.Scan() {
		f(input.Text())
	}
}

type Number interface {
	int | int32 | int64 | float32 | float64
}

type Vec2i[T Number] struct {
	x, y T
}

func (v Vec2i[T]) length() float64 {
	return math.Sqrt(float64(v.x*v.x + v.y*v.y))
}

func (v Vec2i[T]) add(u Vec2i[T]) Vec2i[T] {
	return Vec2i[T]{v.x + u.x, v.y + u.y}
}

type Mat2[T Number] struct {
	l, r Vec2i[T]
}
