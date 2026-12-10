package main

import (
	"aoc26/shared"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type pt struct{ x, y int64 }

func main() {
	lights := make(map[int]map[int]int)
	coords := make(map[int]pt)
	seen := make(map[int]int)

	shared.Reader(func(s string) {
		splitted := strings.Split(s, "-")
		connections := strings.Split(splitted[1], ",")
		id, _ := strconv.Atoi(splitted[0])
		for _, v := range connections {
			con, _ := strconv.Atoi(v)
			if lights[id] == nil {
				lights[id] = make(map[int]int)
			}
			lights[id][con] = 1
			if lights[con] == nil {
				lights[con] = make(map[int]int)
			}
			lights[con][id] = 1
		}
	})

	var foundCorner int
	for k, v := range lights {
		if len(v) == 2 {
			foundCorner = k
			break
		}
	}

	coords[foundCorner] = pt{0, 0}
	seen[foundCorner] = 1

	pos := embedGrid(copyMap(lights), foundCorner)
	for id, p := range pos {
		coords[id] = pt{p.x, p.y}
		seen[id] = 1
	}

	t1, t2, t3 := pt{47, 30}, pt{29, 59}, pt{56, 35}
	res, _ := transformPoint(pos[1], pos[2], pos[3], t1, t2, t3, pos[2026])

	marked := make([]int, 0, 32)
	for len(lights) > 1 {
		marked = marked[:0]
		for k, v := range lights {
			if len(v) <= 2 {
				if len(lights) == 1 {
					break
				}
				marked = append(marked, k)
			}
		}
		for _, m := range marked {
			for l, _ := range lights[m] {
				delete(lights[l], m)
			}
			delete(lights, m)
		}
	}
	var part1 int
	for k, _ := range lights {
		part1 = k
	}
	fmt.Printf("%d %d,%d\n", part1, res.x, res.y)
}

func embedGrid(adj map[int]map[int]int, start int) map[int]pt {
	pos := make(map[int]pt)
	occ := make(map[pt]int)
	place := func(id int, p pt) { pos[id] = p; occ[p] = id }

	nb := make([]int, 0, 2)
	for k := range adj[start] {
		nb = append(nb, k)
	}
	sort.Ints(nb)
	place(start, pt{0, 0})
	place(nb[0], pt{1, 0})
	place(nb[1], pt{0, 1})

	shareSquare := func(a, b, except int) bool {
		for k := range adj[a] {
			if k != except && adj[b][k] == 1 {
				return true
			}
		}
		return false
	}

	dirs := [4]pt{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for changed := true; changed; {
		changed = false
		for w := range adj {
			if _, ok := pos[w]; ok {
				continue
			}
			var cands []pt
			first := true
			for u := range adj[w] {
				pu, ok := pos[u]
				if !ok {
					continue
				}
				local := make([]pt, 0, 4)
				for _, d := range dirs {
					c := pt{pu.x + d.x, pu.y + d.y}
					if _, taken := occ[c]; taken {
						continue
					}
					valid := true
					for x := range adj[u] {
						px, ok := pos[x]
						if !ok || x == w {
							continue
						}
						// w teilt ein Quadrat mit x, darf also nicht gegenüber von x liegen
						if c == (pt{2*pu.x - px.x, 2*pu.y - px.y}) && shareSquare(w, x, u) {
							valid = false
							break
						}
					}
					if valid {
						local = append(local, c)
					}
				}
				if first {
					cands, first = local, false
				} else {
					inter := cands[:0:0]
					for _, a := range cands {
						for _, b := range local {
							if a == b {
								inter = append(inter, a)
							}
						}
					}
					cands = inter
				}
			}
			if !first && len(cands) == 1 {
				place(w, cands[0])
				changed = true
			}
		}
	}
	return pos
}

func transformPoint(p1, p2, p3, t1, t2, t3, q pt) (pt, bool) {
	ux, uy := p2.x-p1.x, p2.y-p1.y
	vx, vy := p3.x-p1.x, p3.y-p1.y
	det := ux*vy - vx*uy
	if det == 0 {
		return pt{}, false
	}
	dx, dy := q.x-p1.x, q.y-p1.y
	a := vy*dx - vx*dy
	b := -uy*dx + ux*dy
	nux, nuy := t2.x-t1.x, t2.y-t1.y
	nvx, nvy := t3.x-t1.x, t3.y-t1.y
	rx := nux*a + nvx*b
	ry := nuy*a + nvy*b
	if rx%det != 0 || ry%det != 0 {
		return pt{}, false
	}
	return pt{t1.x + rx/det, t1.y + ry/det}, true
}

func copyMap(src map[int]map[int]int) map[int]map[int]int {
	ret := make(map[int]map[int]int)
	for k, v := range src {
		if ret[k] == nil {
			ret[k] = make(map[int]int)
		}
		for k1, _ := range v {
			ret[k][k1] = 1
		}
	}
	return ret
}
