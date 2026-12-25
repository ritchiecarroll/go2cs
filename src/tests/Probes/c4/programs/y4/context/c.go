package context

import (
	"io/fs"
	"bytes"
	"net/http"
	"sync"
)

type Store struct {
	http.Handler
	bytes.Buffer
	sync.Locker
	fs.FileInfo
	N int
}
