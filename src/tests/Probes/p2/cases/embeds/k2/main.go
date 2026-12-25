package main

import "fmt"

type inner struct{ Kind int }
type wrap struct{ inner }
type md wrap

func (m md) Kind() string { return "md" }

type over md

func main() {
	v := over{inner{1}}
	v.inner.Kind++
	fmt.Println(v.inner.Kind)
}
