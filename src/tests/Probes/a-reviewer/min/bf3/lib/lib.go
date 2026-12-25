package lib

import "fmt"

type StringerInt interface {
	~int64
	String() string
}

func Tag[T StringerInt](v T) string { return v.String() + "/" + fmt.Sprint(int64(v)+1) }
