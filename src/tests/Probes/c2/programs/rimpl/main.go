package main

import (
	"fmt"
	"reflect"
)

type Reader interface{ Read() string }

type Source interface{ Read() string }

type Wide interface {
	Read() string
	Close() string
}

type disk struct{}

func (disk) Read() string { return "" }

func main() {
	r, s, w := reflect.TypeFor[Reader](), reflect.TypeFor[Source](), reflect.TypeFor[Wide]()
	fmt.Println(r.Implements(s), r.AssignableTo(s), r.ConvertibleTo(s))
	fmt.Println(w.Implements(s), w.AssignableTo(s), w.ConvertibleTo(s))
	fmt.Println(s.Implements(w), r.Implements(r))
	fmt.Println(reflect.TypeFor[disk]().Implements(s))
	fmt.Println(reflect.TypeFor[error]().Implements(reflect.TypeFor[interface{ Error() string }]()))
}
