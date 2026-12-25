package main

import (
	"io/fs"
	"bytes"
	"sync"
	"net/http"
)

type store struct {
	http.Handler
	bytes.Buffer
	sync.Locker
	fs.FileInfo
	N int
}

type App store
type opt struct{ store }

func main() { println(store{}.N) }
