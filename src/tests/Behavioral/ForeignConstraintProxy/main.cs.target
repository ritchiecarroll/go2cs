namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using b1 = ForeignConstraintProxy.b1_package;
using elem = ForeignConstraintProxy.elem_package;
using lib = ForeignConstraintProxy.lib_package;
using ForeignConstraintProxy;

partial class main_package {

partial struct mnode {
    internal nint k;
}

internal static bool Less(this ref mnode n, ж<mnode> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return n.k < o.k;
}

partial struct age /*num:nint*/;

internal static bool Less(this age a, age b) { return a < b; }

internal static void main() {
    fmt.Println(new lib.Ord2<age, lib.LesserΔshapeDyn<age, age>>(V: 3).Below((age)5), new lib.Ord<age, lib.Ord_TΔshapeDyn<age, age>>(V: 3).Below((age)2));
    fmt.Println(new lib.Ord2<ж<mnode>, lib.LesserΔshapeDyn<ж<mnode>, ж<mnode>>>(V: Ꮡ(new mnode(1))).Below(Ꮡ(new mnode(0))), new lib.Ord<ж<mnode>, lib.Ord_TΔshapeDyn<ж<mnode>, ж<mnode>>>(V: Ꮡ(new mnode(1))).Below(Ꮡ(new mnode(4))));

    fmt.Println(new lib.Ord2<ж<elem.Node>, lib.LesserΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>(V: Ꮡ(new elem.Node(K: 1))).Below(Ꮡ(new elem.Node(K: 0))), new lib.Ord<ж<elem.Node>, lib.Ord_TΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>(V: Ꮡ(new elem.Node(K: 1))).Below(Ꮡ(new elem.Node(K: 4))));

    var v = b1.Make(2);
    lib.Ord2<ж<elem.Node>, lib.LesserΔshapeDyn<ж<elem.Node>, ж<elem.Node>>> w = v;
    any a = v;
    var (x, ok) = a._<lib.Ord2<ж<elem.Node>, lib.LesserΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>>(ᐧ);
    fmt.Println(w.Below(Ꮡ(new elem.Node(K: 3))), ok, x.Below(Ꮡ(new elem.Node(K: 1))));
    fmt.Printf("%T\n"u8, v);
    fmt.Println(AreEqual(reflect.TypeOf(v), reflect.TypeOf(new lib.Ord2<ж<elem.Node>, lib.LesserΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>())));

    var vi = b1.MakeInline(2);
    lib.Ord<ж<elem.Node>, lib.Ord_TΔshapeDyn<ж<elem.Node>, ж<elem.Node>>> wi = vi;
    any ai = vi;
    var (xi, oki) = ai._<lib.Ord<ж<elem.Node>, lib.Ord_TΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>>(ᐧ);
    fmt.Println(wi.Below(Ꮡ(new elem.Node(K: 3))), oki, xi.Below(Ꮡ(new elem.Node(K: 1))));
    fmt.Printf("%T\n"u8, vi);
    fmt.Println(AreEqual(reflect.TypeOf(vi), reflect.TypeOf(new lib.Ord<ж<elem.Node>, lib.Ord_TΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>())));

    var z = reflect.New(reflect.TypeOf(v)).Elem();
    z.Field(0).Set(reflect.ValueOf(Ꮡ(new elem.Node(K: 9))));
    fmt.Println(z.Interface()._<lib.Ord2<ж<elem.Node>, lib.LesserΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>>().Below(Ꮡ(new elem.Node(K: 1))), z.Field(0).Type(), z.Field(0).Kind());
    var zi = reflect.New(reflect.TypeOf(vi)).Elem();
    zi.Field(0).Set(reflect.ValueOf(Ꮡ(new elem.Node(K: 0))));
    fmt.Println(zi.Interface()._<lib.Ord<ж<elem.Node>, lib.Ord_TΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>>().Below(Ꮡ(new elem.Node(K: 1))), zi.Field(0).Type(), zi.Field(0).Elem().Field(0).Int());

    var one = [GoFunc("main.func1")] () => Ꮡ(new mnode(1));
    fmt.Println(new lib.Make2<lib.жLesser<mnode>>(New: () => one()).Below(Ꮡ(new mnode(0))), new lib.Make<lib.жMake_T<mnode>>(New: () => one()).Below(Ꮡ(new mnode(4))));
    var node = [GoFunc("main.func2")] () => Ꮡ(new elem.Node(K: 1));
    fmt.Println(new lib.Make2<lib.жLesser<elem.Node>>(New: () => node()).Below(Ꮡ(new elem.Node(K: 0))), new lib.Make<lib.жMake_T<elem.Node>>(New: () => node()).Below(Ꮡ(new elem.Node(K: 4))));

    var m = b1.Maker(2);
    any am = m;
    var (xm, okm) = am._<lib.Make2<lib.жLesser<elem.Node>>>(ᐧ);
    fmt.Println(okm, xm.Below(Ꮡ(new elem.Node(K: 1))), AreEqual(reflect.TypeOf(m), reflect.TypeOf(new lib.Make2<lib.жLesser<elem.Node>>())));
    fmt.Printf("%T\n"u8, m);
    var mi = b1.MakerInline(2);
    any ami = mi;
    var (xmi, okmi) = ami._<lib.Make<lib.жMake_T<elem.Node>>>(ᐧ);
    fmt.Println(okmi, xmi.Below(Ꮡ(new elem.Node(K: 1))), AreEqual(reflect.TypeOf(mi), reflect.TypeOf(new lib.Make<lib.жMake_T<elem.Node>>())));
}

} // end main_package
