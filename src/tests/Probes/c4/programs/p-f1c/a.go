package main

import "fmt"

func kind(v any) {
	r, ok := v.([]struct{ F8 int })
	fmt.Println(ok, len(r))
	_, ok = v.(map[string]struct{ F9 int })
	fmt.Println(ok)
	_, ok = v.(*[]interface{ G() int })
	fmt.Println(ok)
}
