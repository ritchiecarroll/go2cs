// Witness K3: the address of an array element reached through a slice element or an embedded pointer
// (`&r[1].f[1]`, `&s[1][1]`, `&o.e[1]`): the C# names `Ꮡr` for a variable that has no box, CS0103.
// P3's `&slice[i].arr[j]` is the first line.
// Go prints:
//   slice-field-array 6
//   slice-array 6
//   embedptr-array 6
package main

import "fmt"

type S struct{ n int }

type Arr [2]S
type El struct{ f Arr }
type Sl []El

type Sa []Arr

type E struct{ e Arr }
type O struct{ *E }

func main() {
	r := Sl{{f: Arr{{n: 1}, {n: 1}}}, {f: Arr{{n: 1}, {n: 1}}}}
	p := &r[1].f[1]
	p.n += 5
	fmt.Println("slice-field-array", r[1].f[1].n)

	s := Sa{{{n: 1}, {n: 1}}, {{n: 1}, {n: 1}}}
	q := &s[1][1]
	q.n += 5
	fmt.Println("slice-array", s[1][1].n)

	o := O{&E{e: Arr{{n: 1}, {n: 1}}}}
	t := &o.e[1]
	t.n += 5
	fmt.Println("embedptr-array", o.e[1].n)
}
