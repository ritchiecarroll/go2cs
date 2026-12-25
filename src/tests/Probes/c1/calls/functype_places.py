# functype_places.py : run in an empty directory; writes main.go. A func type in every place of a method set, a field and a call.
shapes={'par':('func([4]byte)','func([4]byte) {}'),'res':('func() [4]byte','func() (r [4]byte) { return }'),'npar':('func(func([4]byte))','func(func([4]byte)) {}'),'nres':('func(func() [4]byte)','func(func() [4]byte) {}'),'rpar':('func() func([4]byte)','func() func([4]byte) { return nil }'),'sl':('func([][4]byte)','func([][4]byte) {}'),'ptr':('func(*[4]byte)','func(*[4]byte) {}'),'mp':('func(map[[4]byte]int)','func(map[[4]byte]int) {}'),'rsl':('func() [][4]byte','func() [][4]byte { return nil }')}
o=['package main','import ("fmt"; "reflect")','type C struct{}']
m=['func main() {','c := &C{}']
for n,(t,l) in shapes.items():
    o+= [f'func f{n}{l[4:]}', f'func (*C) In{n}(f {t}) {{}}', f'func (*C) Out{n}() (f {t}) {{ return f{n} }}', f'func in{n}(f {t}) {{}}', f'func out{n}() (f {t}) {{ return f{n} }}', f'type S{n} struct {{ F {t} }}']
    m+= [f'show("{n}", reflect.TypeOf(f{n}), reflect.TypeOf({l}), reflect.TypeOf(in{n}).In(0), reflect.TypeOf(out{n}).Out(0), reflect.TypeOf(S{n}{{}}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.In{n}).In(0), reflect.TypeOf(c.Out{n}).Out(0), reflect.ValueOf(c).MethodByName("In{n}").Type().In(0), reflect.TypeOf(func(f {t}) {{}}).In(0), reflect.ValueOf(out{n}).Call(nil)[0].Type(), reflect.ValueOf(S{n}{{f{n}}}).Field(0).Type(), reflect.TypeOf(({t})(nil)), reflect.TypeFor[{t}](), reflect.TypeOf((*{t})(nil)).Elem(), reflect.TypeOf([]{t}{{}}).Elem())']
m+=['}']
o+=['''func show(n string, base reflect.Type, ts ...reflect.Type) {
	s := ""
	for _, t := range ts { if t == base { s += "=" } else { s += "." } }
	fmt.Printf("%-5s %s %v\\n", n, s, base)
}''']
open('main.go','w').write('\n'.join(o+m)+'\n')
