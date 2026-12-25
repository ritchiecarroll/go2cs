package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

type HF func(k int)

func printed(s string) {
	for _, l := range strings.Split(string(debug.Stack()), "\n") {
		if strings.HasPrefix(l, "panic") || strings.HasPrefix(l, "main.") {
			s += " " + l[:strings.LastIndex(l, "(")]
		}
	}
	fmt.Println(s)
}

func outer(next HF) HF {
	return func(k int) {
		defer func() { recover(); printed("outer") }()
		next(k)
	}
}

func use(f func(HF) HF) HF { return f(func(k int) { fmt.Println([]int{1}[k]) }) }

func main() {
	outer(use(func(next HF) HF {
		return HF(func(k int) {
			defer func() {
				if v := recover(); v != nil {
					panic(v)
				}
			}()
			next(k)
		})
	}))(1)
	outer(use(func(next HF) HF {
		return HF(func(k int) {
			defer func() {
				if v := recover(); v != nil {
					fmt.Println("  value", v)
					panic(v)
				}
			}()
			next(k)
		})
	}))(2)
	outer(use(func(next HF) HF {
		return HF(func(k int) {
			defer func() {
				if v := recover(); v != nil {
					for {
						if k > 0 {
							break
						}
					}
					_, file, line, _ := runtime.Caller(0)
					fmt.Println("  caller 3", file[strings.LastIndex(file, "/")+1:], line)
					panic(v)
				}
			}()
			next(k)
		})
	}))(3)
}
