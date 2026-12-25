package lib

import (
	"net"
	"net/http"
	"net/url"
)

type store struct {
	net.TCPAddr
	http.Server
	U *url.URL
	N int
}
type App store
