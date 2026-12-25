package main

import (
	"fmt"
	"time"
)

func Err[E error](e E) string { return e.Error() }

func Str[T interface{ ~int64; String() string }](x T) string { return x.String() + fmt.Sprint(int64(x)) }

func main() { fmt.Println(Str(time.Duration(5))) }
