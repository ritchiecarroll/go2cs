package main

import (
	"net/http"
	"net/url"
)

type store struct {
	http.Server
	U url.URL
	H http.Header
}
type App store

func main() { println(App{}.U.Host) }
