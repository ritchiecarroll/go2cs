package main

import "fmt"

type file struct {
	Name    string
	Content []byte
}

func (f file) String() string { return f.Name }

type File file

func (f File) String() string { return file(f).String() + ":" + string(f.Content) }

func main() { fmt.Println(File{Name: "a", Content: []byte("bc")}) }
