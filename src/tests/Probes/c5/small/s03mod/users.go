package main

import (
	"strings"

	"example.com/s03mod/shape"
)

type user struct {
	name string
	age  int
	home shape.Point
}

func (u user) Key() string { return strings.ToLower(u.name) }

type tile struct {
	shape.Rect
	cost int
	tags map[string]struct{}
}

func (t tile) Key() int           { return t.cost }
func (t tile) Perimeter() float64 { return -t.Rect.Perimeter() }

var order []string

var x = track("x", y+1)
var y = track("y", z*2)
var z = track("z", 3)

func track(n string, v int) int { order = append(order, n); return v }
