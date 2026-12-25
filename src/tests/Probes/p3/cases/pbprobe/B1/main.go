package main

import (
	"errors"
	"fmt"
	"net"

	"go2cs/P3B1/lib"
)

// Aliases of another package's types: a pointer implementer, a value implementer, a chain of two aliases,
// an instantiation, and standard library types behind fmt.Stringer and net.Addr.
type PE = lib.PtrErr
type VE = lib.ValErr
type PE2 = PE
type GE = lib.GenErr[int]
type IP = net.IP
type TCP = net.TCPAddr
type Net = net.IPNet

// An alias of this package's own type.
type own struct{ s string }

func (o *own) Error() string { return "own:" + o.s }

type OA = own

type row struct {
	in  string
	err error
}

type wrap struct {
	r   row
	str fmt.Stringer
}

func first(errs ...error) error { return errs[0] }

func mk() error { return &PE{Msg: "ret"} }

func main() {
	// Positional and elided, pointer and value implementers, one and two aliases deep.
	t := []struct {
		in  string
		err error
	}{
		{"a", &PE{Msg: "a"}},
		{"b", VE{Code: 2}},
		{"c", &PE2{Msg: "c"}},
		{"d", &GE{V: 4}},
		{"e", &OA{s: "e"}},
		{"f", &VE{Code: 6}},
	}
	for _, r := range t {
		fmt.Print(r.err, " ")
	}
	fmt.Println()

	// Other interfaces in the slot.
	s := []struct {
		str  fmt.Stringer
		addr net.Addr
	}{
		{IP{127, 0, 0, 1}, &TCP{IP: IP{10, 0, 0, 1}, Port: 80}},
		{&Net{IP: IP{10, 0, 0, 0}, Mask: net.CIDRMask(8, 32)}, nil},
	}
	fmt.Println(s[0].str, s[0].addr, s[1].str, s[1].addr == nil)

	// An array, a map of structs, a nested named struct, positional and keyed.
	arr := [2]struct{ err error }{{&PE{Msg: "arr"}}, {VE{Code: 7}}}
	mp := map[string]struct{ err error }{"k": {&PE{Msg: "map"}}}
	w := wrap{row{"w", &PE{Msg: "nest"}}, IP{1, 2, 3, 4}}
	wk := wrap{r: row{in: "wk", err: VE{Code: 8}}, str: &Net{IP: IP{192, 168, 0, 0}, Mask: net.CIDRMask(16, 32)}}
	pr := &row{"p", &PE{Msg: "ptr"}}
	fmt.Println(arr[0].err, arr[1].err, mp["k"].err, w.r.err, w.str, wk.r.err, wk.str, pr.err)

	// Slots that are not a struct field.
	es := []error{&PE{Msg: "slice"}, VE{Code: 9}}
	es = append(es, &PE2{Msg: "app"})
	ch := make(chan error, 1)
	ch <- &PE{Msg: "chan"}
	var r row
	r.err = &PE{Msg: "assign"}
	fmt.Println(es[0], es[1], es[2], <-ch, r.err, first(&PE{Msg: "var"}, VE{Code: 1}), mk())

	// The value in the slot is the original type.
	var pe *lib.PtrErr
	var ve lib.ValErr
	fmt.Println(errors.As(t[0].err, &pe), pe.Msg, errors.As(t[1].err, &ve), ve.Code, fmt.Sprintf("%T %T", t[2].err, t[1].err))
}
