package main

import (
	"fmt"
	"reflect"
)

type (
	Res  = func([]byte) [32]byte
	Par  = func([4]byte) bool
	NRes = func(func() [4]byte)
	NPar = func() func([4]byte)
	Ptr  = func(*[4]byte)
	Two  = func([]byte) ([32]byte, error)
)

type Opt[F any] struct {
	F  F
	L  []F
	M  map[string]F
	A  any
	P  *F
	In interface{ X() }
}

type M[F any] struct{ got F }

func (m *M[F]) Set(f F)           { m.got = f }
func (m M[F]) SetV(f F)           {}
func (m *M[F]) Get() F            { return m.got }
func (m *M[F]) Var(n int, f ...F) {}

type C struct {
	res Res
	par Par
}

func (c *C) SetRes(f Res)                                         { c.res = f }
func (c *C) SetPar(f Par)                                         { c.par = f }
func (c *C) GetRes() Res                                          { return c.res }
func (c *C) GetPar() Par                                          { return c.par }
func (c *C) VarRes(f ...Res)                                      {}
func (c *C) MapRes(f map[string]Res, g []Res, h *Res, i chan Res) {}

type D struct {
	Res Res
	Par Par
	L   []Res
	M   map[string]Res
	P   *Res
}

func setRes(f Res)  {}
func setPar(f Par)  {}
func setLs(f []Res) {}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		} else {
			fmt.Println(name, "ok")
		}
	}()
	f()
}

func ops[F any](n string, f F) {
	v := reflect.ValueOf(f)
	args := []reflect.Value{v}
	o := &Opt[F]{M: map[string]F{}, P: new(F)}
	e := reflect.ValueOf(o).Elem()
	try(n+" set field", func() { e.FieldByName("F").Set(v) })
	try(n+" set any", func() { e.FieldByName("A").Set(v) })
	try(n+" set elem", func() { e.FieldByName("P").Elem().Set(v) })
	try(n+" append", func() { e.FieldByName("L").Set(reflect.Append(e.FieldByName("L"), v)) })
	try(n+" setmapindex", func() { e.FieldByName("M").SetMapIndex(reflect.ValueOf("k"), v) })
	try(n+" set var", func() { var x F; reflect.ValueOf(&x).Elem().Set(v) })
	try(n+" New set", func() { reflect.New(v.Type()).Elem().Set(v) })
	try(n+" call literal", func() { reflect.ValueOf(func(F) {}).Call(args) })
	try(n+" call generic method", func() { reflect.ValueOf((&M[F]{}).Set).Call(args) })
	try(n+" assignable", func() {
		fmt.Print(v.Type().AssignableTo(reflect.TypeFor[F]()), v.Type().ConvertibleTo(reflect.TypeFor[F]()), reflect.TypeFor[F]().AssignableTo(v.Type()), " ")
	})
	try(n+" convert", func() { v.Convert(reflect.TypeFor[F]()) })
	try(n+" swapper", func() { reflect.Swapper([]F{f, f})(0, 1) })
}

func main() {
	res := func([]byte) [32]byte { return [32]byte{1} }
	par := func([4]byte) bool { return true }
	ops[Res]("res", res)
	ops[Par]("par", par)
	ops[NRes]("nres", func(func() [4]byte) {})
	ops[NPar]("npar", func() func([4]byte) { return nil })
	ops[Ptr]("ptr", func(*[4]byte) {})
	ops[Two]("two", func([]byte) ([32]byte, error) { return [32]byte{}, nil })

	c := &C{}
	vr, vp := []reflect.Value{reflect.ValueOf(res)}, []reflect.Value{reflect.ValueOf(par)}
	try("call setRes", func() { reflect.ValueOf(setRes).Call(vr) })
	try("call setPar", func() { reflect.ValueOf(setPar).Call(vp) })
	try("call c.SetRes", func() { reflect.ValueOf(c.SetRes).Call(vr) })
	try("call c.SetPar", func() { reflect.ValueOf(c.SetPar).Call(vp) })
	try("method SetRes", func() { reflect.ValueOf(c).MethodByName("SetRes").Call(vr) })
	try("method SetPar", func() { reflect.ValueOf(c).MethodByName("SetPar").Call(vp) })
	try("method VarRes", func() { reflect.ValueOf(c).MethodByName("VarRes").Call(append(vr, vr...)) })
	try("get to set Res", func() {
		reflect.ValueOf(c).MethodByName("SetRes").Call(reflect.ValueOf(c).MethodByName("GetRes").Call(nil))
	})
	try("get to set Par", func() {
		reflect.ValueOf(c).MethodByName("SetPar").Call(reflect.ValueOf(c).MethodByName("GetPar").Call(nil))
	})
	try("call setLs", func() { reflect.ValueOf(setLs).Call([]reflect.Value{reflect.ValueOf([]Res{res})}) })
	try("method MapRes", func() {
		reflect.ValueOf(c).MethodByName("MapRes").Call([]reflect.Value{reflect.ValueOf(map[string]Res{}), reflect.ValueOf([]Res{}), reflect.ValueOf(new(Res)), reflect.ValueOf(make(chan Res))})
	})
	d := reflect.ValueOf(&D{M: map[string]Res{}, P: new(Res)}).Elem()
	try("D.Res", func() { d.Field(0).Set(vr[0]) })
	try("D.Par", func() { d.Field(1).Set(vp[0]) })
	try("D.L", func() { d.Field(2).Set(reflect.Append(d.Field(2), vr[0])) })
	try("D.L literal", func() { d.Field(2).Set(reflect.ValueOf([]Res{res})) })
	try("D.M", func() { d.Field(3).SetMapIndex(reflect.ValueOf("a"), vr[0]) })
	try("D.P", func() { d.Field(4).Elem().Set(vr[0]) })
	try("from get", func() { d.Field(0).Set(reflect.ValueOf(c.GetRes())) })
	try("from field to field", func() { d.Field(0).Set(reflect.ValueOf(D{Res: res}).Field(0)) })
	try("MakeFunc", func() {
		reflect.MakeFunc(d.Field(0).Type(), func(a []reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf([32]byte{2})} }).Call([]reflect.Value{reflect.ValueOf([]byte{})})
	})
	try("MakeFunc method", func() {
		reflect.MakeFunc(reflect.TypeOf(c.GetRes).Out(0), func(a []reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf([32]byte{2})} }).Call([]reflect.Value{reflect.ValueOf([]byte{})})
	})
}
