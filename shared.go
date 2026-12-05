package main

import (
	"bufio"
	"fmt"
	"os"
)

func Reader(f func(string)) {
	input := bufio.NewScanner(os.Stdin)
	fmt.Println("GO!")
	for input.Scan() {
		f(input.Text())
	}
}
