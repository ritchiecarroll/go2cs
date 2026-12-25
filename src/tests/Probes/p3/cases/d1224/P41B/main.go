// A function, not a type, named as a package that the program reaches through another one.
package main

import (
	"fmt"
	"os"
)

func fs() string { return "fs" }

func mode(fi os.FileInfo) os.FileMode { return fi.Mode() & os.ModeDir }

func main() {
	fi, _ := os.Stat(".")
	var info os.FileInfo = fi
	fmt.Println(1, fs(), mode(info), info.IsDir())
}
