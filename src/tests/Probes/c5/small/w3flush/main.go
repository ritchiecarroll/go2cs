package main

import (
	"bufio"
	"fmt"
	"os"
)

func f(x int) (res int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprintf(w, "[%d]", x)
	return x / (x - 1), nil
}

func g() (res int) {
	defer func() { res++ }()
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	w.WriteString("g")
	return 1
}

func main() { fmt.Println(f(3)); fmt.Println(f(1)); fmt.Println(g()) }
