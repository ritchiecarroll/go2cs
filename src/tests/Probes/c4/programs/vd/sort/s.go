package sort

import "net/http"

type config struct {
	http.ResponseWriter
	error
}
type Registry struct{ config }
