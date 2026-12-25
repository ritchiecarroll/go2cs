package lib

import (
	"net/http"
	"net/url"
)

type store struct {
	http.Server
	U url.URL
	N int
}
type App store
