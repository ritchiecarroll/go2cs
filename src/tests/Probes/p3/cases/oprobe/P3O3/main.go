// Review probe: names without letter case reached from another package through exported names, and what reflect and
// encoding/json say of them.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"go2cs/P3O3/lib"
)

type 設定 struct {
	Name string
	名前   string
	値    int `json:"value"`
	Ok   bool
}

type ローカル struct{ lib.Outer }

func tryCall(f func() any) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprint("panic: ", r)
		}
	}()
	return fmt.Sprint(f())
}

func main() {
	w := lib.Make(2)
	w.Grow(3)
	fmt.Println("01", w, w.N, w.Exported(), lib.MakePtr(1).Exported(), len(lib.Many(1)), lib.Many(1)[1].N, lib.ByName()["k"].N)
	fmt.Println("02", lib.Fn()(w), lib.Seven, lib.Seven.Double(), lib.Global.N, lib.Speaker(4).Exported(), lib.Use())
	o := lib.NewOuter(5)
	o.Grow(1)
	fmt.Println("03", o.N, o.Exported(), o, o.Extra.Double(), o.Box.Get(), o.Box.V, o.Get世界().N)
	var g lib.Getter = o
	fmt.Println("04", g.Get世界().Exported(), lib.Sum(w, lib.Make(1)), lib.Sum(lib.Speaker(2), lib.Speaker(3)))
	l := ローカル{o}
	l.Grow(2)
	fmt.Println("05", l.N, l.Exported(), l.Extra, fmt.Sprintf("%v|%+v", l, w))
	fmt.Printf("06 %T %T %T %T %#v\n", w, o, o.Box, lib.Seven, lib.Seven)

	t := reflect.TypeOf(o)
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Println("07", f.Name, f.IsExported(), f.PkgPath, f.Anonymous, f.Type.String())
	}
	fmt.Println("08", t.NumMethod(), reflect.TypeOf(&o).NumMethod(), reflect.TypeOf(w).NumMethod(), reflect.TypeOf(&w).NumMethod())
	for i := range reflect.TypeOf(&o).NumMethod() {
		fmt.Print(reflect.TypeOf(&o).Method(i).Name, " ")
	}
	fmt.Println()
	v := reflect.ValueOf(&o).Elem()
	fmt.Println("09", v.Field(0).CanSet(), v.Field(1).CanSet(), v.Field(3).CanSet(), v.Field(0).CanInterface(), v.Field(3).CanInterface())
	fmt.Println("10", tryCall(func() any { return v.Field(3).Interface() }), tryCall(func() any { v.Field(3).SetString("x"); return "set" }),
		tryCall(func() any { v.Field(1).SetInt(9); return o.Extra }), tryCall(func() any { return v.Field(0).Field(1).String() }))
	_, has := reflect.TypeOf(w).MethodByName("挨拶")
	_, hasE := reflect.TypeOf(w).MethodByName("Exported")
	fmt.Println("11", has, hasE, reflect.ValueOf(w).MethodByName("挨拶").IsValid(), reflect.TypeOf(lib.Speaker(1)).String(),
		reflect.TypeOf((*lib.Getter)(nil)).Elem().Method(0).Name)

	c := 設定{"n", "名", 3, true}
	out, err := json.Marshal(c)
	fmt.Println("12", string(out), err)
	var back 設定
	err = json.Unmarshal([]byte(`{"Name":"m","名前":"x","value":8,"値":9,"Ok":true}`), &back)
	fmt.Println("13", back, err)
	out, err = json.Marshal(o)
	fmt.Println("14", string(out), err)
	out, err = json.Marshal(map[string]any{"w": w, "seven": lib.Seven, "many": lib.Many(1)})
	fmt.Println("15", string(out), err)
	fmt.Printf("16 %+v %#v\n", c, c)
	ω := lib.NewΩ()
	out, _ = json.Marshal(ω)
	rt := reflect.TypeOf(ω)
	fmt.Println("17", ω.Ünï(), ω.Élan, string(out), rt.Field(0).IsExported(), rt.Field(1).IsExported(), rt.Field(2).IsExported(), rt.NumMethod())
}
