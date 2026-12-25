package main

import "fmt"

type S struct{ a int }

func (s *S) String() string { return "S" }

func fa(x any) bool { _, ok := x.(*S); return ok }

func anyP(p *S) bool {
	p.a++
	return func(x any) bool { _, ok := x.(*S); return ok }(p)
}

func anyNamed(p *S) bool {
	p.a++
	return fa(p)
}

func strP(p *S) string {
	p.a++
	return func(x fmt.Stringer) string { return x.String() }(p)
}

func strNamed(p *S) string {
	p.a++
	sf := func(x fmt.Stringer) string { return x.String() }
	return sf(p)
}

func (r *S) recvAny() bool {
	q := &r.a
	*q++
	return func(x any) bool { return x.(*S) == r }(r)
}

func constAny() string {
	return func(x any) string { return fmt.Sprintf("%T", x) }(5)
}

func strLitAny() string {
	return func(x any) string { return fmt.Sprintf("%T", x) }("s")
}

func nilPtrAny() bool {
	var p *S
	return func(x any) bool { return x != nil }(p)
}

func main() {
	fmt.Println(anyP(&S{}), anyNamed(&S{}), strP(&S{}), strNamed(&S{}), (&S{}).recvAny(), constAny(), strLitAny(), nilPtrAny())
}
