package main

import (
	"aoc26/shared"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type From struct {
	name, from string
	dist       shared.Vec2i
}

type Halfway struct {
	name, start, end string
}

func main() {
	known := make(map[string]shared.Vec2i)
	between := make([]Halfway, 0, 256)
	from := make([]From, 0, 256)
	regKnown, _ := regexp.Compile(`(?P<name>\w+) is at (?P<x>\d+),(?P<y>\d+)`)
	regBetween, _ := regexp.Compile(`(?P<name>\w+) is between (?P<from>\w+) and (?P<to>\w+)`)
	regFrom, _ := regexp.Compile(`(?P<name>\w+) is (?P<x>[-+]\d+),(?P<y>[-+]+\d+) from (?P<from>\w+)`)

	// Part 2: every statement also becomes a linear constraint for the solver.
	smt := newSmt()

	shared.Reader(func(s string) {
		matchKnown := regKnown.FindStringSubmatch(s)
		if len(matchKnown) > 0 {
			x, _ := strconv.Atoi(matchKnown[regKnown.SubexpIndex("x")])
			y, _ := strconv.Atoi(matchKnown[regKnown.SubexpIndex("y")])
			name := matchKnown[regKnown.SubexpIndex("name")]
			known[name] = shared.Vec2i{x, y}
			smt.at(name, shared.Vec2i{x, y})
			return
		}
		matchBetween := regBetween.FindStringSubmatch(s)
		if len(matchBetween) > 0 {
			h := Halfway{
				matchBetween[regBetween.SubexpIndex("name")],
				matchBetween[regBetween.SubexpIndex("from")],
				matchBetween[regBetween.SubexpIndex("to")],
			}
			between = append(between, h)
			smt.between(h)
			return
		}
		matchFrom := regFrom.FindStringSubmatch(s)
		if len(matchFrom) > 0 {
			x, _ := strconv.Atoi(matchFrom[regFrom.SubexpIndex("x")])
			y, _ := strconv.Atoi(matchFrom[regFrom.SubexpIndex("y")])
			f := From{
				matchFrom[regFrom.SubexpIndex("name")],
				matchFrom[regFrom.SubexpIndex("from")],
				shared.Vec2i{x, y},
			}
			from = append(from, f)
			smt.from(f)
			return
		}
		panic("Couldn't parse " + s)
	})

	lastLength := len(from) + len(between)
	previous := 0
	for lastLength != previous {
		previous = lastLength
		for i, v := range from {
			if point, ok := known[v.from]; ok {
				newVec := point.Add(v.dist)
				known[v.name] = newVec
				from = append(from[:i], from[i+1:]...)
				break
			}
		}
		for i, v := range between {
			from, val1 := known[v.start]
			to, val2 := known[v.end]
			if val1 && val2 {
				newVec := to.Sub(from)
				known[v.name] = from.Add(newVec.Half())
				between = append(between[:i], between[i+1:]...)
				break
			}
		}
		lastLength = len(from) + len(between)
	}

	fmt.Println(known["SHOVEL"].String())

	x := smt.solve("X")
	fmt.Println(x.String())
}

// Smt collects the puzzle statements as linear constraints (SMT-LIB 2) and
// hands them to the z3 binary. Every name gets two Real variables, n_x and n_y.
// Reals (exact rationals in z3) instead of Ints, because some helper points
// sit exactly between two points with an odd coordinate sum, i.e. on .5 –
// over the integers the system would be unsatisfiable.
type Smt struct {
	declared map[string]bool
	decls    strings.Builder
	asserts  strings.Builder
}

func newSmt() *Smt {
	return &Smt{declared: make(map[string]bool)}
}

func (s *Smt) v(name, axis string) string {
	if !s.declared[name] {
		s.declared[name] = true
		fmt.Fprintf(&s.decls, "(declare-const %s_x Real)\n(declare-const %s_y Real)\n", "p_"+name, "p_"+name)
	}
	return "p_" + name + "_" + axis
}

func smtInt(i int) string {
	if i < 0 {
		return fmt.Sprintf("(- %d.0)", -i)
	}
	return strconv.Itoa(i) + ".0"
}

// "A is at x,y"
func (s *Smt) at(name string, p shared.Vec2i) {
	fmt.Fprintf(&s.asserts, "(assert (= %s %s))\n", s.v(name, "x"), smtInt(p.X))
	fmt.Fprintf(&s.asserts, "(assert (= %s %s))\n", s.v(name, "y"), smtInt(p.Y))
}

// "A is between B and C": A is the midpoint, i.e. 2A = B + C
func (s *Smt) between(h Halfway) {
	for _, a := range []string{"x", "y"} {
		fmt.Fprintf(&s.asserts, "(assert (= (* 2.0 %s) (+ %s %s)))\n", s.v(h.name, a), s.v(h.start, a), s.v(h.end, a))
	}
}

// "A is dx,dy from B": A = B + d
func (s *Smt) from(f From) {
	fmt.Fprintf(&s.asserts, "(assert (= %s (+ %s %s)))\n", s.v(f.name, "x"), s.v(f.from, "x"), smtInt(f.dist.X))
	fmt.Fprintf(&s.asserts, "(assert (= %s (+ %s %s)))\n", s.v(f.name, "y"), s.v(f.from, "y"), smtInt(f.dist.Y))
}

// z3Path is the z3 executable; on linux/amd64 builds it is replaced by the
// embedded static binary (z3_embed_linux_amd64.go).
var z3Path = "z3"

func (s *Smt) run(script string) string {
	cmd := exec.Command(z3Path, "-in", "-smt2")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		panic("z3 failed: " + err.Error())
	}
	return string(out)
}

func (s *Smt) solve(name string) shared.Vec2i {
	vx, vy := s.v(name, "x"), s.v(name, "y")
	base := "(set-logic QF_LRA)\n" + s.decls.String() + s.asserts.String()

	out := s.run(base + fmt.Sprintf("(check-sat)\n(get-value (%s %s))\n", vx, vy))
	if !strings.HasPrefix(out, "sat") {
		panic("constraints not satisfiable: " + out)
	}
	values := make(map[string]int)
	// values look like "11427.0" or "(- 11427.0)"; X must land on a whole number
	reg := regexp.MustCompile(`\((\w+) (\(- (\d+)\.0\)|(\d+)\.0)\)`)
	for _, m := range reg.FindAllStringSubmatch(out, -1) {
		if m[3] != "" {
			n, _ := strconv.Atoi(m[3])
			values[m[1]] = -n
		} else {
			values[m[1]], _ = strconv.Atoi(m[4])
		}
	}
	res := shared.Vec2i{values[vx], values[vy]}
	return res
}
