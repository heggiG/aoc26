package main

import (
	"aoc26/shared"
	"container/heap"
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

	total := 1
	for i, robots := range allRobots {
		total *= minInstructions(robots, &grids[i])
	}
	fmt.Println(total)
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

const maxRobots = 12

// array instead of slice, so it can be used as a map key
type state [maxRobots]Vec2i

type queueItem struct {
	estimate int
	steps    int
	robots   state
}

type priorityQueue []queueItem

func (pq priorityQueue) Len() int {
	return len(pq)
}

func (pq priorityQueue) Less(i, j int) bool {
	return pq[i].estimate < pq[j].estimate
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *priorityQueue) Push(x any) {
	*pq = append(*pq, x.(queueItem))
}

func (pq *priorityQueue) Pop() any {
	old := *pq
	item := old[len(old)-1]
	*pq = old[:len(old)-1]
	return item
}

func shelterDistances(field *[][]rune) map[Vec2i]int {
	dist := make(map[Vec2i]int)
	queue := make([]Vec2i, 0, 8)
	for y, row := range *field {
		for x, char := range row {
			if char == 'S' {
				pos := Vec2i{X: x, Y: y}
				dist[pos] = 0
				queue = append(queue, pos)
			}
		}
	}
	for len(queue) != 0 {
		curr, _ := shared.PopFront(&queue)
		for _, dir := range directions {
			newPos := curr.Add(dir)
			val, outside := shared.AccessSafely(field, newPos)
			if outside || val == '#' {
				continue
			}
			_, already := dist[newPos]
			if already {
				continue
			}
			dist[newPos] = dist[curr] + 1
			queue = append(queue, newPos)
		}
	}
	return dist
}

func move(pos Vec2i, dir Vec2i, field *[][]rune) Vec2i {
	newPos := pos.Add(dir)
	val, outside := shared.AccessSafely(field, newPos)
	if outside || val == '#' {
		return pos
	}
	return newPos
}

// every instruction moves a robot at most one step closer,
// so the farthest robot is a lower bound for the remaining instructions
func farthestFromShelter(robots state, n int, dist map[Vec2i]int) int {
	farthest := 0
	for _, pos := range robots[:n] {
		farthest = max(farthest, dist[pos])
	}
	return farthest
}

func minInstructions(robots []Vec2i, field *[][]rune) int {
	if len(robots) > maxRobots {
		panic("Too many robots in group")
	}
	n := len(robots)
	dist := shelterDistances(field)
	var start state
	copy(start[:], robots)
	costs := map[state]int{start: 0}
	pq := &priorityQueue{{farthestFromShelter(start, n, dist), 0, start}}
	for pq.Len() != 0 {
		curr := heap.Pop(pq).(queueItem)
		if curr.steps > costs[curr.robots] {
			continue
		}
		if farthestFromShelter(curr.robots, n, dist) == 0 {
			return curr.steps
		}
		for _, dir := range directions {
			var next state
			for i, pos := range curr.robots[:n] {
				next[i] = move(pos, dir, field)
			}
			cost, known := costs[next]
			if known && cost <= curr.steps+1 {
				continue
			}
			costs[next] = curr.steps + 1
			heap.Push(pq, queueItem{curr.steps + 1 + farthestFromShelter(next, n, dist), curr.steps + 1, next})
		}
	}
	panic("No solution for group")
}
