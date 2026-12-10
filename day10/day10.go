package main

import (
	"aoc26/shared"
	"strings"
)

type tile int

const (
	start tile = iota
	free
	end
)

type direction shared.Vec2i

var up = shared.Vec2i{0, 1}
var right = shared.Vec2i{1, 0}
var down = shared.Vec2i{0, -1}
var left = shared.Vec2i{-1, 0}

type TreeNode struct {
	pos    shared.Vec2i
	val    tile
	parent *TreeNode
	next   []*TreeNode
}

func main() {
	grids := make([][]string, 0, 8)
	starts := make([][]shared.Vec2i, 0, 4)
	trees := make([][]TreeNode, 0, 4)
	nGrid := 0
	h := 0
	shared.Reader(func(s string) {
		if strings.TrimSpace(s) == "" {
			h = 0
			nGrid++
		}
		if len(grids) <= nGrid {
			grids = append(grids, make([]string, 0, 8))
			starts = append(starts, make([]shared.Vec2i, 0, 4))
		}
		grids[nGrid] = append(grids[nGrid], s)
		for w, char := range s {
			if char == '@' {
				starts[nGrid] = append(starts[nGrid], shared.Vec2i{w, h})
			}
		}
		h++
	})
}

func buildTree(root shared.Vec2i) {
	rootNode := TreeNode{root, start, nil, make([]*TreeNode, 0)}
	seen := map[shared.Vec2i]bool{root: true}
}

func pop[T any](arr *[]T) (val T, empty bool) {
	empty = true
	if len(*arr) > 0 {
		val = (*arr)[0]
		*arr = (*arr)[1:]
		empty = false
	}
	return val, empty
}
