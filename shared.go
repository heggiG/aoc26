package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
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

type Vec2i struct {
	x, y int
}

func (v Vec2i) length() float64 {
	return math.Sqrt(float64(v.x*v.x + v.y*v.y))
}

func (v Vec2i) add(u Vec2i) Vec2i {
	return Vec2i{v.x + u.x, v.y + u.y}
}

func (v Vec2i) sub(u Vec2i) Vec2i {
	return Vec2i{v.x - u.x, v.y - u.y}
}

func (v Vec2i) half() Vec2i {
	return Vec2i{v.x / 2, v.y / 2}
}

func (v Vec2i) print() string {
	return strconv.Itoa(v.x) + "," + strconv.Itoa(v.y)
}

func (v Vec2i) invert() Vec2i {
	return Vec2i{-v.x, -v.y}
}

type Mat2i struct {
	l, r Vec2i
}

func ReverseString(s string) (result string) {
	for _, v := range s {
		result = string(v) + result
	}
	return result
}
