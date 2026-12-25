package main

import (
	"compress/gzip"
	"fmt"
	"os"
)

type compress struct{ level int }

type zipped struct {
	*gzip.Writer
	compress
}

func main() {
	z := zipped{gzip.NewWriter(os.Stderr), compress{9}}
	fmt.Println(z.level, z.Name == "")
}
