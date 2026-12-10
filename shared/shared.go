// Package shared enthält Hilfsfunktionen, die von mehreren Tagen genutzt werden.
//
// Nur Bezeichner mit Großbuchstaben (Reader, Vec2i, X, Add, ...) sind
// außerhalb dieses Pakets sichtbar.
package shared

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
	X, Y int
}

func (v Vec2i) Length() float64 {
	return math.Sqrt(float64(v.X*v.X + v.Y*v.Y))
}

func (v Vec2i) Add(u Vec2i) Vec2i {
	return Vec2i{v.X + u.X, v.Y + u.Y}
}

func (v Vec2i) Sub(u Vec2i) Vec2i {
	return Vec2i{v.X - u.X, v.Y - u.Y}
}

func (v Vec2i) Half() Vec2i {
	return Vec2i{v.X / 2, v.Y / 2}
}

// String implementiert fmt.Stringer, d.h. fmt.Println(v) gibt "x,y" aus.
func (v Vec2i) String() string {
	return strconv.Itoa(v.X) + "," + strconv.Itoa(v.Y)
}

func (v Vec2i) Invert() Vec2i {
	return Vec2i{-v.X, -v.Y}
}

type Mat2i struct {
	L, R Vec2i
}

func ReverseString(s string) (result string) {
	for _, v := range s {
		result = string(v) + result
	}
	return result
}
