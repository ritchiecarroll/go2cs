namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct T {
    internal nint n;
}
partial struct E {
    internal @string s;
}
partial struct buf /*[]byte*/;

public static @string Error(this ref E e) { return "E:"u8 + e.s; }

public static nint /*s*/ Sum(this ref T t, params ꓸꓸꓸnint aʗp) {
    nint s = default;
    var a = aʗp.sslice();

    foreach (var (_, v) in range(a)) {
        s += v;
    }
    return s + len(a);
}

internal static @string put(this ref T t, float64 f, uint8 u, any a) { return fmt.Sprintf("%v %v %T"u8, f, u, a); }
internal static @string ptr(this ref T t, ж<T> q, slice<nint> s, error e) { return fmt.Sprint(q == nil, s == nil, e); }

internal static @string opt(this ref T t, error e, params ꓸꓸꓸany xsʗp) {
    var xs = xsʗp.slice();

    return fmt.Sprint(e, len(xs), xs);
}

internal static nint bytes(this ref T t, buf b, @string s) { return len(b) + len(s); }
internal static partial nint fn(this ref T t, Func<nint, nint> f, nint n) { return f(n); }

internal static @string join(this T t, @string sep, params ꓸꓸꓸstring aʗp) {
    var a = aʗp.slice();

    return fmt.Sprint(t.n, sep, a);
}

internal static nint size(this T t, map<@string, nint> m) { return len(m) + t.n; }

internal static (nint, bool) find(this T t, map<@string, nint> m, @string k) {
    var (v, ok) = m[k, ꟷ];
    return (v, ok);
}

internal static nint both(this T t, /*[2]*/ array<nint> arr, map<@string, slice<nint>> m) {
    arr = arr.Clone();

    arr[0] = 9;
    return arr[0] + len(m) + t.n;
}

partial interface I {
    @string put(float64 _Δp0, uint8 _Δp1, any _Δp2);
}

internal static partial void main() {
    fmt.Println(((Funcꓸꓸꓸ<ж<T>, nint, nint>)(main_package.Sum))(nil, 1, 2), ((Funcꓸꓸꓸ<ж<T>, nint, nint>)(main_package.Sum))(nil), ((Funcꓸꓸꓸ<ж<T>, nint, nint>)(main_package.Sum))(Ꮡ(new T(1)), 1), ((Funcꓸꓸꓸ<ж<T>, nint, nint>)(main_package.Sum))(nil, slice<nint>([1, 2]).ꓸꓸꓸ));

    var t = Ꮡ(new T(1));
    fmt.Println(((Func<ж<T>, float64, uint8, any, @string>)(main_package.put))(t, 1D, 2, (nint)3), ((Func<ж<T>, float64, uint8, any, @string>)(main_package.put))(nil, 1D / 4.0D, (uint8)'a', default));
    fmt.Println(((Func<ж<T>, ж<T>, slice<nint>, error, @string>)(main_package.ptr))(t, nil, default, new Eжerror(Ꮡ(new E("y")))), ((Func<ж<T>, ж<T>, slice<nint>, error, @string>)(main_package.ptr))(nil, t, [], default));
    fmt.Println(((Funcꓸꓸꓸ<ж<T>, error, any, @string>)(main_package.opt))(t, default), ((Funcꓸꓸꓸ<ж<T>, error, any, @string>)(main_package.opt))(t, default, (any)(default)), ((Funcꓸꓸꓸ<ж<T>, error, any, @string>)(main_package.opt))(t, new Eжerror(Ꮡ(new E("z"))), (any)(default), (nint)1), ((Funcꓸꓸꓸ<ж<T>, error, any, @string>)(main_package.opt))(nil, default, (any)(slice<any>([(nint)1, (nint)2]))));
    fmt.Println(((Funcꓸꓸꓸ<ж<T>, error, any, @string>)(main_package.opt))(t, default, slice<any>([(nint)1, (nint)2]).ꓸꓸꓸ));
    fmt.Println(((Func<ж<T>, buf, @string, nint>)(main_package.bytes))(t, slice<byte>("ab"u8), "c"), ((Func<ж<T>, Func<nint, nint>, nint, nint>)(main_package.fn))(t, [GoFunc("main.func1")] (nint i) => i * 2, 4));
    fmt.Println(((Funcꓸꓸꓸ<T, @string, @string, @string>)(main_package.join))(new T(1), "-", "a", "b"), ((Funcꓸꓸꓸ<T, @string, @string, @string>)(main_package.join))(t.Value, "+"));
    fmt.Println(((Func<I, float64, uint8, any, @string>)([GoWrapper("I.put")] (p0, p1, p2, p3) => builtin.wrapperRecv(p0).put(p1, p2, p3)))(new TжI(t), 1D, 2, (@string)"s"), ((Func<I, float64, uint8, any, @string>)([GoWrapper("I.put")] (p0, p1, p2, p3) => builtin.wrapperRecv(p0).put(p1, p2, p3)))(new TжI(t), 1D, 2, default));

    var m = new map<@string, nint>{["a"] = 1};
    var arr = array<nint>([1, 2]);
    fmt.Println(((Func<T, map<@string, nint>, nint>)(main_package.size))(new T(), m), ((Func<T, map<@string, nint>, nint>)(main_package.size))(t.Value, default));
    var (ᴛ1, ᴛ2) = ((Func<T, map<@string, nint>, @string, (nint, bool)>)(main_package.find))(new T(), m, "a");
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(((Func<T, array<nint>, map<@string, slice<nint>>, nint>)(main_package.both))(t.Value, arr, default), arr.Clone());
    var f = ((Func<T, array<nint>, map<@string, slice<nint>>, nint>)(main_package.both));
    Func<T, map<@string, nint>, nint> g = ((Func<T, map<@string, nint>, nint>)(main_package.size));
    fmt.Println(f(new T(), arr, new map<@string, slice<nint>>{["k"] = default}), arr.Clone(), g(new T(5), m));
}

} // end main_package
