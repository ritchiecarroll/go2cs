package main

import "fmt"
import "time"

func show[S fmt.Stringer](s S) string { return s.String() }
func main()                           { fmt.Println(show(time.Second), show(time.March)) }
