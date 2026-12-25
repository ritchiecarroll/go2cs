package main

import "fmt"

type file struct {
	Name    string
	Content []byte
}

func (f file) String() string { return "file " + f.Name }

type File file

func (f File) String() string {
	return "File " + f.Name + " " + string(f.Content) + " " + file(f).String()
}

type record struct{ A, B int }
type Record record

func main() {
	f := File{Name: "n", Content: []byte("c")}
	fmt.Println(f, file(f), File(file{"m", nil}), len(f.Content))
	r := Record{1, 2}
	fmt.Println(r, r.A, record(r).B)
}
