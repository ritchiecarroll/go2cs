package lib

import "fmt"

func Describe[S fmt.Stringer](s S) string { return s.String() }
func One() any                            { return struct{ L []struct{ N int } }{[]struct{ N int }{{1}}} }
func Two() any                            { return struct{ P *struct{ N int } }{&struct{ N int }{1}} }
func Nil() any                            { return struct{ P *struct{ N int } }{} }
func If() any                             { return struct{ F []interface{ M() } }{make([]interface{ M() }, 1)} }
