package api

import "gokprobe/meta"

type Pod struct {
	meta.TypeMeta
	Name string
}
