package main

import (
	"aoc26/shared"
	"fmt"
	"regexp"
	"strconv"
)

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
}

func main() {
	arr := make([]instruction, 0, 256)
	stack := make(shared.Stack[instruction], 0, 256)
	startingRange := valRange{}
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
