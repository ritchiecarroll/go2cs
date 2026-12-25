package main

import (
	"em6/lib"
	"fmt"
)

type taker struct{}

func (*taker) Take(a string, b ...int) (int, error) { return 99, nil }

type t1 struct {
	taker
	lib.Sealed
}
type t2 struct {
	taker
	lib.V
}
type own struct{ n int }

func (own) Decode() string { return "own" }

type t3 struct {
	taker
	own
}
type dir struct{ lib.Sealed }

func (dir) Take(a string, b ...int) (int, error) { return 99, nil }

type sc struct{ lib.Counter }
type sv struct{ lib.V }
type st struct{ lib.Text }
type pc struct{ *lib.Counter }
type pv struct{ *lib.V }
type vv struct{ lib.V }
type u_t1sc struct {
	t1
	sc
}
type x_t1_sc_PG struct {
	u_t1sc
	lib.PGen[string]
}
type x_t1_sc_pc struct {
	u_t1sc
	pc
}
type x_t1_sc_pv struct {
	u_t1sc
	pv
}
type x_t1_sc_V struct {
	u_t1sc
	lib.V
}
type x_t1_sc_vv struct {
	u_t1sc
	vv
}
type x_t1_sc_H struct {
	u_t1sc
	lib.Holder
}
type u_t1sv struct {
	t1
	sv
}
type x_t1_sv_PG struct {
	u_t1sv
	lib.PGen[string]
}
type x_t1_sv_pc struct {
	u_t1sv
	pc
}
type x_t1_sv_pv struct {
	u_t1sv
	pv
}
type x_t1_sv_V struct {
	u_t1sv
	lib.V
}
type x_t1_sv_vv struct {
	u_t1sv
	vv
}
type x_t1_sv_H struct {
	u_t1sv
	lib.Holder
}
type u_t1st struct {
	t1
	st
}
type x_t1_st_PG struct {
	u_t1st
	lib.PGen[string]
}
type x_t1_st_pc struct {
	u_t1st
	pc
}
type x_t1_st_pv struct {
	u_t1st
	pv
}
type x_t1_st_V struct {
	u_t1st
	lib.V
}
type x_t1_st_vv struct {
	u_t1st
	vv
}
type x_t1_st_H struct {
	u_t1st
	lib.Holder
}
type u_t1 struct {
	t1
}
type x_t1__PG struct {
	u_t1
	lib.PGen[string]
}
type x_t1__pc struct {
	u_t1
	pc
}
type x_t1__pv struct {
	u_t1
	pv
}
type x_t1__V struct {
	u_t1
	lib.V
}
type x_t1__vv struct {
	u_t1
	vv
}
type x_t1__H struct {
	u_t1
	lib.Holder
}
type u_t2sc struct {
	t2
	sc
}
type x_t2_sc_PG struct {
	u_t2sc
	lib.PGen[string]
}
type x_t2_sc_pc struct {
	u_t2sc
	pc
}
type x_t2_sc_pv struct {
	u_t2sc
	pv
}
type x_t2_sc_V struct {
	u_t2sc
	lib.V
}
type x_t2_sc_vv struct {
	u_t2sc
	vv
}
type x_t2_sc_H struct {
	u_t2sc
	lib.Holder
}
type u_t2sv struct {
	t2
	sv
}
type x_t2_sv_PG struct {
	u_t2sv
	lib.PGen[string]
}
type x_t2_sv_pc struct {
	u_t2sv
	pc
}
type x_t2_sv_pv struct {
	u_t2sv
	pv
}
type x_t2_sv_V struct {
	u_t2sv
	lib.V
}
type x_t2_sv_vv struct {
	u_t2sv
	vv
}
type x_t2_sv_H struct {
	u_t2sv
	lib.Holder
}
type u_t2st struct {
	t2
	st
}
type x_t2_st_PG struct {
	u_t2st
	lib.PGen[string]
}
type x_t2_st_pc struct {
	u_t2st
	pc
}
type x_t2_st_pv struct {
	u_t2st
	pv
}
type x_t2_st_V struct {
	u_t2st
	lib.V
}
type x_t2_st_vv struct {
	u_t2st
	vv
}
type x_t2_st_H struct {
	u_t2st
	lib.Holder
}
type u_t2 struct {
	t2
}
type x_t2__PG struct {
	u_t2
	lib.PGen[string]
}
type x_t2__pc struct {
	u_t2
	pc
}
type x_t2__pv struct {
	u_t2
	pv
}
type x_t2__V struct {
	u_t2
	lib.V
}
type x_t2__vv struct {
	u_t2
	vv
}
type x_t2__H struct {
	u_t2
	lib.Holder
}
type u_t3sc struct {
	t3
	sc
}
type x_t3_sc_PG struct {
	u_t3sc
	lib.PGen[string]
}
type x_t3_sc_pc struct {
	u_t3sc
	pc
}
type x_t3_sc_pv struct {
	u_t3sc
	pv
}
type x_t3_sc_V struct {
	u_t3sc
	lib.V
}
type x_t3_sc_vv struct {
	u_t3sc
	vv
}
type x_t3_sc_H struct {
	u_t3sc
	lib.Holder
}
type u_t3sv struct {
	t3
	sv
}
type x_t3_sv_PG struct {
	u_t3sv
	lib.PGen[string]
}
type x_t3_sv_pc struct {
	u_t3sv
	pc
}
type x_t3_sv_pv struct {
	u_t3sv
	pv
}
type x_t3_sv_V struct {
	u_t3sv
	lib.V
}
type x_t3_sv_vv struct {
	u_t3sv
	vv
}
type x_t3_sv_H struct {
	u_t3sv
	lib.Holder
}
type u_t3st struct {
	t3
	st
}
type x_t3_st_PG struct {
	u_t3st
	lib.PGen[string]
}
type x_t3_st_pc struct {
	u_t3st
	pc
}
type x_t3_st_pv struct {
	u_t3st
	pv
}
type x_t3_st_V struct {
	u_t3st
	lib.V
}
type x_t3_st_vv struct {
	u_t3st
	vv
}
type x_t3_st_H struct {
	u_t3st
	lib.Holder
}
type u_t3 struct {
	t3
}
type x_t3__PG struct {
	u_t3
	lib.PGen[string]
}
type x_t3__pc struct {
	u_t3
	pc
}
type x_t3__pv struct {
	u_t3
	pv
}
type x_t3__V struct {
	u_t3
	lib.V
}
type x_t3__vv struct {
	u_t3
	vv
}
type x_t3__H struct {
	u_t3
	lib.Holder
}
type u_dirsc struct {
	dir
	sc
}
type x_dir_sc_PG struct {
	u_dirsc
	lib.PGen[string]
}
type x_dir_sc_pc struct {
	u_dirsc
	pc
}
type x_dir_sc_pv struct {
	u_dirsc
	pv
}
type x_dir_sc_V struct {
	u_dirsc
	lib.V
}
type x_dir_sc_vv struct {
	u_dirsc
	vv
}
type x_dir_sc_H struct {
	u_dirsc
	lib.Holder
}
type u_dirsv struct {
	dir
	sv
}
type x_dir_sv_PG struct {
	u_dirsv
	lib.PGen[string]
}
type x_dir_sv_pc struct {
	u_dirsv
	pc
}
type x_dir_sv_pv struct {
	u_dirsv
	pv
}
type x_dir_sv_V struct {
	u_dirsv
	lib.V
}
type x_dir_sv_vv struct {
	u_dirsv
	vv
}
type x_dir_sv_H struct {
	u_dirsv
	lib.Holder
}
type u_dirst struct {
	dir
	st
}
type x_dir_st_PG struct {
	u_dirst
	lib.PGen[string]
}
type x_dir_st_pc struct {
	u_dirst
	pc
}
type x_dir_st_pv struct {
	u_dirst
	pv
}
type x_dir_st_V struct {
	u_dirst
	lib.V
}
type x_dir_st_vv struct {
	u_dirst
	vv
}
type x_dir_st_H struct {
	u_dirst
	lib.Holder
}
type u_dir struct {
	dir
}
type x_dir__PG struct {
	u_dir
	lib.PGen[string]
}
type x_dir__pc struct {
	u_dir
	pc
}
type x_dir__pv struct {
	u_dir
	pv
}
type x_dir__V struct {
	u_dir
	lib.V
}
type x_dir__vv struct {
	u_dir
	vv
}
type x_dir__H struct {
	u_dir
	lib.Holder
}

func main() {
	show := func(n string, v any) { fmt.Println(n, lib.Ask(v)) }
	show("x_t1_sc_PG", x_t1_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t1_sc_PG", &x_t1_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t1_sc_pc", x_t1_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t1_sc_pc", &x_t1_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t1_sc_pv", x_t1_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t1_sc_pv", &x_t1_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t1_sc_V", x_t1_sc_V{V: lib.V{Name: "V"}})
	show("*x_t1_sc_V", &x_t1_sc_V{V: lib.V{Name: "V"}})
	show("x_t1_sc_vv", x_t1_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t1_sc_vv", &x_t1_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t1_sc_H", x_t1_sc_H{Holder: lib.NewHolder("H")})
	show("*x_t1_sc_H", &x_t1_sc_H{Holder: lib.NewHolder("H")})
	show("x_t1_sv_PG", x_t1_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t1_sv_PG", &x_t1_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t1_sv_pc", x_t1_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t1_sv_pc", &x_t1_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t1_sv_pv", x_t1_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t1_sv_pv", &x_t1_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t1_sv_V", x_t1_sv_V{V: lib.V{Name: "V"}})
	show("*x_t1_sv_V", &x_t1_sv_V{V: lib.V{Name: "V"}})
	show("x_t1_sv_vv", x_t1_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t1_sv_vv", &x_t1_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t1_sv_H", x_t1_sv_H{Holder: lib.NewHolder("H")})
	show("*x_t1_sv_H", &x_t1_sv_H{Holder: lib.NewHolder("H")})
	show("x_t1_st_PG", x_t1_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t1_st_PG", &x_t1_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t1_st_pc", x_t1_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t1_st_pc", &x_t1_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t1_st_pv", x_t1_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t1_st_pv", &x_t1_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t1_st_V", x_t1_st_V{V: lib.V{Name: "V"}})
	show("*x_t1_st_V", &x_t1_st_V{V: lib.V{Name: "V"}})
	show("x_t1_st_vv", x_t1_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t1_st_vv", &x_t1_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t1_st_H", x_t1_st_H{Holder: lib.NewHolder("H")})
	show("*x_t1_st_H", &x_t1_st_H{Holder: lib.NewHolder("H")})
	show("x_t1__PG", x_t1__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t1__PG", &x_t1__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t1__pc", x_t1__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t1__pc", &x_t1__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t1__pv", x_t1__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t1__pv", &x_t1__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t1__V", x_t1__V{V: lib.V{Name: "V"}})
	show("*x_t1__V", &x_t1__V{V: lib.V{Name: "V"}})
	show("x_t1__vv", x_t1__vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t1__vv", &x_t1__vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t1__H", x_t1__H{Holder: lib.NewHolder("H")})
	show("*x_t1__H", &x_t1__H{Holder: lib.NewHolder("H")})
	show("x_t2_sc_PG", x_t2_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t2_sc_PG", &x_t2_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t2_sc_pc", x_t2_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t2_sc_pc", &x_t2_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t2_sc_pv", x_t2_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t2_sc_pv", &x_t2_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t2_sc_V", x_t2_sc_V{V: lib.V{Name: "V"}})
	show("*x_t2_sc_V", &x_t2_sc_V{V: lib.V{Name: "V"}})
	show("x_t2_sc_vv", x_t2_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t2_sc_vv", &x_t2_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t2_sc_H", x_t2_sc_H{Holder: lib.NewHolder("H")})
	show("*x_t2_sc_H", &x_t2_sc_H{Holder: lib.NewHolder("H")})
	show("x_t2_sv_PG", x_t2_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t2_sv_PG", &x_t2_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t2_sv_pc", x_t2_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t2_sv_pc", &x_t2_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t2_sv_pv", x_t2_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t2_sv_pv", &x_t2_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t2_sv_V", x_t2_sv_V{V: lib.V{Name: "V"}})
	show("*x_t2_sv_V", &x_t2_sv_V{V: lib.V{Name: "V"}})
	show("x_t2_sv_vv", x_t2_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t2_sv_vv", &x_t2_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t2_sv_H", x_t2_sv_H{Holder: lib.NewHolder("H")})
	show("*x_t2_sv_H", &x_t2_sv_H{Holder: lib.NewHolder("H")})
	show("x_t2_st_PG", x_t2_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t2_st_PG", &x_t2_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t2_st_pc", x_t2_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t2_st_pc", &x_t2_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t2_st_pv", x_t2_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t2_st_pv", &x_t2_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t2_st_V", x_t2_st_V{V: lib.V{Name: "V"}})
	show("*x_t2_st_V", &x_t2_st_V{V: lib.V{Name: "V"}})
	show("x_t2_st_vv", x_t2_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t2_st_vv", &x_t2_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t2_st_H", x_t2_st_H{Holder: lib.NewHolder("H")})
	show("*x_t2_st_H", &x_t2_st_H{Holder: lib.NewHolder("H")})
	show("x_t2__PG", x_t2__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t2__PG", &x_t2__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t2__pc", x_t2__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t2__pc", &x_t2__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t2__pv", x_t2__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t2__pv", &x_t2__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t2__V", x_t2__V{V: lib.V{Name: "V"}})
	show("*x_t2__V", &x_t2__V{V: lib.V{Name: "V"}})
	show("x_t2__vv", x_t2__vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t2__vv", &x_t2__vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t2__H", x_t2__H{Holder: lib.NewHolder("H")})
	show("*x_t2__H", &x_t2__H{Holder: lib.NewHolder("H")})
	show("x_t3_sc_PG", x_t3_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t3_sc_PG", &x_t3_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t3_sc_pc", x_t3_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t3_sc_pc", &x_t3_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t3_sc_pv", x_t3_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t3_sc_pv", &x_t3_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t3_sc_V", x_t3_sc_V{V: lib.V{Name: "V"}})
	show("*x_t3_sc_V", &x_t3_sc_V{V: lib.V{Name: "V"}})
	show("x_t3_sc_vv", x_t3_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t3_sc_vv", &x_t3_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t3_sc_H", x_t3_sc_H{Holder: lib.NewHolder("H")})
	show("*x_t3_sc_H", &x_t3_sc_H{Holder: lib.NewHolder("H")})
	show("x_t3_sv_PG", x_t3_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t3_sv_PG", &x_t3_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t3_sv_pc", x_t3_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t3_sv_pc", &x_t3_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t3_sv_pv", x_t3_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t3_sv_pv", &x_t3_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t3_sv_V", x_t3_sv_V{V: lib.V{Name: "V"}})
	show("*x_t3_sv_V", &x_t3_sv_V{V: lib.V{Name: "V"}})
	show("x_t3_sv_vv", x_t3_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t3_sv_vv", &x_t3_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t3_sv_H", x_t3_sv_H{Holder: lib.NewHolder("H")})
	show("*x_t3_sv_H", &x_t3_sv_H{Holder: lib.NewHolder("H")})
	show("x_t3_st_PG", x_t3_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t3_st_PG", &x_t3_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t3_st_pc", x_t3_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t3_st_pc", &x_t3_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t3_st_pv", x_t3_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t3_st_pv", &x_t3_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t3_st_V", x_t3_st_V{V: lib.V{Name: "V"}})
	show("*x_t3_st_V", &x_t3_st_V{V: lib.V{Name: "V"}})
	show("x_t3_st_vv", x_t3_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t3_st_vv", &x_t3_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t3_st_H", x_t3_st_H{Holder: lib.NewHolder("H")})
	show("*x_t3_st_H", &x_t3_st_H{Holder: lib.NewHolder("H")})
	show("x_t3__PG", x_t3__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_t3__PG", &x_t3__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_t3__pc", x_t3__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_t3__pc", &x_t3__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_t3__pv", x_t3__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_t3__pv", &x_t3__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_t3__V", x_t3__V{V: lib.V{Name: "V"}})
	show("*x_t3__V", &x_t3__V{V: lib.V{Name: "V"}})
	show("x_t3__vv", x_t3__vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_t3__vv", &x_t3__vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_t3__H", x_t3__H{Holder: lib.NewHolder("H")})
	show("*x_t3__H", &x_t3__H{Holder: lib.NewHolder("H")})
	show("x_dir_sc_PG", x_dir_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_dir_sc_PG", &x_dir_sc_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_dir_sc_pc", x_dir_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_dir_sc_pc", &x_dir_sc_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_dir_sc_pv", x_dir_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_dir_sc_pv", &x_dir_sc_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_dir_sc_V", x_dir_sc_V{V: lib.V{Name: "V"}})
	show("*x_dir_sc_V", &x_dir_sc_V{V: lib.V{Name: "V"}})
	show("x_dir_sc_vv", x_dir_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_dir_sc_vv", &x_dir_sc_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_dir_sc_H", x_dir_sc_H{Holder: lib.NewHolder("H")})
	show("*x_dir_sc_H", &x_dir_sc_H{Holder: lib.NewHolder("H")})
	show("x_dir_sv_PG", x_dir_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_dir_sv_PG", &x_dir_sv_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_dir_sv_pc", x_dir_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_dir_sv_pc", &x_dir_sv_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_dir_sv_pv", x_dir_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_dir_sv_pv", &x_dir_sv_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_dir_sv_V", x_dir_sv_V{V: lib.V{Name: "V"}})
	show("*x_dir_sv_V", &x_dir_sv_V{V: lib.V{Name: "V"}})
	show("x_dir_sv_vv", x_dir_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_dir_sv_vv", &x_dir_sv_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_dir_sv_H", x_dir_sv_H{Holder: lib.NewHolder("H")})
	show("*x_dir_sv_H", &x_dir_sv_H{Holder: lib.NewHolder("H")})
	show("x_dir_st_PG", x_dir_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_dir_st_PG", &x_dir_st_PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_dir_st_pc", x_dir_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_dir_st_pc", &x_dir_st_pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_dir_st_pv", x_dir_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_dir_st_pv", &x_dir_st_pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_dir_st_V", x_dir_st_V{V: lib.V{Name: "V"}})
	show("*x_dir_st_V", &x_dir_st_V{V: lib.V{Name: "V"}})
	show("x_dir_st_vv", x_dir_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_dir_st_vv", &x_dir_st_vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_dir_st_H", x_dir_st_H{Holder: lib.NewHolder("H")})
	show("*x_dir_st_H", &x_dir_st_H{Holder: lib.NewHolder("H")})
	show("x_dir__PG", x_dir__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("*x_dir__PG", &x_dir__PG{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("x_dir__pc", x_dir__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("*x_dir__pc", &x_dir__pc{pc: pc{&lib.Counter{Count: 1}}})
	show("x_dir__pv", x_dir__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("*x_dir__pv", &x_dir__pv{pv: pv{&lib.V{Name: "pv"}}})
	show("x_dir__V", x_dir__V{V: lib.V{Name: "V"}})
	show("*x_dir__V", &x_dir__V{V: lib.V{Name: "V"}})
	show("x_dir__vv", x_dir__vv{vv: vv{lib.V{Name: "vv"}}})
	show("*x_dir__vv", &x_dir__vv{vv: vv{lib.V{Name: "vv"}}})
	show("x_dir__H", x_dir__H{Holder: lib.NewHolder("H")})
	show("*x_dir__H", &x_dir__H{Holder: lib.NewHolder("H")})
}
