package main

import (
	"aoc26/shared"
	"fmt"
	"strings"
)

type tile int

const (
	robot tile = iota
	path
	shelter
	crystal
)

func runeToTile(r rune) tile {
	switch r {
	case '.':
		return path
	case '@':
		return robot
	case 'S':
		return shelter
	case '#':
		return crystal
	}
	panic("Cannot turn symbol into tile")
}

type Vec2i = shared.Vec2i

var up = Vec2i{X: 0, Y: 1}
var right = Vec2i{X: 1, Y: 0}
var down = Vec2i{X: 0, Y: -1}
var left = Vec2i{X: -1, Y: 0}

var directions = [4]Vec2i{up, right, down, left}

type TreeNode struct {
	pos    Vec2i
	val    tile
	parent *TreeNode
	next   []*TreeNode
}

func main() {
	grids := make([][][]rune, 0, 8)
	allRobots := make([][]Vec2i, 0, 4)
	trees := make([][]TreeNode, 0, 4)
	nGrid := 0
	h := 0
	shared.Reader(func(s string) {
		if strings.TrimSpace(s) == "" {
			h = 0
			nGrid++
			return
		}
		if len(grids) <= nGrid {
			grids = append(grids, make([][]rune, 0, 8))
			allRobots = append(allRobots, make([]Vec2i, 0, 4))
		}
		grids[nGrid] = append(grids[nGrid], []rune(s))
		for w, char := range s {
			if char == '@' {
				allRobots[nGrid] = append(allRobots[nGrid], Vec2i{X: w, Y: h})
			}
		}
		h++
	})
	for i, robots := range allRobots {
		if len(trees) <= i {
			trees = append(trees, make([]TreeNode, len(robots)))
		}
		for j, robot := range robots {
			trees[i][j] = *buildTree(robot, &grids[i])
		}
	}
	product := 1
	for _, region := range trees {
		sum := 0
		for _, field := range region {
			sum += bfs(&field)
		}
		product *= sum
	}
	fmt.Println(product)
}

func buildTree(root Vec2i, field *[][]rune) *TreeNode {
	rootNode := &TreeNode{root, robot, nil, make([]*TreeNode, 0)}
	seen := map[Vec2i]bool{root: true}
	queue := []*TreeNode{rootNode}
	for len(queue) != 0 {
		curr, _ := shared.PopFront(&queue)
		for _, dir := range directions {
			newPos := curr.pos.Add(dir)
			val, outside := shared.AccessSafely(field, newPos)
			if outside {
				continue
			}
			_, already := seen[newPos]
			if already {
				continue
			}
			if val == '#' {
				continue
			}
			seen[newPos] = true
			child := &TreeNode{newPos, runeToTile(val), curr, make([]*TreeNode, 0)}
			curr.next = append(curr.next, child)
			queue = append(queue, child)
		}
	}
	return rootNode
}

type bfsNode struct {
	visited bool
	length  int
	node    *TreeNode
}

func bfs(root *TreeNode) (length int) {
	queue := make([]bfsNode, 0, 8)
	bfsRoot := bfsNode{true, 0, root}
	queue = append(queue, bfsRoot)
	for len(queue) != 0 {
		v, _ := shared.PopFront(&queue)
		if (*v.node).val == shelter {
			return v.length
		}
		for _, node := range (*v.node).next {
			queue = append(queue, bfsNode{true, v.length + 1, node})
		}
	}
	return -1
}
