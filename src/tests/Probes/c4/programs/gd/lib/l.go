package lib

import (
	"example.com/gd/mid"
	"example.com/gd/store/sub"
)

type store struct {
	mid.M
	sub.F
	E sub.E
}
type App store
