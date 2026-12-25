package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }
func (i inner) Get() int   { return i.v }

type base struct{ inner }

type defined base

type pbase struct{ *inner }

type pdefined pbase

func ctlValueMethod() int {
	var d defined
	return (&d).Get()
}

func ctlPointerEmbed() int {
	pd := pdefined{&inner{}}
	(&pd).Set(1)
	return pd.v
}

func ctlMethodValue() int {
	var d defined
	f := (&d).Set
	f(1)
	return d.v
}

func ctlFieldMethodValue() int {
	var d defined
	f := (&d).inner.Set
	f(1)
	return d.v
}

func ctlDirect() int {
	var i inner
	(&i).Set(1)
	return i.v
}

func main() {
	fmt.Println(ctlValueMethod(), ctlPointerEmbed(), ctlMethodValue(), ctlFieldMethodValue(), ctlDirect())
}
