package main

import (
	"aoc26/shared"
	"container/heap"
	"fmt"
	"math"
	"regexp"
	"strings"
)

const recursion_amount int = 8

type cardinal int8

const (
	west cardinal = iota
	north
	east
	south
)

type path struct {
	exits []cardinal
}

// exit ist ein Ausgang, der von einem Eingang aus erreichbar ist.
type exit struct {
	to   cardinal
	dist int
}

type room struct {
	id    string
	exits [4][]exit // Index ist der Eingang (west, north, east, south)
}

func main() {
	rooms := make(map[string]*room)
	recursionTemplates := make(map[string][]string)
	currRoom := ""
	namePattern := regexp.MustCompile(`^Room "(?P<name>\w)":$`)
	emptyLine := 0
	var arr []string
	shared.Reader(func(s string) {
		if currRoom == "" {
			if match := namePattern.FindStringSubmatch(s); match != nil {
				currRoom = match[namePattern.SubexpIndex("name")]
				return
			}
		}
		if strings.TrimSpace(s) == "" && emptyLine == 0 {
			arr = *new([]string)
			emptyLine++
			return
		}
		if strings.TrimSpace(s) != "" && (emptyLine == 1 || emptyLine == 2) {
			arr = append(arr, s)
		}
		if strings.TrimSpace(s) == "" && emptyLine == 1 {
			recursionTemplates[currRoom] = arr
			arr = make([]string, 0, 15)
			emptyLine += 1
			return
		}
		if strings.TrimSpace(s) == "" && emptyLine == 2 {
			rooms[currRoom] = parseRoom(currRoom, arr)
			emptyLine++
			return
		}
		if emptyLine == 3 {
			currRoom = ""
			emptyLine = 0
			return
		}
	})
	if emptyLine == 2 {
		rooms[currRoom] = parseRoom(currRoom, arr)
	}

	var mats [256]matrix
	templates := make(map[byte][]string)
	for id, r := range rooms {
		mats[id[0]] = toMatrix(r)
		templates[id[0]] = recursionTemplates[id]
	}
	violations := 0
	for range recursion_amount {
		var v int
		mats, v = expand(templates, &mats)
		violations += v
	}
	if violations > 0 {
		fmt.Println("Warnung: tote-Tür-Annahme", violations, "mal verletzt")
	}

	t := templates['T']
	n := len(t)
	sources := make([]int, n)
	for r := range n {
		sources[r] = node(n, r, 0, west)
	}
	dist := dijkstra(t, &mats, sources)
	best := inf
	for r := range n {
		best = min(best, dist[node(n, r, n-1, east)])
	}
	fmt.Println(best - 1)
}

const inf = math.MaxInt64 / 4

// matrix enthält die kürzesten Wege zwischen den vier mittleren Türen eines
// Blocks, gezählt in Punkten (Start- und Zielfeld eingeschlossen), inf wenn
// unerreichbar.
type matrix [4][4]int

func toMatrix(r *room) (m matrix) {
	for from := range m {
		for to := range m[from] {
			m[from][to] = inf
		}
		for _, e := range r.exits[from] {
			m[from][e.to] = e.dist
		}
	}
	return m
}

var offsets = [4]shared.Vec2i{west: {X: -1}, north: {Y: -1}, east: {X: 1}, south: {Y: 1}}

func node(n, r, c int, door cardinal) int {
	return (r*n+c)*4 + int(door)
}

func expand(templates map[byte][]string, mats *[256]matrix) (next [256]matrix, violations int) {
	for id, t := range templates {
		n := len(t)
		mid := n / 2
		for i := range n {
			if i == mid {
				continue
			}
			for _, edge := range [4]struct {
				r, c int
				door cardinal
			}{{i, 0, west}, {0, i, north}, {i, n - 1, east}, {n - 1, i, south}} {
				for _, d := range mats[t[edge.r][edge.c]][edge.door] {
					if d < inf {
						violations++
						break
					}
				}
			}
		}

		doors := [4]int{
			west:  node(n, mid, 0, west),
			north: node(n, 0, mid, north),
			east:  node(n, mid, n-1, east),
			south: node(n, n-1, mid, south),
		}
		for from := range doors {
			dist := dijkstra(t, mats, []int{doors[from]})
			for to := range doors {
				next[id][from][to] = inf
				if to != from {
					next[id][from][to] = dist[doors[to]]
				}
			}
		}
	}
	return next, violations
}

func dijkstra(t []string, mats *[256]matrix, sources []int) []int {
	n := len(t)
	dist := make([]int, n*n*4)
	for i := range dist {
		dist[i] = inf
	}
	pq := &queue{}
	for _, s := range sources {
		dist[s] = 1
		heap.Push(pq, item{1, s})
	}
	relax := func(v, d int) {
		if d < dist[v] {
			dist[v] = d
			heap.Push(pq, item{d, v})
		}
	}
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(item)
		if cur.dist > dist[cur.node] {
			continue
		}
		cell, door := cur.node/4, cardinal(cur.node%4)
		r, c := cell/n, cell%n
		m := &mats[t[r][c]]
		for to := range cardinal(4) {
			if to != door && m[door][to] < inf {
				relax(node(n, r, c, to), cur.dist+m[door][to]-1)
			}
		}
		nr, nc := r+offsets[door].Y, c+offsets[door].X
		if nr >= 0 && nc >= 0 && nr < n && nc < n {
			relax(node(n, nr, nc, (door+2)%4), cur.dist+1)
		}
	}
	return dist
}

type item struct{ dist, node int }
type queue []item

func (q queue) Len() int {
	return len(q)
}

func (q queue) Less(i, j int) bool {
	return q[i].dist < q[j].dist
}

func (q queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
}

func (q *queue) Push(x any) {
	*q = append(*q, x.(item))
}

func (q *queue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

func parseRoom(id string, grid []string) *room {
	h, w := len(grid), len(grid[0])
	doors := [4]shared.Vec2i{
		west:  {X: 0, Y: h / 2},
		north: {X: w / 2, Y: 0},
		east:  {X: w - 1, Y: h / 2},
		south: {X: w / 2, Y: h - 1},
	}

	r := &room{id: id}
	for from, start := range doors {
		if grid[start.Y][start.X] != '.' {
			continue
		}
		dist := bfs(grid, start)
		for to, goal := range doors {
			if to == from {
				continue
			}
			if d := dist[goal.Y*w+goal.X]; d >= 0 {
				r.exits[from] = append(r.exits[from], exit{to: cardinal(to), dist: d + 1})
			}
		}
	}
	return r
}

func bfs(grid []string, start shared.Vec2i) []int {
	h, w := len(grid), len(grid[0])
	dist := make([]int, h*w)
	for i := range dist {
		dist[i] = -1
	}
	dist[start.Y*w+start.X] = 0

	dirs := [4]shared.Vec2i{{X: -1}, {Y: -1}, {X: 1}, {Y: 1}}
	queue := []shared.Vec2i{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			next := cur.Add(d)
			if next.X < 0 || next.Y < 0 || next.X >= w || next.Y >= h {
				continue
			}
			if grid[next.Y][next.X] != '.' || dist[next.Y*w+next.X] >= 0 {
				continue
			}
			dist[next.Y*w+next.X] = dist[cur.Y*w+cur.X] + 1
			queue = append(queue, next)
		}
	}
	return dist
}
