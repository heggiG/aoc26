package main

import (
	"aoc26/shared"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

const inf int64 = 1_000_000_000_000_000_000

type operation int

const (
	plus operation = iota
	minus
)

type condition struct {
	accGreater bool
	val        int64
}

type instruction struct {
	value     int64
	operation operation
	condition *condition
}

type valRange struct {
	low, high int64
	amount    int64
}

func main() {
	arr := make([]instruction, 0, 256)
	stack := make(shared.Stack[instruction], 0, 256)
	startingRange := valRange{-inf, inf, 1}
	ranges := []*valRange{&startingRange}
	var acc int64 = 2026
	reg := regexp.MustCompile(
		`acc = ((acc \+ (?P<val>[-]?\d+))|((?P<val2>[-]?\d+) - acc))( if acc (?P<greater>[<>]) (?P<greaterVal>[-]?\d+))?`)

	shared.Reader(func(s string) {
		if !reg.MatchString(s) {
			panic("Failed to parse " + s)
		}
		inst := instruction{}
		inst.condition = nil
		match := reg.FindStringSubmatch(s)
		case1 := reg.SubexpIndex("val")
		case2 := reg.SubexpIndex("val2")
		cond := reg.SubexpIndex("greater")
		if match[case1] != "" {
			inst.operation = plus
			val, _ := strconv.ParseInt(match[reg.SubexpIndex("val")], 10, 64)
			inst.value = val
		} else if match[case2] != "" {
			val, _ := strconv.ParseInt(match[reg.SubexpIndex("val2")], 10, 64)
			inst.operation = minus
			inst.value = val
		}
		if match[cond] != "" {
			condit := condition{}
			if match[cond] == ">" {
				condit.accGreater = true
			} else {
				condit.accGreater = false
			}
			val, _ := strconv.ParseInt(match[reg.SubexpIndex("greaterVal")], 10, 64)
			condit.val = val
			inst.condition = &condit
		}
		arr = append(arr, inst)
		shared.Push(inst, &stack)
	})
	for _, current := range arr {
		if current.condition != nil {
			if (*current.condition).accGreater && acc <= (*current.condition).val {
				continue
			} else if !((*current.condition).accGreater) && acc >= (*current.condition).val {
				continue
			}
		}
		if current.operation == plus {
			acc += current.value
		} else {
			acc = current.value - acc
		}
	}
	fmt.Println(acc)
	for _, current := range arr {
		touched := make([]*valRange, 0, len(ranges))
		untouched := make([]*valRange, 0, len(ranges))

		for _, rang := range ranges {
			if current.condition == nil {
				touched = append(touched, rang)
				continue
			}
			val := current.condition.val
			var hit, keep valRange
			if current.condition.accGreater {
				hit = valRange{max(rang.low, val+1), rang.high, rang.amount}
				keep = valRange{rang.low, min(rang.high, val), rang.amount}
			} else {
				hit = valRange{rang.low, min(rang.high, val-1), rang.amount}
				keep = valRange{max(rang.low, val), rang.high, rang.amount}
			}
			if hit.low <= hit.high {
				touched = append(touched, &hit)
			}
			if keep.low <= keep.high {
				untouched = append(untouched, &keep)
			}
		}

		for _, rang := range touched {
			if current.operation == plus {
				rang.low += current.value
				rang.high += current.value
			} else {
				rang.low, rang.high = current.value-rang.high, current.value-rang.low
			}
		}

		ranges = normalize(append(untouched, touched...))
	}

	var count int64
	for _, rang := range ranges {
		if rang.low <= 2026 && 2026 <= rang.high {
			count += rang.amount
		}
	}
	fmt.Println(count)
}

func normalize(ranges []*valRange) []*valRange {
	events := make(map[int64]int64)
	for _, rang := range ranges {
		events[rang.low] += rang.amount
		events[rang.high+1] -= rang.amount
	}
	positions := make([]int64, 0, len(events))
	for pos := range events {
		positions = append(positions, pos)
	}
	slices.Sort(positions)

	result := make([]*valRange, 0, len(positions))
	var current int64
	for i := 0; i < len(positions)-1; i++ {
		current += events[positions[i]]
		if current != 0 {
			result = append(result, &valRange{positions[i], positions[i+1] - 1, current})
		}
	}
	return result
}

func constToString(i operation) string {
	switch i {
	case plus:
		return "+"
	case minus:
		return "-"
	default:
		panic("")
	}
}
