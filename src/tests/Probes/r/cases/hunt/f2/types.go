package main

type namer interface{ Name() string }

type sizer interface{ Size() int }

type both interface {
	namer
	sizer
}

var nop = struct {
	namer
	sizer
}{item{1}, item{2}}

type output struct {
	both
	id int
}
