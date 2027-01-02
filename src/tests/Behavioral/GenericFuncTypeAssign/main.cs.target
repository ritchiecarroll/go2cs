namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal delegate T gf<T>();

internal delegate V pair<K, V>(K _);

internal static partial T plain<T>(Func<T> h) {
    gf<T> f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f();
}

internal static partial T assign<T>(Func<T> h) {
    gf<T> f = default;
    f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f();
}

internal static partial T back<T>(gf<T> g) {
    Func<T> h = (g is {} fnᴛ1 ? new Func<T>(fnᴛ1) : null);
    return h();
}

internal static gf<T> ret<T>(Func<T> h) {
    return (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
}

internal static partial T callee<T>(gf<T> g) { return g(); }

internal static T arg<T>(Func<T> h) {
    return callee<T>((h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null));
}

internal static bool nilFunc<T>() {
    Func<T> h = default;
    gf<T> f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f == nil;
}

internal static partial T inLiteral<T>(Func<T> h) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("inLiteral[...].func1")] T run() {
        gf<T> f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
        return f();
    }
    return run();
}

partial struct box<T> {
    internal T v;
}

internal static gf<T> getter<T>(this box<T> b) {
    b = b.ΔClone();

    var bʗ1 = b;
    var h = [GoFunc("box[...].getter.func1")] () => bʗ1.v.ΔCopy();
    gf<T> f = default;
    f = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null);
    return f;
}

internal static pair<K, V> twoParams<K, V>(map<K, V> m) {

    var mʗ1 = m;
    pair<K, V> p = [GoFunc("twoParams[...].func1")] (K k) => mʗ1[k, builtin.GoZero<V>].ΔCopy();
    Func<K, V> plainP = (p is {} fnᴛ1 ? new Func<K, V>(fnᴛ1) : null);
    return (plainP is {} fnᴛ2 ? new pair<K, V>(fnᴛ2) : null);
}

internal static partial T sliceElems<T>(Func<T> h) {
    var fs = slice<gf<T>>([(h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null), (h is {} fnᴛ2 ? new gf<T>(fnᴛ2) : null)]);
    return fs[1]();
}

internal static partial T arrayElems<T>(Func<T> h) {
    var @as = array<gf<T>>([(h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null), (h is {} fnᴛ2 ? new gf<T>(fnᴛ2) : null)]);
    return @as[0]();
}

internal static partial T keyedElems<T>(Func<T> h) {
    var ks = new slice<gf<T>>(2){[1] = (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null)};
    return ks[1]();
}

partial struct sbox<T> {
    internal Func<T> f;
}

partial struct gbox<T> {
    internal gf<T> g;
}

internal static partial T plainField<T>(gf<T> x) {
    var b = new sbox<T>(f: (x is {} fnᴛ1 ? new Func<T>(fnᴛ1) : null));
    return b.f();
}

internal static partial T namedField<T>(Func<T> h) {
    var b = new gbox<T>(g: (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null));
    return b.g();
}

internal delegate nint nf();

internal static partial nint nested(Func<nint> h) {
    var fs = slice<slice<nf>>([[(h is {} fnᴛ1 ? new nf(fnᴛ1) : null)], [(h is {} fnᴛ2 ? new nf(fnᴛ2) : null), (h is {} fnᴛ3 ? new nf(fnᴛ3) : null)]]);
    return fs[1][1]();
}

internal static partial T nestedGeneric<T>(Func<T> h) {
    var fs = slice<slice<gf<T>>>([[(h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null)], [(h is {} fnᴛ2 ? new gf<T>(fnᴛ2) : null), (h is {} fnᴛ3 ? new gf<T>(fnᴛ3) : null)]]);
    return fs[1][0]();
}

partial struct pbox {
    internal nf f;
}

internal static partial nint elidedPlain(Func<nint> h) {
    var e = slice<pbox>([new(f: (h is {} fnᴛ1 ? new nf(fnᴛ1) : null)), new((h is {} fnᴛ2 ? new nf(fnᴛ2) : null))]);
    var p = slice<ж<pbox>>([Ꮡ(new pbox(f: (h is {} fnᴛ3 ? new nf(fnᴛ3) : null))), Ꮡ(new pbox((h is {} fnᴛ4 ? new nf(fnᴛ4) : null)))]);
    return e[0].f() + e[1].f() + p[0].f() + p[1].f();
}

partial struct tbox<T> {
    internal gf<T> f;
    internal nint n;
}

internal static partial T elidedGeneric<T>(Func<T> h) {
    var e = slice<tbox<T>>([new(f: (h is {} fnᴛ1 ? new gf<T>(fnᴛ1) : null)), new((h is {} fnᴛ2 ? new gf<T>(fnᴛ2) : null), 2)]);
    var p = slice<ж<tbox<T>>>([Ꮡ(new tbox<T>(f: (h is {} fnᴛ3 ? new gf<T>(fnᴛ3) : null)))]);
    var g = h is {} fnᴛ4 ? new gf<T>(fnᴛ4) : null;
    var s = slice<sbox<T>>([new(f: (g is {} fnᴛ5 ? new Func<T>(fnᴛ5) : null)), new((g is {} fnᴛ6 ? new Func<T>(fnᴛ6) : null))]);
    _ = s[1].f();
    _ = e[1].n;
    _ = e[1].f();
    _ = p[0].f();
    return e[0].f();
}

internal static partial void main() {
    fmt.Println(plain([GoFunc("main.func1")] nint () => 7));
    fmt.Println(assign([GoFunc("main.func2")] @string () => "s"));
    fmt.Println(back(new gf<nint>([GoFunc("main.func3")] () => 3)));
    fmt.Println(ret<float64>([GoFunc("main.func4")] float64 () => 2.5D)());
    fmt.Println(arg([GoFunc("main.func5")] nint () => 11));
    fmt.Println(nilFunc<nint>());
    fmt.Println(inLiteral([GoFunc("main.func6")] @string () => "lit"));
    fmt.Println(new box<nint>(v: 42).getter()());
    fmt.Println(twoParams<@string, nint>(new map<@string, nint>{["a"] = 1})("a"));
    fmt.Println(sliceElems([GoFunc("main.func7")] nint () => 5));
    fmt.Println(arrayElems([GoFunc("main.func8")] @string () => "arr"));
    fmt.Println(keyedElems([GoFunc("main.func9")] nint () => 9));
    fmt.Println(plainField(new gf<@string>([GoFunc("main.func10")] () => "fld")));
    fmt.Println(namedField([GoFunc("main.func11")] nint () => 13));
    fmt.Println(nested([GoFunc("main.func12")] () => 17));
    fmt.Println(nestedGeneric([GoFunc("main.func13")] @string () => "nest"));
    fmt.Println(elidedPlain([GoFunc("main.func14")] () => 1));
    fmt.Println(elidedGeneric([GoFunc("main.func15")] @string () => "elided"));
}

} // end main_package
