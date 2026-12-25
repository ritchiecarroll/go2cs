package main

import (
	"fmt"
	"tsw/inner"
)

type L = interface{ Message() string }

type A = inner.M

type note struct{ s string }

func (n *note) Message() string { return n.s }

func k1(v any) string {
	switch v := v.(type) {
	case inner.M:
		return "M " + v.Message()
	}
	return "other"
}

func k2(v any) string {
	switch v := v.(type) {
	case L:
		return "L " + v.Message()
	}
	return "other"
}

func k3(v any) string {
	switch v := v.(type) {
	case A:
		return "A " + v.Message()
	}
	return "other"
}

func main() {
	fmt.Println(k1(&note{"x"}), k2(&note{"y"}), k3(&note{"z"}), k1(3), k2(4), k3(5))
	_, ok := any(&note{}).(A)
	fmt.Println(ok)
}
