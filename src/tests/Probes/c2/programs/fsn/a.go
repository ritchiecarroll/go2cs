package main

import (
	"fmt"
	"os"
)

func mk(fi os.FileInfo) (string, os.FileMode) { return fi.Name(), fi.Mode() & os.ModeDir }

func main() {
	others()
	fi, err := os.Stat(".")
	if err != nil {
		panic(err)
	}
	n, m := mk(fi)
	f := newFS("r")
	fmt.Println(n, m, f.root, f.open("x"), f)
}
