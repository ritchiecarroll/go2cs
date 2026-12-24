namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct S {
    internal nint f;
    internal @string g;
}

partial struct PS /*ж<S>*/;

partial struct Quad /*[2]nint*/;
/*[2]*/ partial struct PQ /*ж<Quad>*/;
/*[2]*/ partial struct PA /*ж<array<nint>>*/;
partial struct PL /*ж<slice<nint>>*/;
partial struct PM /*ж<map<@string, nint>>*/;

partial struct Outer {
    internal slice<PS> list;
    internal map<@string, PS> m;
}

internal static slice<ж<S>> plain() { return [Ꮡ(new S(f: 1)), Ꮡ(new S(2, "two")), Ꮡ(new S()), default]; }
internal static slice<PS> defined() { return [Ꮡ(new S(f: 3)), Ꮡ(new S(4, "four")), Ꮡ(new S()), default]; }

internal static slice<ж<S>> overPointer()
    /* where P : *S (erased: P renders as ж<S>) */
{ return [Ꮡ(new S(f: 5)), Ꮡ(new S(6, "six"u8)), default]; }
internal static slice<P> overDefined<P>()
    where P : /* go2cs/ElidedPointerLiteral.PS */ ICorePointer<P, S>
{ return [P.FromBox(Ꮡ(new S(f: 7))), P.FromBox(Ꮡ(new S()))]; }
internal static slice<P> overTilde<P>()
    where P : /* ~*go2cs/ElidedPointerLiteral.S */ ICorePointer<P, S>
{ return [P.FromBox(Ꮡ(new S(f: 8)))]; }
internal static /*[2]*/ array<ж<S>> Δarray()
    /* where P : *S (erased: P renders as ж<S>) */
{ return new array<ж<S>>(2){[1] = Ꮡ(new S(f: 9))}; }
internal static map<nint, P> values<P>()
    where P : /* ~*go2cs/ElidedPointerLiteral.S */ ICorePointer<P, S>
{ return new map<nint, P>{[1] = P.FromBox(Ꮡ(new S(f: 10)))}; }
internal static slice<ж<slice<T>>> ofElem<T>(T v)
    /* where P : *[]T (erased: P renders as ж<slice<T>>) */
{
    v = v.ΔCopy();

    return [Ꮡ(slice<T>([v.ΔCopy(), v.ΔCopy()]))];
}

internal static void main() {
    foreach (var (_, p) in range(plain())) {
        fmt.Print(p == nil, " ");
    }
    fmt.Println();
    foreach (var (_, p) in range(defined())) {
        if (p != nil) {
            fmt.Print(p.f, p.g, " ");
        } else {
            fmt.Print("nil ");
        }
    }
    fmt.Println();
    var a = overPointer();
    fmt.Println(a[0].f, a[1].g, a[2] == nil, len(a));
    var b = overDefined<PS>();
    fmt.Println(b[0].f, b[1].f, b[0] != b[1]);
    var c = overTilde<PS>();
    c[0].f++;
    var evalᴛ1 = overTilde<ж<S>>();
    fmt.Println(c[0].f, evalᴛ1[0].f);
    var d = Δarray();
    fmt.Println(d[0] == nil, d[1].f);
    var evalᴛ2 = values<PS>();
    var evalᴛ3 = values<ж<S>>();
    fmt.Println(evalᴛ2[1].f, evalᴛ3[1].f);
    fmt.Println(ofElem<@string>((@string)"x")[0].ValueSlot);

    var arr = new array<PS>(3){[2] = Ꮡ(new S(f: 11))};
    var m = new map<@string, PS>{["a"] = Ꮡ(new S(f: 12))};
    var keys = new map<PS, nint>{[Ꮡ(new S(f: 13))] = 1};
    foreach (var (k, v) in keys) {
        fmt.Println(k.f, v);
    }
    var nested = slice<slice<PS>>([[Ꮡ(new S(f: 14))], [Ꮡ(new S(f: 15)), default]]);
    fmt.Println(arr[2].f, arr[0] == nil, m["a"].f, nested[1][0].f, nested[1][1] == nil);
    var o = new Outer(list: [Ꮡ(new S(f: 16))], m: new map<@string, PS>{["k"] = Ꮡ(new S(f: 17))});
    fmt.Println(o.list[0].f, o.m["k"].f);
    var q = slice<PQ>([Ꮡ(new Quad(new nint[]{1, 2}.array()))]);
    var r = slice<PA>([Ꮡ(array<nint>([3, 4]))]);
    var l = slice<PL>([Ꮡ(slice<nint>([5, 6, 7]))]);
    var n = slice<PM>([Ꮡ(new map<@string, nint>{["n"] = 8})]);
    fmt.Println(q[0].Value[1], r[0].Value[0], len(l[0].ValueSlot), (n[0].ValueSlot)["n"]);

    var (x, y) = (defined(), defined());
    x[0].f = 100;
    fmt.Println(x[0].f, y[0].f, x[0] == y[0]);
    fmt.Printf("%T %T\n"u8, x[0], a[0].OrTypedNil());
}

} // end main_package
