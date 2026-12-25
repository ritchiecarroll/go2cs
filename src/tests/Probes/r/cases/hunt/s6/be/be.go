package be

import "os"

type Info struct{ N int }

type Backend interface {
	Name() string
	Load(rd os.FileInfo) error
}
