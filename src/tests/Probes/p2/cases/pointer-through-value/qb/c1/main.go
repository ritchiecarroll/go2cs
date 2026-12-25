package main

import "fmt"

type myErr struct{ c int }

func (e *myErr) Error() string { return fmt.Sprint("code ", e.c) }

func text[E error](err E) string { return err.Error() }

func main() { fmt.Println(text(&myErr{3})) }
