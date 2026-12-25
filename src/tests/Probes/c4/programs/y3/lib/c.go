package lib

import (
	"io/fs"
	"net/http"
)

type Store struct {
	http.Handler
	fs.FileInfo
	N int
}
