package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	m := make(map[int]int)
	var kvs []KV
	fmt.Println("GO!")
	for input.Scan() {
		line := input.Text()
		val, _ := strconv.Atoi(line)
		m[val] = m[val] + 1
	}
	for k, v := range m {
		kvs = append(kvs, KV{k, v})
	}

	slices.SortFunc(kvs, func(a, b KV) int {
		return b.value - a.value
	})
	fmt.Println(kvs[0].key * kvs[1].key * kvs[2].key)
	fmt.Println(kvs[len(kvs)-1].key * kvs[len(kvs)-2].key * kvs[len(kvs)-3].key)
}

type KV struct {
	key   int
	value int
}
