package main

type Info struct {
	Name    string
	Version int
}

var Current = Info{Name: "pkg", Version: 3}

func (i Info) String() string { return i.Name }
