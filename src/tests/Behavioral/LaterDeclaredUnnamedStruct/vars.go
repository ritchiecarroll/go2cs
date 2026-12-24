package main

import "LaterDeclaredUnnamedStruct/lib"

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

var late = struct {
	namer
	sizer
}{item{10}, item{11}}

var tick = struct{ *counter }{&counter{}}

var far = struct {
	lib.Namer
	lib.Sizer
	id int
}{lib.Item{N: 7}, lib.Item{N: 8}, 9}
