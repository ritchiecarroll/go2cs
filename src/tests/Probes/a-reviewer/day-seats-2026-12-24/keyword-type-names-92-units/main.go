// Types named like C# keywords: fields through a defined type, a chain and an embed.
package main

import "fmt"

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

type file struct {
	A int
	B string
}

func (v file) Sum() int { return v.A + len(v.B) }

type D001 file
type C001 D001

type E001 struct {
	file
	C int
}

type P001 struct {
	*file
	Items []file
}

func u0001() string {
	x := file{1, "file"}
	d := D001(x)
	c := C001(d)
	c.A++
	e := E001{x, 2}
	e.B += "!"
	p := P001{&x, []file{file(d), file(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, file(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type required struct {
	A int
	B string
}

func (v required) Sum() int { return v.A + len(v.B) }

type D002 required
type C002 D002

type E002 struct {
	required
	C int
}

type P002 struct {
	*required
	Items []required
}

func u0002() string {
	x := required{2, "required"}
	d := D002(x)
	c := C002(d)
	c.A++
	e := E002{x, 2}
	e.B += "!"
	p := P002{&x, []required{required(d), required(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, required(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type scoped struct {
	A int
	B string
}

func (v scoped) Sum() int { return v.A + len(v.B) }

type D003 scoped
type C003 D003

type E003 struct {
	scoped
	C int
}

type P003 struct {
	*scoped
	Items []scoped
}

func u0003() string {
	x := scoped{3, "scoped"}
	d := D003(x)
	c := C003(d)
	c.A++
	e := E003{x, 2}
	e.B += "!"
	p := P003{&x, []scoped{scoped(d), scoped(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, scoped(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type fixed struct {
	A int
	B string
}

func (v fixed) Sum() int { return v.A + len(v.B) }

type D004 fixed
type C004 D004

type E004 struct {
	fixed
	C int
}

type P004 struct {
	*fixed
	Items []fixed
}

func u0004() string {
	x := fixed{4, "fixed"}
	d := D004(x)
	c := C004(d)
	c.A++
	e := E004{x, 2}
	e.B += "!"
	p := P004{&x, []fixed{fixed(d), fixed(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, fixed(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type record struct {
	A int
	B string
}

func (v record) Sum() int { return v.A + len(v.B) }

type D005 record
type C005 D005

type E005 struct {
	record
	C int
}

type P005 struct {
	*record
	Items []record
}

func u0005() string {
	x := record{5, "record"}
	d := D005(x)
	c := C005(d)
	c.A++
	e := E005{x, 2}
	e.B += "!"
	p := P005{&x, []record{record(d), record(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, record(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type dynamic struct {
	A int
	B string
}

func (v dynamic) Sum() int { return v.A + len(v.B) }

type D006 dynamic
type C006 D006

type E006 struct {
	dynamic
	C int
}

type P006 struct {
	*dynamic
	Items []dynamic
}

func u0006() string {
	x := dynamic{6, "dynamic"}
	d := D006(x)
	c := C006(d)
	c.A++
	e := E006{x, 2}
	e.B += "!"
	p := P006{&x, []dynamic{dynamic(d), dynamic(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, dynamic(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type async struct {
	A int
	B string
}

func (v async) Sum() int { return v.A + len(v.B) }

type D007 async
type C007 D007

type E007 struct {
	async
	C int
}

type P007 struct {
	*async
	Items []async
}

func u0007() string {
	x := async{7, "async"}
	d := D007(x)
	c := C007(d)
	c.A++
	e := E007{x, 2}
	e.B += "!"
	p := P007{&x, []async{async(d), async(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, async(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type await struct {
	A int
	B string
}

func (v await) Sum() int { return v.A + len(v.B) }

type D008 await
type C008 D008

type E008 struct {
	await
	C int
}

type P008 struct {
	*await
	Items []await
}

func u0008() string {
	x := await{8, "await"}
	d := D008(x)
	c := C008(d)
	c.A++
	e := E008{x, 2}
	e.B += "!"
	p := P008{&x, []await{await(d), await(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, await(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type where struct {
	A int
	B string
}

func (v where) Sum() int { return v.A + len(v.B) }

type D009 where
type C009 D009

type E009 struct {
	where
	C int
}

type P009 struct {
	*where
	Items []where
}

func u0009() string {
	x := where{9, "where"}
	d := D009(x)
	c := C009(d)
	c.A++
	e := E009{x, 2}
	e.B += "!"
	p := P009{&x, []where{where(d), where(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, where(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type yield struct {
	A int
	B string
}

func (v yield) Sum() int { return v.A + len(v.B) }

type D010 yield
type C010 D010

type E010 struct {
	yield
	C int
}

type P010 struct {
	*yield
	Items []yield
}

func u0010() string {
	x := yield{10, "yield"}
	d := D010(x)
	c := C010(d)
	c.A++
	e := E010{x, 2}
	e.B += "!"
	p := P010{&x, []yield{yield(d), yield(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, yield(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type get struct {
	A int
	B string
}

func (v get) Sum() int { return v.A + len(v.B) }

type D011 get
type C011 D011

type E011 struct {
	get
	C int
}

type P011 struct {
	*get
	Items []get
}

func u0011() string {
	x := get{11, "get"}
	d := D011(x)
	c := C011(d)
	c.A++
	e := E011{x, 2}
	e.B += "!"
	p := P011{&x, []get{get(d), get(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, get(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type set struct {
	A int
	B string
}

func (v set) Sum() int { return v.A + len(v.B) }

type D012 set
type C012 D012

type E012 struct {
	set
	C int
}

type P012 struct {
	*set
	Items []set
}

func u0012() string {
	x := set{12, "set"}
	d := D012(x)
	c := C012(d)
	c.A++
	e := E012{x, 2}
	e.B += "!"
	p := P012{&x, []set{set(d), set(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, set(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type add struct {
	A int
	B string
}

func (v add) Sum() int { return v.A + len(v.B) }

type D013 add
type C013 D013

type E013 struct {
	add
	C int
}

type P013 struct {
	*add
	Items []add
}

func u0013() string {
	x := add{13, "add"}
	d := D013(x)
	c := C013(d)
	c.A++
	e := E013{x, 2}
	e.B += "!"
	p := P013{&x, []add{add(d), add(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, add(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type remove struct {
	A int
	B string
}

func (v remove) Sum() int { return v.A + len(v.B) }

type D014 remove
type C014 D014

type E014 struct {
	remove
	C int
}

type P014 struct {
	*remove
	Items []remove
}

func u0014() string {
	x := remove{14, "remove"}
	d := D014(x)
	c := C014(d)
	c.A++
	e := E014{x, 2}
	e.B += "!"
	p := P014{&x, []remove{remove(d), remove(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, remove(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type global struct {
	A int
	B string
}

func (v global) Sum() int { return v.A + len(v.B) }

type D015 global
type C015 D015

type E015 struct {
	global
	C int
}

type P015 struct {
	*global
	Items []global
}

func u0015() string {
	x := global{15, "global"}
	d := D015(x)
	c := C015(d)
	c.A++
	e := E015{x, 2}
	e.B += "!"
	p := P015{&x, []global{global(d), global(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, global(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type managed struct {
	A int
	B string
}

func (v managed) Sum() int { return v.A + len(v.B) }

type D016 managed
type C016 D016

type E016 struct {
	managed
	C int
}

type P016 struct {
	*managed
	Items []managed
}

func u0016() string {
	x := managed{16, "managed"}
	d := D016(x)
	c := C016(d)
	c.A++
	e := E016{x, 2}
	e.B += "!"
	p := P016{&x, []managed{managed(d), managed(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, managed(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type unmanaged struct {
	A int
	B string
}

func (v unmanaged) Sum() int { return v.A + len(v.B) }

type D017 unmanaged
type C017 D017

type E017 struct {
	unmanaged
	C int
}

type P017 struct {
	*unmanaged
	Items []unmanaged
}

func u0017() string {
	x := unmanaged{17, "unmanaged"}
	d := D017(x)
	c := C017(d)
	c.A++
	e := E017{x, 2}
	e.B += "!"
	p := P017{&x, []unmanaged{unmanaged(d), unmanaged(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, unmanaged(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type notnull struct {
	A int
	B string
}

func (v notnull) Sum() int { return v.A + len(v.B) }

type D018 notnull
type C018 D018

type E018 struct {
	notnull
	C int
}

type P018 struct {
	*notnull
	Items []notnull
}

func u0018() string {
	x := notnull{18, "notnull"}
	d := D018(x)
	c := C018(d)
	c.A++
	e := E018{x, 2}
	e.B += "!"
	p := P018{&x, []notnull{notnull(d), notnull(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, notnull(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type when struct {
	A int
	B string
}

func (v when) Sum() int { return v.A + len(v.B) }

type D019 when
type C019 D019

type E019 struct {
	when
	C int
}

type P019 struct {
	*when
	Items []when
}

func u0019() string {
	x := when{19, "when"}
	d := D019(x)
	c := C019(d)
	c.A++
	e := E019{x, 2}
	e.B += "!"
	p := P019{&x, []when{when(d), when(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, when(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type and struct {
	A int
	B string
}

func (v and) Sum() int { return v.A + len(v.B) }

type D020 and
type C020 D020

type E020 struct {
	and
	C int
}

type P020 struct {
	*and
	Items []and
}

func u0020() string {
	x := and{20, "and"}
	d := D020(x)
	c := C020(d)
	c.A++
	e := E020{x, 2}
	e.B += "!"
	p := P020{&x, []and{and(d), and(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, and(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type or struct {
	A int
	B string
}

func (v or) Sum() int { return v.A + len(v.B) }

type D021 or
type C021 D021

type E021 struct {
	or
	C int
}

type P021 struct {
	*or
	Items []or
}

func u0021() string {
	x := or{21, "or"}
	d := D021(x)
	c := C021(d)
	c.A++
	e := E021{x, 2}
	e.B += "!"
	p := P021{&x, []or{or(d), or(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, or(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type with struct {
	A int
	B string
}

func (v with) Sum() int { return v.A + len(v.B) }

type D022 with
type C022 D022

type E022 struct {
	with
	C int
}

type P022 struct {
	*with
	Items []with
}

func u0022() string {
	x := with{22, "with"}
	d := D022(x)
	c := C022(d)
	c.A++
	e := E022{x, 2}
	e.B += "!"
	p := P022{&x, []with{with(d), with(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, with(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type args struct {
	A int
	B string
}

func (v args) Sum() int { return v.A + len(v.B) }

type D023 args
type C023 D023

type E023 struct {
	args
	C int
}

type P023 struct {
	*args
	Items []args
}

func u0023() string {
	x := args{23, "args"}
	d := D023(x)
	c := C023(d)
	c.A++
	e := E023{x, 2}
	e.B += "!"
	p := P023{&x, []args{args(d), args(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, args(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type field struct {
	A int
	B string
}

func (v field) Sum() int { return v.A + len(v.B) }

type D024 field
type C024 D024

type E024 struct {
	field
	C int
}

type P024 struct {
	*field
	Items []field
}

func u0024() string {
	x := field{24, "field"}
	d := D024(x)
	c := C024(d)
	c.A++
	e := E024{x, 2}
	e.B += "!"
	p := P024{&x, []field{field(d), field(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, field(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type extension struct {
	A int
	B string
}

func (v extension) Sum() int { return v.A + len(v.B) }

type D025 extension
type C025 D025

type E025 struct {
	extension
	C int
}

type P025 struct {
	*extension
	Items []extension
}

func u0025() string {
	x := extension{25, "extension"}
	d := D025(x)
	c := C025(d)
	c.A++
	e := E025{x, 2}
	e.B += "!"
	p := P025{&x, []extension{extension(d), extension(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, extension(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type nameof struct {
	A int
	B string
}

func (v nameof) Sum() int { return v.A + len(v.B) }

type D026 nameof
type C026 D026

type E026 struct {
	nameof
	C int
}

type P026 struct {
	*nameof
	Items []nameof
}

func u0026() string {
	x := nameof{26, "nameof"}
	d := D026(x)
	c := C026(d)
	c.A++
	e := E026{x, 2}
	e.B += "!"
	p := P026{&x, []nameof{nameof(d), nameof(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, nameof(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type on struct {
	A int
	B string
}

func (v on) Sum() int { return v.A + len(v.B) }

type D027 on
type C027 D027

type E027 struct {
	on
	C int
}

type P027 struct {
	*on
	Items []on
}

func u0027() string {
	x := on{27, "on"}
	d := D027(x)
	c := C027(d)
	c.A++
	e := E027{x, 2}
	e.B += "!"
	p := P027{&x, []on{on(d), on(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, on(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type by struct {
	A int
	B string
}

func (v by) Sum() int { return v.A + len(v.B) }

type D028 by
type C028 D028

type E028 struct {
	by
	C int
}

type P028 struct {
	*by
	Items []by
}

func u0028() string {
	x := by{28, "by"}
	d := D028(x)
	c := C028(d)
	c.A++
	e := E028{x, 2}
	e.B += "!"
	p := P028{&x, []by{by(d), by(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, by(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type into struct {
	A int
	B string
}

func (v into) Sum() int { return v.A + len(v.B) }

type D029 into
type C029 D029

type E029 struct {
	into
	C int
}

type P029 struct {
	*into
	Items []into
}

func u0029() string {
	x := into{29, "into"}
	d := D029(x)
	c := C029(d)
	c.A++
	e := E029{x, 2}
	e.B += "!"
	p := P029{&x, []into{into(d), into(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, into(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type join struct {
	A int
	B string
}

func (v join) Sum() int { return v.A + len(v.B) }

type D030 join
type C030 D030

type E030 struct {
	join
	C int
}

type P030 struct {
	*join
	Items []join
}

func u0030() string {
	x := join{30, "join"}
	d := D030(x)
	c := C030(d)
	c.A++
	e := E030{x, 2}
	e.B += "!"
	p := P030{&x, []join{join(d), join(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, join(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type let struct {
	A int
	B string
}

func (v let) Sum() int { return v.A + len(v.B) }

type D031 let
type C031 D031

type E031 struct {
	let
	C int
}

type P031 struct {
	*let
	Items []let
}

func u0031() string {
	x := let{31, "let"}
	d := D031(x)
	c := C031(d)
	c.A++
	e := E031{x, 2}
	e.B += "!"
	p := P031{&x, []let{let(d), let(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, let(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type orderby struct {
	A int
	B string
}

func (v orderby) Sum() int { return v.A + len(v.B) }

type D032 orderby
type C032 D032

type E032 struct {
	orderby
	C int
}

type P032 struct {
	*orderby
	Items []orderby
}

func u0032() string {
	x := orderby{32, "orderby"}
	d := D032(x)
	c := C032(d)
	c.A++
	e := E032{x, 2}
	e.B += "!"
	p := P032{&x, []orderby{orderby(d), orderby(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, orderby(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type from struct {
	A int
	B string
}

func (v from) Sum() int { return v.A + len(v.B) }

type D033 from
type C033 D033

type E033 struct {
	from
	C int
}

type P033 struct {
	*from
	Items []from
}

func u0033() string {
	x := from{33, "from"}
	d := D033(x)
	c := C033(d)
	c.A++
	e := E033{x, 2}
	e.B += "!"
	p := P033{&x, []from{from(d), from(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, from(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type group struct {
	A int
	B string
}

func (v group) Sum() int { return v.A + len(v.B) }

type D034 group
type C034 D034

type E034 struct {
	group
	C int
}

type P034 struct {
	*group
	Items []group
}

func u0034() string {
	x := group{34, "group"}
	d := D034(x)
	c := C034(d)
	c.A++
	e := E034{x, 2}
	e.B += "!"
	p := P034{&x, []group{group(d), group(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, group(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type equals struct {
	A int
	B string
}

func (v equals) Sum() int { return v.A + len(v.B) }

type D035 equals
type C035 D035

type E035 struct {
	equals
	C int
}

type P035 struct {
	*equals
	Items []equals
}

func u0035() string {
	x := equals{35, "equals"}
	d := D035(x)
	c := C035(d)
	c.A++
	e := E035{x, 2}
	e.B += "!"
	p := P035{&x, []equals{equals(d), equals(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, equals(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type ascending struct {
	A int
	B string
}

func (v ascending) Sum() int { return v.A + len(v.B) }

type D036 ascending
type C036 D036

type E036 struct {
	ascending
	C int
}

type P036 struct {
	*ascending
	Items []ascending
}

func u0036() string {
	x := ascending{36, "ascending"}
	d := D036(x)
	c := C036(d)
	c.A++
	e := E036{x, 2}
	e.B += "!"
	p := P036{&x, []ascending{ascending(d), ascending(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, ascending(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type descending struct {
	A int
	B string
}

func (v descending) Sum() int { return v.A + len(v.B) }

type D037 descending
type C037 D037

type E037 struct {
	descending
	C int
}

type P037 struct {
	*descending
	Items []descending
}

func u0037() string {
	x := descending{37, "descending"}
	d := D037(x)
	c := C037(d)
	c.A++
	e := E037{x, 2}
	e.B += "!"
	p := P037{&x, []descending{descending(d), descending(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, descending(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type alias struct {
	A int
	B string
}

func (v alias) Sum() int { return v.A + len(v.B) }

type D038 alias
type C038 D038

type E038 struct {
	alias
	C int
}

type P038 struct {
	*alias
	Items []alias
}

func u0038() string {
	x := alias{38, "alias"}
	d := D038(x)
	c := C038(d)
	c.A++
	e := E038{x, 2}
	e.B += "!"
	p := P038{&x, []alias{alias(d), alias(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, alias(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type allows struct {
	A int
	B string
}

func (v allows) Sum() int { return v.A + len(v.B) }

type D039 allows
type C039 D039

type E039 struct {
	allows
	C int
}

type P039 struct {
	*allows
	Items []allows
}

func u0039() string {
	x := allows{39, "allows"}
	d := D039(x)
	c := C039(d)
	c.A++
	e := E039{x, 2}
	e.B += "!"
	p := P039{&x, []allows{allows(d), allows(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, allows(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type object struct {
	A int
	B string
}

func (v object) Sum() int { return v.A + len(v.B) }

type D040 object
type C040 D040

type E040 struct {
	object
	C int
}

type P040 struct {
	*object
	Items []object
}

func u0040() string {
	x := object{40, "object"}
	d := D040(x)
	c := C040(d)
	c.A++
	e := E040{x, 2}
	e.B += "!"
	p := P040{&x, []object{object(d), object(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, object(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type decimal struct {
	A int
	B string
}

func (v decimal) Sum() int { return v.A + len(v.B) }

type D041 decimal
type C041 D041

type E041 struct {
	decimal
	C int
}

type P041 struct {
	*decimal
	Items []decimal
}

func u0041() string {
	x := decimal{41, "decimal"}
	d := D041(x)
	c := C041(d)
	c.A++
	e := E041{x, 2}
	e.B += "!"
	p := P041{&x, []decimal{decimal(d), decimal(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, decimal(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type sbyte struct {
	A int
	B string
}

func (v sbyte) Sum() int { return v.A + len(v.B) }

type D042 sbyte
type C042 D042

type E042 struct {
	sbyte
	C int
}

type P042 struct {
	*sbyte
	Items []sbyte
}

func u0042() string {
	x := sbyte{42, "sbyte"}
	d := D042(x)
	c := C042(d)
	c.A++
	e := E042{x, 2}
	e.B += "!"
	p := P042{&x, []sbyte{sbyte(d), sbyte(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, sbyte(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type ushort struct {
	A int
	B string
}

func (v ushort) Sum() int { return v.A + len(v.B) }

type D043 ushort
type C043 D043

type E043 struct {
	ushort
	C int
}

type P043 struct {
	*ushort
	Items []ushort
}

func u0043() string {
	x := ushort{43, "ushort"}
	d := D043(x)
	c := C043(d)
	c.A++
	e := E043{x, 2}
	e.B += "!"
	p := P043{&x, []ushort{ushort(d), ushort(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, ushort(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type ulong struct {
	A int
	B string
}

func (v ulong) Sum() int { return v.A + len(v.B) }

type D044 ulong
type C044 D044

type E044 struct {
	ulong
	C int
}

type P044 struct {
	*ulong
	Items []ulong
}

func u0044() string {
	x := ulong{44, "ulong"}
	d := D044(x)
	c := C044(d)
	c.A++
	e := E044{x, 2}
	e.B += "!"
	p := P044{&x, []ulong{ulong(d), ulong(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, ulong(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type event struct {
	A int
	B string
}

func (v event) Sum() int { return v.A + len(v.B) }

type D045 event
type C045 D045

type E045 struct {
	event
	C int
}

type P045 struct {
	*event
	Items []event
}

func u0045() string {
	x := event{45, "event"}
	d := D045(x)
	c := C045(d)
	c.A++
	e := E045{x, 2}
	e.B += "!"
	p := P045{&x, []event{event(d), event(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, event(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type operator struct {
	A int
	B string
}

func (v operator) Sum() int { return v.A + len(v.B) }

type D046 operator
type C046 D046

type E046 struct {
	operator
	C int
}

type P046 struct {
	*operator
	Items []operator
}

func u0046() string {
	x := operator{46, "operator"}
	d := D046(x)
	c := C046(d)
	c.A++
	e := E046{x, 2}
	e.B += "!"
	p := P046{&x, []operator{operator(d), operator(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, operator(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type params struct {
	A int
	B string
}

func (v params) Sum() int { return v.A + len(v.B) }

type D047 params
type C047 D047

type E047 struct {
	params
	C int
}

type P047 struct {
	*params
	Items []params
}

func u0047() string {
	x := params{47, "params"}
	d := D047(x)
	c := C047(d)
	c.A++
	e := E047{x, 2}
	e.B += "!"
	p := P047{&x, []params{params(d), params(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, params(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type readonly struct {
	A int
	B string
}

func (v readonly) Sum() int { return v.A + len(v.B) }

type D048 readonly
type C048 D048

type E048 struct {
	readonly
	C int
}

type P048 struct {
	*readonly
	Items []readonly
}

func u0048() string {
	x := readonly{48, "readonly"}
	d := D048(x)
	c := C048(d)
	c.A++
	e := E048{x, 2}
	e.B += "!"
	p := P048{&x, []readonly{readonly(d), readonly(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, readonly(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type sealed struct {
	A int
	B string
}

func (v sealed) Sum() int { return v.A + len(v.B) }

type D049 sealed
type C049 D049

type E049 struct {
	sealed
	C int
}

type P049 struct {
	*sealed
	Items []sealed
}

func u0049() string {
	x := sealed{49, "sealed"}
	d := D049(x)
	c := C049(d)
	c.A++
	e := E049{x, 2}
	e.B += "!"
	p := P049{&x, []sealed{sealed(d), sealed(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, sealed(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type virtual struct {
	A int
	B string
}

func (v virtual) Sum() int { return v.A + len(v.B) }

type D050 virtual
type C050 D050

type E050 struct {
	virtual
	C int
}

type P050 struct {
	*virtual
	Items []virtual
}

func u0050() string {
	x := virtual{50, "virtual"}
	d := D050(x)
	c := C050(d)
	c.A++
	e := E050{x, 2}
	e.B += "!"
	p := P050{&x, []virtual{virtual(d), virtual(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, virtual(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type volatile struct {
	A int
	B string
}

func (v volatile) Sum() int { return v.A + len(v.B) }

type D051 volatile
type C051 D051

type E051 struct {
	volatile
	C int
}

type P051 struct {
	*volatile
	Items []volatile
}

func u0051() string {
	x := volatile{51, "volatile"}
	d := D051(x)
	c := C051(d)
	c.A++
	e := E051{x, 2}
	e.B += "!"
	p := P051{&x, []volatile{volatile(d), volatile(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, volatile(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type checked struct {
	A int
	B string
}

func (v checked) Sum() int { return v.A + len(v.B) }

type D052 checked
type C052 D052

type E052 struct {
	checked
	C int
}

type P052 struct {
	*checked
	Items []checked
}

func u0052() string {
	x := checked{52, "checked"}
	d := D052(x)
	c := C052(d)
	c.A++
	e := E052{x, 2}
	e.B += "!"
	p := P052{&x, []checked{checked(d), checked(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, checked(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type unchecked struct {
	A int
	B string
}

func (v unchecked) Sum() int { return v.A + len(v.B) }

type D053 unchecked
type C053 D053

type E053 struct {
	unchecked
	C int
}

type P053 struct {
	*unchecked
	Items []unchecked
}

func u0053() string {
	x := unchecked{53, "unchecked"}
	d := D053(x)
	c := C053(d)
	c.A++
	e := E053{x, 2}
	e.B += "!"
	p := P053{&x, []unchecked{unchecked(d), unchecked(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, unchecked(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type base struct {
	A int
	B string
}

func (v base) Sum() int { return v.A + len(v.B) }

type D054 base
type C054 D054

type E054 struct {
	base
	C int
}

type P054 struct {
	*base
	Items []base
}

func u0054() string {
	x := base{54, "base"}
	d := D054(x)
	c := C054(d)
	c.A++
	e := E054{x, 2}
	e.B += "!"
	p := P054{&x, []base{base(d), base(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, base(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type this struct {
	A int
	B string
}

func (v this) Sum() int { return v.A + len(v.B) }

type D055 this
type C055 D055

type E055 struct {
	this
	C int
}

type P055 struct {
	*this
	Items []this
}

func u0055() string {
	x := this{55, "this"}
	d := D055(x)
	c := C055(d)
	c.A++
	e := E055{x, 2}
	e.B += "!"
	p := P055{&x, []this{this(d), this(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, this(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type class struct {
	A int
	B string
}

func (v class) Sum() int { return v.A + len(v.B) }

type D056 class
type C056 D056

type E056 struct {
	class
	C int
}

type P056 struct {
	*class
	Items []class
}

func u0056() string {
	x := class{56, "class"}
	d := D056(x)
	c := C056(d)
	c.A++
	e := E056{x, 2}
	e.B += "!"
	p := P056{&x, []class{class(d), class(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, class(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type namespace struct {
	A int
	B string
}

func (v namespace) Sum() int { return v.A + len(v.B) }

type D057 namespace
type C057 D057

type E057 struct {
	namespace
	C int
}

type P057 struct {
	*namespace
	Items []namespace
}

func u0057() string {
	x := namespace{57, "namespace"}
	d := D057(x)
	c := C057(d)
	c.A++
	e := E057{x, 2}
	e.B += "!"
	p := P057{&x, []namespace{namespace(d), namespace(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, namespace(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type using struct {
	A int
	B string
}

func (v using) Sum() int { return v.A + len(v.B) }

type D058 using
type C058 D058

type E058 struct {
	using
	C int
}

type P058 struct {
	*using
	Items []using
}

func u0058() string {
	x := using{58, "using"}
	d := D058(x)
	c := C058(d)
	c.A++
	e := E058{x, 2}
	e.B += "!"
	p := P058{&x, []using{using(d), using(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, using(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type lock struct {
	A int
	B string
}

func (v lock) Sum() int { return v.A + len(v.B) }

type D059 lock
type C059 D059

type E059 struct {
	lock
	C int
}

type P059 struct {
	*lock
	Items []lock
}

func u0059() string {
	x := lock{59, "lock"}
	d := D059(x)
	c := C059(d)
	c.A++
	e := E059{x, 2}
	e.B += "!"
	p := P059{&x, []lock{lock(d), lock(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, lock(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type stackalloc struct {
	A int
	B string
}

func (v stackalloc) Sum() int { return v.A + len(v.B) }

type D060 stackalloc
type C060 D060

type E060 struct {
	stackalloc
	C int
}

type P060 struct {
	*stackalloc
	Items []stackalloc
}

func u0060() string {
	x := stackalloc{60, "stackalloc"}
	d := D060(x)
	c := C060(d)
	c.A++
	e := E060{x, 2}
	e.B += "!"
	p := P060{&x, []stackalloc{stackalloc(d), stackalloc(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, stackalloc(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type typeof struct {
	A int
	B string
}

func (v typeof) Sum() int { return v.A + len(v.B) }

type D061 typeof
type C061 D061

type E061 struct {
	typeof
	C int
}

type P061 struct {
	*typeof
	Items []typeof
}

func u0061() string {
	x := typeof{61, "typeof"}
	d := D061(x)
	c := C061(d)
	c.A++
	e := E061{x, 2}
	e.B += "!"
	p := P061{&x, []typeof{typeof(d), typeof(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, typeof(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type sizeof struct {
	A int
	B string
}

func (v sizeof) Sum() int { return v.A + len(v.B) }

type D062 sizeof
type C062 D062

type E062 struct {
	sizeof
	C int
}

type P062 struct {
	*sizeof
	Items []sizeof
}

func u0062() string {
	x := sizeof{62, "sizeof"}
	d := D062(x)
	c := C062(d)
	c.A++
	e := E062{x, 2}
	e.B += "!"
	p := P062{&x, []sizeof{sizeof(d), sizeof(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, sizeof(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type is struct {
	A int
	B string
}

func (v is) Sum() int { return v.A + len(v.B) }

type D063 is
type C063 D063

type E063 struct {
	is
	C int
}

type P063 struct {
	*is
	Items []is
}

func u0063() string {
	x := is{63, "is"}
	d := D063(x)
	c := C063(d)
	c.A++
	e := E063{x, 2}
	e.B += "!"
	p := P063{&x, []is{is(d), is(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, is(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type as struct {
	A int
	B string
}

func (v as) Sum() int { return v.A + len(v.B) }

type D064 as
type C064 D064

type E064 struct {
	as
	C int
}

type P064 struct {
	*as
	Items []as
}

func u0064() string {
	x := as{64, "as"}
	d := D064(x)
	c := C064(d)
	c.A++
	e := E064{x, 2}
	e.B += "!"
	p := P064{&x, []as{as(d), as(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, as(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type in struct {
	A int
	B string
}

func (v in) Sum() int { return v.A + len(v.B) }

type D065 in
type C065 D065

type E065 struct {
	in
	C int
}

type P065 struct {
	*in
	Items []in
}

func u0065() string {
	x := in{65, "in"}
	d := D065(x)
	c := C065(d)
	c.A++
	e := E065{x, 2}
	e.B += "!"
	p := P065{&x, []in{in(d), in(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, in(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type out struct {
	A int
	B string
}

func (v out) Sum() int { return v.A + len(v.B) }

type D066 out
type C066 D066

type E066 struct {
	out
	C int
}

type P066 struct {
	*out
	Items []out
}

func u0066() string {
	x := out{66, "out"}
	d := D066(x)
	c := C066(d)
	c.A++
	e := E066{x, 2}
	e.B += "!"
	p := P066{&x, []out{out(d), out(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, out(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type ref struct {
	A int
	B string
}

func (v ref) Sum() int { return v.A + len(v.B) }

type D067 ref
type C067 D067

type E067 struct {
	ref
	C int
}

type P067 struct {
	*ref
	Items []ref
}

func u0067() string {
	x := ref{67, "ref"}
	d := D067(x)
	c := C067(d)
	c.A++
	e := E067{x, 2}
	e.B += "!"
	p := P067{&x, []ref{ref(d), ref(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, ref(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type internal struct {
	A int
	B string
}

func (v internal) Sum() int { return v.A + len(v.B) }

type D068 internal
type C068 D068

type E068 struct {
	internal
	C int
}

type P068 struct {
	*internal
	Items []internal
}

func u0068() string {
	x := internal{68, "internal"}
	d := D068(x)
	c := C068(d)
	c.A++
	e := E068{x, 2}
	e.B += "!"
	p := P068{&x, []internal{internal(d), internal(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, internal(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type protected struct {
	A int
	B string
}

func (v protected) Sum() int { return v.A + len(v.B) }

type D069 protected
type C069 D069

type E069 struct {
	protected
	C int
}

type P069 struct {
	*protected
	Items []protected
}

func u0069() string {
	x := protected{69, "protected"}
	d := D069(x)
	c := C069(d)
	c.A++
	e := E069{x, 2}
	e.B += "!"
	p := P069{&x, []protected{protected(d), protected(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, protected(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type public struct {
	A int
	B string
}

func (v public) Sum() int { return v.A + len(v.B) }

type D070 public
type C070 D070

type E070 struct {
	public
	C int
}

type P070 struct {
	*public
	Items []public
}

func u0070() string {
	x := public{70, "public"}
	d := D070(x)
	c := C070(d)
	c.A++
	e := E070{x, 2}
	e.B += "!"
	p := P070{&x, []public{public(d), public(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, public(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type private struct {
	A int
	B string
}

func (v private) Sum() int { return v.A + len(v.B) }

type D071 private
type C071 D071

type E071 struct {
	private
	C int
}

type P071 struct {
	*private
	Items []private
}

func u0071() string {
	x := private{71, "private"}
	d := D071(x)
	c := C071(d)
	c.A++
	e := E071{x, 2}
	e.B += "!"
	p := P071{&x, []private{private(d), private(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, private(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type static struct {
	A int
	B string
}

func (v static) Sum() int { return v.A + len(v.B) }

type D072 static
type C072 D072

type E072 struct {
	static
	C int
}

type P072 struct {
	*static
	Items []static
}

func u0072() string {
	x := static{72, "static"}
	d := D072(x)
	c := C072(d)
	c.A++
	e := E072{x, 2}
	e.B += "!"
	p := P072{&x, []static{static(d), static(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, static(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type abstract struct {
	A int
	B string
}

func (v abstract) Sum() int { return v.A + len(v.B) }

type D073 abstract
type C073 D073

type E073 struct {
	abstract
	C int
}

type P073 struct {
	*abstract
	Items []abstract
}

func u0073() string {
	x := abstract{73, "abstract"}
	d := D073(x)
	c := C073(d)
	c.A++
	e := E073{x, 2}
	e.B += "!"
	p := P073{&x, []abstract{abstract(d), abstract(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, abstract(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type override struct {
	A int
	B string
}

func (v override) Sum() int { return v.A + len(v.B) }

type D074 override
type C074 D074

type E074 struct {
	override
	C int
}

type P074 struct {
	*override
	Items []override
}

func u0074() string {
	x := override{74, "override"}
	d := D074(x)
	c := C074(d)
	c.A++
	e := E074{x, 2}
	e.B += "!"
	p := P074{&x, []override{override(d), override(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, override(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type extern struct {
	A int
	B string
}

func (v extern) Sum() int { return v.A + len(v.B) }

type D075 extern
type C075 D075

type E075 struct {
	extern
	C int
}

type P075 struct {
	*extern
	Items []extern
}

func u0075() string {
	x := extern{75, "extern"}
	d := D075(x)
	c := C075(d)
	c.A++
	e := E075{x, 2}
	e.B += "!"
	p := P075{&x, []extern{extern(d), extern(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, extern(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type implicit struct {
	A int
	B string
}

func (v implicit) Sum() int { return v.A + len(v.B) }

type D076 implicit
type C076 D076

type E076 struct {
	implicit
	C int
}

type P076 struct {
	*implicit
	Items []implicit
}

func u0076() string {
	x := implicit{76, "implicit"}
	d := D076(x)
	c := C076(d)
	c.A++
	e := E076{x, 2}
	e.B += "!"
	p := P076{&x, []implicit{implicit(d), implicit(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, implicit(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type explicit struct {
	A int
	B string
}

func (v explicit) Sum() int { return v.A + len(v.B) }

type D077 explicit
type C077 D077

type E077 struct {
	explicit
	C int
}

type P077 struct {
	*explicit
	Items []explicit
}

func u0077() string {
	x := explicit{77, "explicit"}
	d := D077(x)
	c := C077(d)
	c.A++
	e := E077{x, 2}
	e.B += "!"
	p := P077{&x, []explicit{explicit(d), explicit(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, explicit(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type delegate struct {
	A int
	B string
}

func (v delegate) Sum() int { return v.A + len(v.B) }

type D078 delegate
type C078 D078

type E078 struct {
	delegate
	C int
}

type P078 struct {
	*delegate
	Items []delegate
}

func u0078() string {
	x := delegate{78, "delegate"}
	d := D078(x)
	c := C078(d)
	c.A++
	e := E078{x, 2}
	e.B += "!"
	p := P078{&x, []delegate{delegate(d), delegate(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, delegate(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type enum struct {
	A int
	B string
}

func (v enum) Sum() int { return v.A + len(v.B) }

type D079 enum
type C079 D079

type E079 struct {
	enum
	C int
}

type P079 struct {
	*enum
	Items []enum
}

func u0079() string {
	x := enum{79, "enum"}
	d := D079(x)
	c := C079(d)
	c.A++
	e := E079{x, 2}
	e.B += "!"
	p := P079{&x, []enum{enum(d), enum(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, enum(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type foreach struct {
	A int
	B string
}

func (v foreach) Sum() int { return v.A + len(v.B) }

type D080 foreach
type C080 D080

type E080 struct {
	foreach
	C int
}

type P080 struct {
	*foreach
	Items []foreach
}

func u0080() string {
	x := foreach{80, "foreach"}
	d := D080(x)
	c := C080(d)
	c.A++
	e := E080{x, 2}
	e.B += "!"
	p := P080{&x, []foreach{foreach(d), foreach(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, foreach(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type do struct {
	A int
	B string
}

func (v do) Sum() int { return v.A + len(v.B) }

type D081 do
type C081 D081

type E081 struct {
	do
	C int
}

type P081 struct {
	*do
	Items []do
}

func u0081() string {
	x := do{81, "do"}
	d := D081(x)
	c := C081(d)
	c.A++
	e := E081{x, 2}
	e.B += "!"
	p := P081{&x, []do{do(d), do(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, do(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type while struct {
	A int
	B string
}

func (v while) Sum() int { return v.A + len(v.B) }

type D082 while
type C082 D082

type E082 struct {
	while
	C int
}

type P082 struct {
	*while
	Items []while
}

func u0082() string {
	x := while{82, "while"}
	d := D082(x)
	c := C082(d)
	c.A++
	e := E082{x, 2}
	e.B += "!"
	p := P082{&x, []while{while(d), while(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, while(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type try struct {
	A int
	B string
}

func (v try) Sum() int { return v.A + len(v.B) }

type D083 try
type C083 D083

type E083 struct {
	try
	C int
}

type P083 struct {
	*try
	Items []try
}

func u0083() string {
	x := try{83, "try"}
	d := D083(x)
	c := C083(d)
	c.A++
	e := E083{x, 2}
	e.B += "!"
	p := P083{&x, []try{try(d), try(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, try(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type catch struct {
	A int
	B string
}

func (v catch) Sum() int { return v.A + len(v.B) }

type D084 catch
type C084 D084

type E084 struct {
	catch
	C int
}

type P084 struct {
	*catch
	Items []catch
}

func u0084() string {
	x := catch{84, "catch"}
	d := D084(x)
	c := C084(d)
	c.A++
	e := E084{x, 2}
	e.B += "!"
	p := P084{&x, []catch{catch(d), catch(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, catch(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type finally struct {
	A int
	B string
}

func (v finally) Sum() int { return v.A + len(v.B) }

type D085 finally
type C085 D085

type E085 struct {
	finally
	C int
}

type P085 struct {
	*finally
	Items []finally
}

func u0085() string {
	x := finally{85, "finally"}
	d := D085(x)
	c := C085(d)
	c.A++
	e := E085{x, 2}
	e.B += "!"
	p := P085{&x, []finally{finally(d), finally(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, finally(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type throw struct {
	A int
	B string
}

func (v throw) Sum() int { return v.A + len(v.B) }

type D086 throw
type C086 D086

type E086 struct {
	throw
	C int
}

type P086 struct {
	*throw
	Items []throw
}

func u0086() string {
	x := throw{86, "throw"}
	d := D086(x)
	c := C086(d)
	c.A++
	e := E086{x, 2}
	e.B += "!"
	p := P086{&x, []throw{throw(d), throw(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, throw(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type null struct {
	A int
	B string
}

func (v null) Sum() int { return v.A + len(v.B) }

type D087 null
type C087 D087

type E087 struct {
	null
	C int
}

type P087 struct {
	*null
	Items []null
}

func u0087() string {
	x := null{87, "null"}
	d := D087(x)
	c := C087(d)
	c.A++
	e := E087{x, 2}
	e.B += "!"
	p := P087{&x, []null{null(d), null(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, null(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type void struct {
	A int
	B string
}

func (v void) Sum() int { return v.A + len(v.B) }

type D088 void
type C088 D088

type E088 struct {
	void
	C int
}

type P088 struct {
	*void
	Items []void
}

func u0088() string {
	x := void{88, "void"}
	d := D088(x)
	c := C088(d)
	c.A++
	e := E088{x, 2}
	e.B += "!"
	p := P088{&x, []void{void(d), void(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, void(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type char struct {
	A int
	B string
}

func (v char) Sum() int { return v.A + len(v.B) }

type D089 char
type C089 D089

type E089 struct {
	char
	C int
}

type P089 struct {
	*char
	Items []char
}

func u0089() string {
	x := char{89, "char"}
	d := D089(x)
	c := C089(d)
	c.A++
	e := E089{x, 2}
	e.B += "!"
	p := P089{&x, []char{char(d), char(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, char(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type short struct {
	A int
	B string
}

func (v short) Sum() int { return v.A + len(v.B) }

type D090 short
type C090 D090

type E090 struct {
	short
	C int
}

type P090 struct {
	*short
	Items []short
}

func u0090() string {
	x := short{90, "short"}
	d := D090(x)
	c := C090(d)
	c.A++
	e := E090{x, 2}
	e.B += "!"
	p := P090{&x, []short{short(d), short(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, short(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type long struct {
	A int
	B string
}

func (v long) Sum() int { return v.A + len(v.B) }

type D091 long
type C091 D091

type E091 struct {
	long
	C int
}

type P091 struct {
	*long
	Items []long
}

func u0091() string {
	x := long{91, "long"}
	d := D091(x)
	c := C091(d)
	c.A++
	e := E091{x, 2}
	e.B += "!"
	p := P091{&x, []long{long(d), long(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, long(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

type double struct {
	A int
	B string
}

func (v double) Sum() int { return v.A + len(v.B) }

type D092 double
type C092 D092

type E092 struct {
	double
	C int
}

type P092 struct {
	*double
	Items []double
}

func u0092() string {
	x := double{92, "double"}
	d := D092(x)
	c := C092(d)
	c.A++
	e := E092{x, 2}
	e.B += "!"
	p := P092{&x, []double{double(d), double(c)}}
	p.A += 10
	return fmt.Sprint(d.A, d.B, c.A, double(c).Sum(), e.A, e.B, e.Sum(), x.A, p.Items[1].A, len(p.Items), fmt.Sprintf("%T %T %T", x, d, e))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	show(19, u0019)
	show(20, u0020)
	show(21, u0021)
	show(22, u0022)
	show(23, u0023)
	show(24, u0024)
	show(25, u0025)
	show(26, u0026)
	show(27, u0027)
	show(28, u0028)
	show(29, u0029)
	show(30, u0030)
	show(31, u0031)
	show(32, u0032)
	show(33, u0033)
	show(34, u0034)
	show(35, u0035)
	show(36, u0036)
	show(37, u0037)
	show(38, u0038)
	show(39, u0039)
	show(40, u0040)
	show(41, u0041)
	show(42, u0042)
	show(43, u0043)
	show(44, u0044)
	show(45, u0045)
	show(46, u0046)
	show(47, u0047)
	show(48, u0048)
	show(49, u0049)
	show(50, u0050)
	show(51, u0051)
	show(52, u0052)
	show(53, u0053)
	show(54, u0054)
	show(55, u0055)
	show(56, u0056)
	show(57, u0057)
	show(58, u0058)
	show(59, u0059)
	show(60, u0060)
	show(61, u0061)
	show(62, u0062)
	show(63, u0063)
	show(64, u0064)
	show(65, u0065)
	show(66, u0066)
	show(67, u0067)
	show(68, u0068)
	show(69, u0069)
	show(70, u0070)
	show(71, u0071)
	show(72, u0072)
	show(73, u0073)
	show(74, u0074)
	show(75, u0075)
	show(76, u0076)
	show(77, u0077)
	show(78, u0078)
	show(79, u0079)
	show(80, u0080)
	show(81, u0081)
	show(82, u0082)
	show(83, u0083)
	show(84, u0084)
	show(85, u0085)
	show(86, u0086)
	show(87, u0087)
	show(88, u0088)
	show(89, u0089)
	show(90, u0090)
	show(91, u0091)
	show(92, u0092)
}
