package shared

import (
	"math"
	"strconv"
)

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

func (v Vec2i) String() string {
	return strconv.Itoa(v.X) + "," + strconv.Itoa(v.Y)
}

func (v Vec2i) Invert() Vec2i {
	return Vec2i{-v.X, -v.Y}
}
