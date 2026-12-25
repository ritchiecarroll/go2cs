package main

import "fmt"

type args struct{ p int }

func one() {
	type args struct{ a int }
	w := []struct{ in args }{{args{1}}}
	w[0].in.a++
	fmt.Println(w)
}

func two(x any) {
	s := x.(struct{ all []struct{ in args } })
	fmt.Println(s.all[0].in.p)
}

func main() {
	one()
	two(struct{ all []struct{ in args } }{[]struct{ in args }{{args{5}}}})
}
