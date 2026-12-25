package main

import "fmt"

type sizer[T any] interface{ size() int }

type file struct{ n int }

func (f *file) size() int { return f.n }

func self[T sizer[T]](x T) []T   { fmt.Println(x.size()); return []T{x} }
func other[T sizer[int]](x T) []T { fmt.Println(x.size()); return []T{x} }

func main() {
	self(&file{1})
	other(&file{2})
}
