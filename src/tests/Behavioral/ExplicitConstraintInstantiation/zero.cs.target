namespace go;

using fmt = fmt_package;
using lib = ExplicitConstraintInstantiation.lib_package;
using ExplicitConstraintInstantiation;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial interface namer {
    @string Name();
}

partial interface both :
    lib.Namer
{
    nint Extra();
}

partial interface embeds :
    namer
{
    nint Extra();
}

partial struct pod {
    internal @string n;
}

internal static @string Name(this ж<pod> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "<nil>";
    }
    return p.n;
}
internal static nint Extra(this ref pod p) { return 9; }
internal static bool Take(this ж<pod> Ꮡp, nint i) { return Ꮡp == nil; }

partial struct val /*@string*/;

internal static @string Name(this val v) { return "v"u8 + ((@string)v); }
internal static nint Extra(this val v) { return len(v); }

internal static any zeroSlice<T>(slice<T> xs) {
    T z = builtin.GoZero<T>();
    return (z).OrTypedNilOf();
}

internal static slice<any> slot<T>(slice<T> xs) {
    T z = builtin.GoZero<T>();
    return slice<any>([(z).OrTypedNilOf(), len(xs)]);
}

internal static namer send<T, TΔnamer>(slice<T> xs)
    where TΔnamer : struct, namerΔshape<T>
{
    var c = new channel<namer>(1);
    T z = builtin.GoZero<T>();
    c.ᐸꟷ(((any)(z.ΔCopy()).OrTypedNilOf())?._<namer>());
    return ᐸꟷ(c);
}

internal static @string missing<T, TΔnamer>(slice<T> xs)
    where TΔnamer : struct, namerΔshape<T>
{
    var m = new map<@string, T>{};
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        m[TΔnamer.Name(x)] = x.ΔCopy();
    }
    return TΔnamer.Name(m["none"]) + TΔnamer.Name(m["a"]);
}

internal static @string /*s*/ made<T, TΔnamer>(slice<T> xs)
    where TΔnamer : struct, namerΔshape<T>
{
    @string s = default;

    foreach (var (_, p) in range(new slice<T>(2))) {
        s += TΔnamer.Name(p);
    }
    return s + TΔnamer.Name((@new<T>().ValueSlot));
}

internal static namer zero<T, TΔboth>()
    where TΔboth : struct, bothΔshape<T>
{
    T z = builtin.GoZero<T>();
    return ((any)(z).OrTypedNilOf())?._<namer>();
}

internal static namer zeroE<T, TΔembeds>(T _)
    where TΔembeds : struct, embedsΔshape<T>
{
    T z = builtin.GoZero<T>();
    return ((any)(z).OrTypedNilOf())?._<namer>();
}

internal static namer /*r*/ orElse<T, TΔboth>(T v, bool ok)
    where TΔboth : struct, bothΔshape<T>
{
    v = v.ΔCopy();

    T z = builtin.GoZero<T>();
    if (ok) {
        z = v;
    }
    return ((any)(z).OrTypedNilOf())?._<namer>();
}

internal static T pick<T>(T _) {
    T z = builtin.GoZero<T>();
    return z;
}

internal static slice<@string> /*out*/ names<T>(slice<T> xs)
    where T : namer
{
    slice<@string> @out = default;

    var ys = new slice<T>(0, len(xs));
    ys = appendꓸꓸꓸ(ys, xs);
    foreach (var (_, y) in range(ys)) {
        @out = append(@out, y.Name());
    }
    return @out;
}

partial interface named<E> {
    bool Take(E _);
}

internal partial interface inline_T<E> /*dyn*/ {
    bool Take(E _);
}

internal static partial any inline<E, T, TΔinline_T>(T v, E e)
    where TΔinline_T : struct, inline_TΔshape<T, E>
{
    v = v.ΔCopy();
    e = e.ΔCopy();

    T z = builtin.GoZero<T>();
    fmt.Println(TΔinline_T.Take(z, e), TΔinline_T.Take(v, e));
    return (z).OrTypedNilOf();
}

internal static partial any byName<E, T, TΔnamed>(T v, E e)
    where TΔnamed : struct, namedΔshape<T, E>
{
    v = v.ΔCopy();
    e = e.ΔCopy();

    T z = builtin.GoZero<T>();
    fmt.Println(TΔnamed.Take(z, e), TΔnamed.Take(v, e));
    return (z).OrTypedNilOf();
}

internal partial interface inlineS_T<E> /*dyn*/ {
    bool Take(E _);
}

internal static partial any inlineS<E, T, TΔinlineS_T>(slice<T> v, E e)
    where TΔinlineS_T : struct, inlineS_TΔshape<T, E>
{
    e = e.ΔCopy();

    T z = builtin.GoZero<T>();
    fmt.Println(TΔinlineS_T.Take(z, e), TΔinlineS_T.Take(v[0], e));
    return (z).OrTypedNilOf();
}

partial interface cmp {
    bool Take(nint _);
}

internal static partial any compared<T, TΔcmp>(T v)
    where TΔcmp : struct, cmpΔshape<T>
{
    v = v.ΔCopy();

    T z = builtin.GoZero<T>();
    fmt.Println(TΔcmp.Take(z, 1), AreEqual(v, z));
    return (z).OrTypedNilOf();
}

internal static void show(params ꓸꓸꓸany vsʗp) {
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        var (n, ok) = v._<namer>(ᐧ); if (ok) {
            fmt.Printf("%T %v %q; "u8, v, v != nil, n.Name());
        } else {
            fmt.Printf("%T %v; "u8, v, v);
        }
    }
    fmt.Println();
}

internal static partial void zeroValues() {
    var ps = slice<ж<pod>>([Ꮡ(new pod("a")), Ꮡ(new pod("b"))]);
    var vs = slice<val>([(@string)"x"]);
    show(zeroSlice(ps), zeroSlice(vs), zeroSlice<ж<pod>>(default));
    show(slot(ps).ꓸꓸꓸ);
    show(slot(vs).ꓸꓸꓸ);
    show(send<ж<pod>, podжnamerΔshape>(ps), send<val, namerΔshapeOf<val>>(vs));
    fmt.Println(missing<ж<pod>, podжnamerΔshape>(ps), missing<val, namerΔshapeOf<val>>(vs), made<ж<pod>, podжnamerΔshape>(ps), made<val, namerΔshapeOf<val>>(vs), names(builtin.widen<ж<pod>, namer>(ps, elemᴛ0 => new podжnamer(elemᴛ0))), names(vs));
    show(zero<ж<pod>, podжbothΔshape>(), zero<val, bothΔshapeOf<val>>(), zeroE<ж<pod>, podжembedsΔshape>(ps[0]), zeroE<val, embedsΔshapeOf<val>>(vs[0]));
    show(orElse<ж<pod>, podжbothΔshape>(ps[0], true), orElse<ж<pod>, podжbothΔshape>(ps[0], false), orElse<val, bothΔshapeOf<val>>((val)(@string)"q", false));
    fmt.Println(zero<ж<pod>, podжbothΔshape>() == nil, zeroE<ж<pod>, podжembedsΔshape>(ps[1]) == nil, send<ж<pod>, podжnamerΔshape>(ps) != nil);
    var f = zero<ж<pod>, podжbothΔshape>;
    show(f());
    show(lib.Zero(ps), lib.Zero(vs), lib.Last<ж<pod>, lib.NamerΔshapeDyn<ж<pod>>>(ps[..0]), lib.Last<ж<pod>, lib.NamerΔshapeDyn<ж<pod>>>(ps));
    show(lib.Boxed(ps).ꓸꓸꓸ);
    show(lib.Boxed(vs).ꓸꓸꓸ);
    var p = ps[0];
    fmt.Println(inline<nint, ж<pod>, podжinline_TΔshape>(p, 1) != nil, byName<nint, ж<pod>, podжnamedΔshape>(p, 1) != nil, inlineS<nint, ж<pod>, podжinlineS_TΔshape>(slice<ж<pod>>([p]), 1) != nil, compared<ж<pod>, podжcmpΔshape>(p) != nil);
    fmt.Println(pick(p) == nil, pick(p).Name(), pick(vs[0]).Name());
}

} // end main_package
