package main

import (
	"aoc26/shared"
	"fmt"
	"os"
	"strings"
)

type side int

const (
	unknown side = iota // Nachbar ist noch '.'
	must                // Nachbar zeigt auf mich
	blocked             // Wand/Rand oder Nachbar zeigt nicht auf mich
)

var shapes = map[rune][4]bool{
	'|': {true, false, true, false},
	'-': {false, true, false, true},
	'L': {true, true, false, false},
	'J': {true, false, false, true},
	'7': {false, false, true, true},
	'F': {false, true, true, false},
}

var left = shared.Vec2i{-1, 0}
var up = shared.Vec2i{0, -1}
var right = shared.Vec2i{1, 0}
var down = shared.Vec2i{0, 1}

func main() {
	lines := make([]string, 0, 256)
	shared.Reader(func(s string) {
		if s != "" {
			lines = append(lines, s)
		}
	})

	part1 := totalCost(fillPossible(lines))

	s, ok := newSolver(lines)
	if !ok || !s.solve() {
		fmt.Println("Keine Lösung gefunden")
		return
	}
	board := s.board()
	fmt.Println(part1, totalCost(board))
	// if err := writeBoard(board, "day9_result.txt"); err != nil {
	// 	fmt.Println("Fehler beim Schreiben:", err)
	// }
}

func totalCost(board map[shared.Vec2i]rune) int {
	sum := 0
	for k, v := range board {
		sum += calculatePrintingCost(k, v)
	}
	return sum
}

func fillPossible(lines []string) map[shared.Vec2i]rune {
	board := make(map[shared.Vec2i]rune)
	toDo := make([]shared.Vec2i, 0, 2048)
	for row, l := range lines {
		for i, c := range l {
			if c == '#' {
				continue
			}
			board[shared.Vec2i{i, row}] = c
			if c == '.' {
				toDo = append(toDo, shared.Vec2i{i, row})
			}
		}
	}
	lastSize := 0
	for lastSize != len(toDo) {
		newToDo := make([]shared.Vec2i, 0, 1024)
		lastSize = len(toDo)
		for _, c := range toDo {
			cUp, okUp := board[c.Add(up)]
			if !okUp {
				cUp = 0
			}
			cRight, okRight := board[c.Add(right)]
			if !okRight {
				cRight = 0
			}
			cDown, okDown := board[c.Add(down)]
			if !okDown {
				cDown = 0
			}
			cLeft, okLeft := board[c.Add(left)]
			if !okLeft {
				cLeft = 0
			}
			if newSym := getPossible(cUp, cRight, cDown, cLeft); newSym != '.' {
				board[c] = newSym
			} else {
				newToDo = append(newToDo, c)
			}
		}
		toDo = newToDo
	}
	return board
}

func calculatePrintingCost(pos shared.Vec2i, char rune) int {
	if char == '0' || char == '.' {
		return 0
	}
	return getBasePrintCost(char) * (1 + (pos.Y) + ((pos.X) * 1000))
}

func getBasePrintCost(char rune) int {
	switch char {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

func sideState(n rune, pointsToMe func(rune) bool) side {
	switch {
	case n == 0:
		return blocked
	case n == '.':
		return unknown
	case pointsToMe(n):
		return must
	default:
		return blocked
	}
}

func getPossible(top, right, bottom, left rune) rune {
	s := [4]side{
		sideState(top, canConnectBottom),
		sideState(right, canConnectLeft),
		sideState(bottom, canConnectTop),
		sideState(left, canConnectRight),
	}
	var found rune = '.'
	count := 0
	for sym, e := range shapes {
		ok := true
		for i := 0; i < 4; i++ {
			if (s[i] == must && !e[i]) || (s[i] == blocked && e[i]) {
				ok = false
				break
			}
		}
		if ok {
			found = sym
			count++
		}
	}
	if count == 1 {
		return found
	}
	return '.' // noch mehrdeutig -> nächste Runde
}

func canConnectLeft(r rune) bool {
	return r != '.' && (r == '-' || r == '7' || r == 'J')
}

func canConnectTop(r rune) bool {
	return r != '.' && (r == '|' || r == 'J' || r == 'L')
}

func canConnectRight(r rune) bool {
	return r != '.' && (r == '-' || r == 'L' || r == 'F')
}

func canConnectBottom(r rune) bool {
	return r != '.' && (r == '|' || r == 'F' || r == '7')
}

type eState int8

const (
	unk eState = iota
	on
	off
)

// Richtungen in derselben Reihenfolge wie in shapes: oben, rechts, unten, links
const (
	dUp = iota
	dRight
	dDown
	dLeft
)

// Zellen werden als Index c = y*w + x gespeichert.
// Kanten: c*2 = Kante von c nach rechts, c*2+1 = Kante von c nach unten.
type solver struct {
	w, h    int
	free    []bool   // Feld ist kein '#'
	nFree   int      // Anzahl freier Felder = Länge des fertigen Rings
	edges   []eState // Zustand jeder Kante
	deg     []int    // Anzahl an-Kanten je Feld
	partner []int    // anderes Ende der Kette; nur gültig, wenn deg == 1
	onCount int      // Anzahl an-Kanten insgesamt
	trail   []trailEntry
	queue   []int // Felder, die neu geprüft werden müssen
}

// Ein Eintrag im Undo-Log: entweder eine Kante oder ein partner-Wert
type trailEntry struct {
	isPartner bool
	idx       int
	old       int
}

func newSolver(lines []string) (*solver, bool) {
	h := len(lines)
	w := len(lines[0])
	s := &solver{
		w: w, h: h,
		free:    make([]bool, w*h),
		edges:   make([]eState, w*h*2),
		deg:     make([]int, w*h),
		partner: make([]int, w*h),
	}
	for y, l := range lines {
		for x := 0; x < w; x++ {
			c := y*w + x
			s.partner[c] = c
			if x < len(l) && l[x] != '#' {
				s.free[c] = true
				s.nFree++
			}
		}
	}
	// Kanten zu '#' oder über den Rand sind von Anfang an aus
	for c := 0; c < w*h; c++ {
		if !s.free[c] || c%w == w-1 || !s.free[c+1] {
			s.edges[c*2] = off
		}
		if !s.free[c] || c/w == h-1 || !s.free[c+w] {
			s.edges[c*2+1] = off
		}
	}
	// Vorgegebene Symbole legen ihre vier Kanten fest
	for y, l := range lines {
		for x, r := range l {
			ends, ok := shapes[r]
			if !ok {
				continue
			}
			c := y*w + x
			for d := 0; d < 4; d++ {
				e := s.edgeID(c, d)
				want := off
				if ends[d] {
					want = on
				}
				if e < 0 {
					if want == on {
						return nil, false // Rohr zeigt über den Rand
					}
					continue
				}
				if !s.assign(e, want) {
					return nil, false
				}
			}
		}
	}
	for c := 0; c < w*h; c++ {
		if s.free[c] {
			s.queue = append(s.queue, c)
		}
	}
	return s, true
}

// edgeID liefert die Kante von Feld c in Richtung d, oder -1 am Rand.
func (s *solver) edgeID(c, d int) int {
	x, y := c%s.w, c/s.w
	switch d {
	case dUp:
		if y == 0 {
			return -1
		}
		return (c-s.w)*2 + 1
	case dRight:
		if x == s.w-1 {
			return -1
		}
		return c * 2
	case dDown:
		if y == s.h-1 {
			return -1
		}
		return c*2 + 1
	default: // dLeft
		if x == 0 {
			return -1
		}
		return (c - 1) * 2
	}
}

// ends liefert die beiden Felder einer Kante.
func (s *solver) ends(e int) (int, int) {
	a := e / 2
	if e%2 == 0 {
		return a, a + 1
	}
	return a, a + s.w
}

// chainEnd liefert das andere Ende der Kette, an deren Ende c liegt.
func (s *solver) chainEnd(c int) int {
	if s.deg[c] == 0 {
		return c
	}
	return s.partner[c]
}

func (s *solver) setPartner(c, p int) {
	s.trail = append(s.trail, trailEntry{true, c, s.partner[c]})
	s.partner[c] = p
}

// assign setzt Kante e auf v. Gibt false zurück, wenn das einen Widerspruch erzeugt.
func (s *solver) assign(e int, v eState) bool {
	cur := s.edges[e]
	if cur == v {
		return true
	}
	if cur != unk {
		return false
	}
	a, b := s.ends(e)
	if v == on {
		if s.deg[a] == 2 || s.deg[b] == 2 {
			return false // Feld hätte mehr als 2 Enden
		}
		ea, eb := s.chainEnd(a), s.chainEnd(b)
		if ea == b {
			// a und b sind die Enden derselben Kette: die Kante schließt einen Ring.
			// Das ist nur erlaubt, wenn der Ring dann alle freien Felder enthält.
			if s.onCount+1 != s.nFree {
				return false
			}
		} else {
			s.setPartner(ea, eb)
			s.setPartner(eb, ea)
			s.queue = append(s.queue, ea, eb)
		}
		s.deg[a]++
		s.deg[b]++
		s.onCount++
	}
	s.trail = append(s.trail, trailEntry{false, e, int(cur)})
	s.edges[e] = v
	s.queue = append(s.queue, a, b)
	return true
}

func (s *solver) undo(mark int) {
	for len(s.trail) > mark {
		t := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]
		if t.isPartner {
			s.partner[t.idx] = t.old
			continue
		}
		if s.edges[t.idx] == on {
			a, b := s.ends(t.idx)
			s.deg[a]--
			s.deg[b]--
			s.onCount--
		}
		s.edges[t.idx] = eState(t.old)
	}
}

// propagate wendet die Regeln an, bis sich nichts mehr ändert.
func (s *solver) propagate() bool {
	for len(s.queue) > 0 {
		c := s.queue[len(s.queue)-1]
		s.queue = s.queue[:len(s.queue)-1]
		if !s.free[c] {
			continue
		}
		onN, unkN := 0, 0
		var unkE [4]int
		for d := 0; d < 4; d++ {
			e := s.edgeID(c, d)
			if e < 0 {
				continue
			}
			switch s.edges[e] {
			case on:
				onN++
			case unk:
				unkE[unkN] = e
				unkN++
			}
		}
		if onN > 2 || onN+unkN < 2 {
			return false
		}
		if unkN == 0 {
			continue
		}
		switch {
		case onN == 2:
			// Feld ist fertig: alle übrigen Kanten aus
			for _, e := range unkE[:unkN] {
				if !s.assign(e, off) {
					return false
				}
			}
		case onN+unkN == 2:
			// Nur noch genau 2 Möglichkeiten: beide an
			for _, e := range unkE[:unkN] {
				if !s.assign(e, on) {
					return false
				}
			}
		case onN == 1:
			// Teilring-Regel: keine Kante zum anderen Ende der eigenen Kette,
			// außer sie schließt den einen großen Ring
			p := s.partner[c]
			for _, e := range unkE[:unkN] {
				a, b := s.ends(e)
				if (a == p || b == p) && s.onCount+1 != s.nFree {
					if !s.assign(e, off) {
						return false
					}
				}
			}
		}
	}
	return true
}

// pickEdge wählt die nächste Kante zum Raten, bevorzugt an einem Kettenende.
func (s *solver) pickEdge() int {
	fallback := -1
	for c := 0; c < s.w*s.h; c++ {
		if !s.free[c] || s.deg[c] == 2 {
			continue
		}
		for d := 0; d < 4; d++ {
			e := s.edgeID(c, d)
			if e >= 0 && s.edges[e] == unk {
				if s.deg[c] == 1 {
					return e
				}
				if fallback < 0 {
					fallback = e
				}
			}
		}
	}
	return fallback
}

func (s *solver) solve() bool {
	if !s.propagate() {
		s.queue = s.queue[:0]
		return false
	}
	e := s.pickEdge()
	if e < 0 {
		return s.isSingleLoop()
	}
	for _, v := range []eState{on, off} {
		mark := len(s.trail)
		if s.assign(e, v) && s.solve() {
			return true
		}
		s.queue = s.queue[:0]
		s.undo(mark)
	}
	return false
}

// isSingleLoop prüft, ob die an-Kanten genau einen Ring durch alle freien Felder bilden.
func (s *solver) isSingleLoop() bool {
	start := -1
	for c := 0; c < s.w*s.h; c++ {
		if s.free[c] {
			if s.deg[c] != 2 {
				return false
			}
			if start < 0 {
				start = c
			}
		}
	}
	prev, cur, steps := -1, start, 0
	for {
		next := -1
		for d := 0; d < 4; d++ {
			e := s.edgeID(cur, d)
			if e < 0 || s.edges[e] != on {
				continue
			}
			a, b := s.ends(e)
			n := a + b - cur
			if n != prev {
				next = n
				break
			}
		}
		prev, cur = cur, next
		steps++
		if cur == start {
			break
		}
	}
	return steps == s.nFree
}

// board wandelt die Kanten wieder in Symbole um.
func (s *solver) board() map[shared.Vec2i]rune {
	b := make(map[shared.Vec2i]rune)
	for c := 0; c < s.w*s.h; c++ {
		if !s.free[c] {
			continue
		}
		var has [4]bool
		for d := 0; d < 4; d++ {
			e := s.edgeID(c, d)
			has[d] = e >= 0 && s.edges[e] == on
		}
		sym := '.'
		for r, ends := range shapes {
			if ends == has {
				sym = r
				break
			}
		}
		b[shared.Vec2i{c % s.w, c / s.w}] = sym
	}
	return b
}

// writeBoard schreibt das Board als Textgitter in die Datei filename.
// Positionen, die nicht in der Map stehen (die '#'-Felder), werden als '#' ausgegeben.
func writeBoard(board map[shared.Vec2i]rune, filename string) error {
	maxX, maxY := -1, -1
	for p := range board {
		maxX = max(maxX, p.X)
		maxY = max(maxY, p.Y)
	}
	var sb strings.Builder
	for y := 0; y <= maxY; y++ {
		for x := 0; x <= maxX; x++ {
			if r, ok := board[shared.Vec2i{x, y}]; ok {
				sb.WriteRune(getDrawingCharacter(r))
			} else {
				sb.WriteRune('#')
			}
		}
		sb.WriteByte('\n')
	}
	return os.WriteFile(filename, []byte(sb.String()), 0o644)
}

func getDrawingCharacter(c rune) (box rune) {
	switch c {
	case '7':
		return '┓'
	case 'L':
		return '┗'
	case 'F':
		return '┏'
	case 'J':
		return '┛'
	case '-':
		return '━'
	case '|':
		return '┃'
	default:
		return c
	}
}
