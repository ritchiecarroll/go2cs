namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct P {
    internal nint n;
}

public static @string Show(this ref P p) { return fmt.Sprint("P", p.n); }

partial class PP /*ж<P>*/;

partial interface Shower {
    @string Show();
}

internal static any toAny(ж<P> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    return (any)v.OrTypedNil();
}

internal static any toAnyParen(ж<P> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    return (any)(v).OrTypedNil();
}

internal static any toEmptyLiteral(ж<P> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    return (any)(~v);
}

internal static PP toNamed(ж<P> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    return new PP(v);
}

internal static Shower toShower(ж<P> v) { return ((Shower)new PжShower(v)); }

internal static nint bump(ж<P> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    v.n++;
    return ((any)v.OrTypedNil())._<ж<P>>().n;
}

internal static @string describe<T>(ж<T> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    var (s, ok) = ((any)v.OrTypedNil())._<fmt.Stringer>(ᐧ); if (ok) {
        return s.String();
    }
    return "plain";
}

internal static slice<any> store<T>(ж<T> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    return [Ꮡv.OrTypedNil(), (any)v.OrTypedNil()];
}

public static @string String(this P p) { return fmt.Sprint("p", p.n); }

internal static void main() {
    var p = Ꮡ(new P(3));
    var (q, ok) = toAny(p)._<ж<P>>(ᐧ);
    fmt.Println(ok, q == p);
    fmt.Println(toAnyParen(p)._<ж<P>>() == p, toEmptyLiteral(p)._<ж<P>>() == p);
    fmt.Println((ж<P>)(toNamed(p)) == p, toShower(p).Show());

    var a = toEmptyLiteral(p);
    p.n = 9;
    fmt.Println(a._<ж<P>>().n);
    nint n = bump(p);
    fmt.Println(n, p.n);

    ж<P> np = default;
    fmt.Println(toAny(np) == nil, toAny(np)._<ж<P>>() == nil, toEmptyLiteral(np) == nil);

    fmt.Println(describe(p), describe(@new<nint>()));
    var s = store(p);
    fmt.Println(AreEqual(s[0], s[1]), s[0]._<ж<P>>() == p);

    var r = Ꮡ(new P(5));
    var b = (any)(~r);
    r.n = 6;
    fmt.Println(b._<ж<P>>().n);

    var x = (any)7;
    var (_, isInt) = x._<nint>(ᐧ);
    var y = (any)2.5D;
    var (_, isFloat) = y._<float64>(ᐧ);
    var z = (any)((rune)'a');
    var (_, isRune) = z._<rune>(ᐧ);
    fmt.Println(isInt, isFloat, isRune, AreEqual(x, ((any)(nint)7)));
}

} // end main_package
