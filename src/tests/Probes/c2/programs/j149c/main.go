package main

import "fmt"

type mile int

type Wan struct {
	In struct{ M mile }
}

var Pub struct{ K mile }

func main() { fmt.Println(Wan{}, Pub) }
