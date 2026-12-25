package main

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
)

type store struct {
	http.Handler
	fs.FileInfo
}

func main() { fmt.Println(store{}.FileInfo == nil, io.EOF) }
