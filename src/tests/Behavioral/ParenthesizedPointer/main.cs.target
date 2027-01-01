namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnamer = variadic<main_package.namer>;

partial class main_package {

partial struct box {
    internal nint n;
}

internal static @string Name(this ref box b) { return fmt.Sprint("box ", b.n); }

partial interface namer {
    @string Name();
}

partial struct named /*ж<box>*/;

partial struct holder {
    internal ж<box> b;
    internal namer i;
}

internal static partial @string show(namer n) { return n.Name(); }
internal static void bump(ref box b) { b.n++; }

internal static nint count(params ꓸꓸꓸnamer nʗp) {
    var n = nʗp.sslice();

    return len(n);
}

internal static @string kind(any a) { return fmt.Sprintf("%T"u8, a); }

internal static ж<box> same(ж<box> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n++;
    return Ꮡp;
}

internal static namer asNamer(ж<box> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n++;
    return new boxжnamer(Ꮡp);
}

internal static ж<T> first<T>(ж<T> p) { return p; }

internal static P whole<P>(P p)
    where P : /* ~*ParenthesizedPointer.box */ ICorePointer<P, box>
{
    var x = p;
    return x;
}

internal static (ж<box>, any) pair(ж<box> p) { return (p, p.OrTypedNil()); }

internal static nint alias(ж<box> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var x = Ꮡp;
    x.n++;

    ж<box> y = Ꮡp, z = Ꮡp;
    y.n++;
    z.n++;

    return p.n;
}

internal static nint grow(this ж<box> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var x = Ꮡb;
    x.n++;
    return b.n;
}

internal static @string arguments(ж<box> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n++;
    bump(ref (Ꮡp).DerefOrNull());
    return fmt.Sprint(show(new boxжnamer(Ꮡp)), show(new boxжnamer(Ꮡp)), count(new boxжnamer(Ꮡp), new boxжnamer(Ꮡp)), kind(Ꮡp.OrTypedNil()), " ", p.n);
}

internal static partial @string assign(ж<box> p) {
    ж<box> y = p;
    namer z = new boxжnamer(p);
    z = new boxжnamer(p);
    y.n++;
    return z.Name();
}

internal static partial @string composite(ж<box> p) {
    var h = new holder(p, new boxжnamer(p));
    var k = new holder(b: p, i: new boxжnamer(p));
    h.b.n++;
    k.b.n++;
    var s = slice<ж<box>>([p]);
    var t = slice<namer>([new boxжnamer(p)]);
    var m = new map<ж<box>, namer>{[p] = new boxжnamer(p)};
    s[0].n++;
    return fmt.Sprint(h.i.Name(), " ", k.i.Name(), " ", t[0].Name(), " ", m[p].Name());
}

internal static partial @string others(ж<box> Ꮡp, ж<box> q, named n) {
    ref var p = ref Ꮡp.DerefOrNull();

    var ch = new channel<namer>(1);
    ch.ᐸꟷ(new boxжnamer(Ꮡp));
    [GoFunc("others.func1")] namer f() => new boxжnamer(Ꮡp);
    var c = ((namer)new boxжnamer(Ꮡp));
    var m = n;
    m.n++;
    p.n++;
    var evalᴛ1 = ᐸꟷ(ch);
    var evalᴛ2 = (evalᴛ1).Name();
    var evalᴛ3 = f();
    var evalᴛ4 = evalᴛ3.Name();
    var evalᴛ5 = c.Name();
    var evalᴛ6 = Ꮡp == q;
    var evalᴛ7 = Ꮡp != nil;
    var evalᴛ8 = p.Name();
    return fmt.Sprint(evalᴛ2, " ", evalᴛ4, " ", evalᴛ5, " ", evalᴛ6, evalᴛ7, (p).n, evalᴛ8);
}

internal static void main() {
    var b = Ꮡ(new box(1));
    fmt.Println(alias(b), b.n);
    fmt.Println(b.grow(), b.n);
    fmt.Println(show(new boxжnamer(same(b))), show(asNamer(b)), first(b) == b, whole(new named(b)) == new named(b));

    var (p, a) = pair(b);
    fmt.Println(p == b, AreEqual(a, ((any)b.OrTypedNil())));
    fmt.Println(arguments(b));
    fmt.Println(assign(b), composite(b));
    fmt.Println(others(b, b, b));
}

} // end main_package
