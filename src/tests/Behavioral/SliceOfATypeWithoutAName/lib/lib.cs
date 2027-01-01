namespace go.SliceOfATypeWithoutAName;

using fmt = fmt_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class lib_package {

partial interface Namer {
    @string Name();
}

partial struct Item {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Item i) { return i.N; }

public partial struct plain {
    internal @string n;
}

internal static @string Name⁔(/*this*/ ref plain p) { return p.n; }

public partial struct small /*num:nint*/;

internal static @string Name⁔(/*this*/ small s) { return fmt.Sprint("s", (nint)s); }

public partial struct box<T> {
    internal T v;
}

internal static @string Name⁔<T>(/*this*/ box<T> b) {
    b = b.ΔClone();

    return fmt.Sprint("b", (b.v.ΔCopy()).OrTypedNilOf());
}

public static slice<ж<plain>> /*r*/ Plains(params ꓸꓸꓸstring namesʗp) {
    slice<ж<plain>> r = default;
    var names = namesʗp.sslice();

    foreach (var (_, vᴛ1) in range(names)) {
        ref var n = ref heap(new @string(), out var Ꮡn);
        n = vᴛ1;

        r = append(r, Ꮡ(new plain(n)));
    }
    return r;
}
public static slice<small> /*r*/ Smalls(nint n) {
    slice<small> r = default;

    foreach (var i in range(n)) {
        r = append(r, (small)(i + 1));
    }
    return r;
}
public static slice<box<T>> /*r*/ Boxes<T>(params variadic<T> vsʗp) {
    slice<box<T>> r = default;
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        r = append(r, new box<T>(v.ΔCopy()));
    }
    return r;
}

public static partial @string /*r*/ Join<T, TΔNamer>(slice<T> s)
    where TΔNamer : struct, NamerΔshape<T>
{
    @string r = default;

    foreach (var (_, x) in range(s)) {
        r += TΔNamer.Name(x) + " "u8;
    }
    return r;
}

public static partial @string Many<T, TΔNamer>(params variadic<T> sʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var s = sʗp.slice();

    return Join<T, TΔNamer>(s);
}

public static void Fill<T>(slice<T> s, T x) {
    x = x.ΔCopy();

    foreach (var i in range(len(s))) {
        assign(ref s[i], x);
    }
}

public static partial @string /*r*/ Loop<T, TΔNamer>(slice<T> s, Action<nint> f)
    where TΔNamer : struct, NamerΔshape<T>
{
    @string r = default;

    foreach (var i in range(len(s))) {
        f(i);
        r += TΔNamer.Name(s[i]) + " "u8;
    }
    return r;
}
public static T First<T>(slice<T> s) { return s[0].ΔCopy(); }

} // end lib_package
