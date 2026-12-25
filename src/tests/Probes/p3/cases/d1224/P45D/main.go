package main

import "fmt"

func mk[T any](v T) any { return &struct{ In struct{ Y T } }{struct{ Y T }{v}} }

func ask[E any](a any) bool { _, ok := a.(*struct{ In struct{ Y E } }); return ok }

func main() { fmt.Println(ask[int](mk(1)), ask[string](mk(1))) }
