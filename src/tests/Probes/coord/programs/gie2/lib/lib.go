package lib

import "example.com/gie2/lib2"

type Gi[T any] interface{ Get() T }

type gi[T any] interface{ Get() T }

type u struct{ Gi[int] }

type v struct{ gi[int] }

type w struct{ lib2.Gi[int] }

type hx struct{ lib2.X }

type hy struct{ lib2.Y }

type B1 struct{ u }

type B2 struct{ gi[int] }

type B3 struct{ v }

type B4 struct{ w }

type B5 struct{ hx }

type B6 struct{ hy }

type B7 struct{ *hx }

type B8 struct{ lib2.Y }

func N1() B1 { return B1{u{lib2.Im{1}}} }
func N2() B2 { return B2{lib2.Im{2}} }
func N3() B3 { return B3{v{lib2.Im{3}}} }
func N4() B4 { return B4{w{lib2.Im{4}}} }
func N5() B5 { return B5{hx{lib2.NewX(5)}} }
func N6() B6 { return B6{hy{lib2.NewY(6)}} }
func N7() B7 { return B7{&hx{lib2.NewX(7)}} }
func N8() B8 { return B8{lib2.NewY(8)} }
