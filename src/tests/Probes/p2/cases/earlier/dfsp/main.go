package main

import "fmt"

type versioned interface {
	GetResourceVersion() string
	SetResourceVersion(string)
}

func main() {
	var l List
	var v versioned = &l
	v.SetResourceVersion("42")
	fmt.Println(v.GetResourceVersion(), len(l.Items))
}
