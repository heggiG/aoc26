package main

import (
	"bufio"
	"os"
)

func Reader(f func(string)) {
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		f(input.Text())
	}
}
