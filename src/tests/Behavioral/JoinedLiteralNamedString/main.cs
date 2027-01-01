global using other = go.main_package.name;

namespace go;

using fmt = fmt_package;
using ꓸꓸꓸname = variadic<main_package.name>;

partial class main_package {

partial struct name /*@string*/;

partial struct list /*[]name*/;

internal static (name, @string, any, error) f() { return ((@string)("a" + ("b" + "c")), "d" + "e", (@string)("f" + "g"), default); }
internal static (other, name) g() { return ((@string)("a" + "b"), (@string)("" + "x")); }
internal static (name n, bool ok) h() { return ((@string)(((@string)(new byte[]{0xff})) + "a"), true); }

internal static nint count(nint a, params ꓸꓸꓸname sʗp) {
    var s = sʗp.sslice();

    return len(s) + len(s[len(s) - 1]);
}

internal static (T, nint) gen<T>(nint x)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (builtin.StringToType<T>("a" + "b"), x); }
internal static Func<(nint, name)> fn() { return [GoFunc("fn.func1")] () => (2, (@string)("in" + "ner")); }

partial struct rec {
    internal nint n;
    internal name s;
}

internal static readonly @string pre = "p"u8;

internal static name one() { return "a"u8 + "b"u8; }
internal static (nint, name) two() { return (1, (@string)("a" + "b")); }

internal static (nint n, name s) named() {
    nint n = default;
    name s = default;

    (n, s) = (3, (@string)("c" + "d"));
    return (n, (@string)("e" + "f"));
}

internal static (name, name, error) three() { return ((@string)("a" + "b"), pre + "c", default); }

internal static void take(params ꓸꓸꓸname vʗp) {
    var v = vʗp.slice();

    fmt.Println(len(v), v);
}

internal static void arg(name s) { fmt.Println(s); }

internal static void mixed(nint n, params ꓸꓸꓸname vʗp) {
    var v = vʗp.slice();

    fmt.Println(n, v);
}

partial struct keeper {
    internal nint n;
}

internal static nint all(this keeper k, params ꓸꓸꓸname vʗp) {
    var v = vʗp.sslice();

    return k.n + len(v);
}

internal static nint ptr(this ref keeper k, params ꓸꓸꓸname vʗp) {
    var v = vʗp.sslice();

    return k.n + len(v);
}

partial interface taker {
    nint all(params ꓸꓸꓸname vʗp);
}

internal static nint same<T>(params variadic<T> vʗp)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var v = vʗp.sslice();

    return len(v);
}

internal static partial void empties() { GoFrame ᒐ = default; try {
    take((@string)"x", (name)((@string)("")));
    take(""u8, (@string)"x");
    take(""u8, (name)((@string)("")), (name)((@string)("a" + "b")), (name)((@string)("")));
    mixed(1, (@string)"x", (name)((@string)("")));
    var k = new keeper(3);
    taker t = k;
    Actionꓸꓸꓸ<name> f = take;
    Funcꓸꓸꓸ<keeper, name, nint> g = ((Funcꓸꓸꓸ<keeper, name, nint>)(main_package.all));
    f((@string)"x", (name)((@string)("")), (name)((@string)("a" + "b")));
    fmt.Println(k.all((@string)"x", (name)((@string)(""))), k.ptr((@string)"x", (name)((@string)("")), (name)((@string)("a" + "b"))), t.all((@string)"x", (name)((@string)("a" + "b")), (name)((@string)(""))), g(k, (@string)"x", (name)((@string)(""))));
    fmt.Println(same((name)(@string)"x", (name)((@string)""), (name)((@string)("a" + "b"))), same<name>((@string)"x", (name)((@string)("")), (name)((@string)("a" + "b"))));
    defer(() => take("last"u8, (name)((@string)("")), (name)((@string)("a" + "b"))), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void positions() {
    fmt.Println(one());
    var (ᴛ1, ᴛ2) = two();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = named();
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6, ᴛ7) = three();
    fmt.Println(ᴛ5, ᴛ6, ᴛ7);
    name s = default, t = default;
    s = "a"u8 + "b"u8;
    (s, t) = ((@string)("a" + "b"), (@string)"c");
    fmt.Println(s, t);
    name u = "x"u8 + "y"u8, v = (@string)"z";
    fmt.Println(u, v);
    take("a"u8 + "b"u8);
    take((@string)"x", (name)((@string)("a" + "b")));
    mixed(1, (@string)"q", (name)((@string)("r" + "s")), pre + "t");
    arg("m"u8 + "n"u8);
    func([GoFunc("positions.func1")] (name p, nint q, name rΔ1) => {
        fmt.Println(p, q, len(rΔ1));
    })((name)((@string)("a" + ("b" + "c"))), 2, (name)((@string)("")));
    var r = new rec(1, "a"u8 + "b"u8);
    var r2 = new rec(s: "c"u8 + "d"u8);
    var m = new map<name, name>{["k"u8 + "1"u8] = "v"u8 + "1"u8};
    m["k"u8 + "2"u8] = "v"u8 + "2"u8;
    fmt.Println(r, r2, m, m["k"u8 + "1"u8]);
    var c = new channel<name>(1);
    c.ᐸꟷ("a"u8 + "b"u8);
    fmt.Println(ᐸꟷ(c), s == ((name)("a"u8 + "b"u8)), s + ((name)("c"u8 + "d"u8)));
    var arr = new array<name>(2){[1] = "a"u8 + "b"u8};
    (arr[0], r.s) = ((@string)("x" + "y"), (@string)("w" + "z"));
    fmt.Println(arr, r);
    switch (ᐧ) {
    case {} when s == (name)("a"u8 + "b"u8): {
        fmt.Println("case");
        break;
    }}

    any boxed = ((name)("a"u8 + "b"u8));
    fmt.Printf("%T\n"u8, boxed);
}

internal static partial void main() {
    positions();
    var (a, b, c, d) = f();
    fmt.Println(a, b, c, d);
    var (ᴛ8, ᴛ9) = g();
    fmt.Println(ᴛ8, ᴛ9);
    var (x, ok) = h();
    fmt.Println(len(x), ok);
    fmt.Println(count(1, (@string)"a", (name)((@string)("b" + "c")), (name)((@string)(@"raw" + "q"))));
    var (ᴛ10, ᴛ11) = gen<name>(1);
    fmt.Println(ᴛ10, ᴛ11);
    var (ᴛ12, ᴛ13) = fn()();
    fmt.Println(ᴛ12, ᴛ13);
    var l = append(new list(new name[]{(@string)"a"}.slice()), (name)((@string)("b"u8 + "c"u8)), (name)((@string)("d" + "e")));
    fmt.Println(l, len(l));
    var m = new map<@string, name>{};
    (m["a"], m["b"]) = ((@string)("x" + "y"), (@string)"z");
    fmt.Println(m);
    for ((nint i, name s) = (0, (name)("q"u8 + "r"u8)); i < 1; (i, s) = (i + 1, (@string)("s" + "t"))) {
        fmt.Println(i, s);
    }
    any e = default, w = default;
    (e, w) = ((@string)("a" + "b"), (name)("c"u8 + "d"u8));
    fmt.Printf("%T %T\n"u8, e, w);
    {
        nint n = 1;
        name s = (name)("a"u8 + "b"u8); if (s == ((name)("a"u8 + "b"u8)) && n == 1) {
            fmt.Println("if");
        }
    }
    ((Actionꓸꓸꓸ<name>)([GoFunc("main.func1")] (params ꓸꓸꓸname pʗp) => {
        var p = pʗp.slice();
        fmt.Println(p);
    }))("a"u8 + "b"u8, (@string)"c");
    empties();
}

} // end main_package
