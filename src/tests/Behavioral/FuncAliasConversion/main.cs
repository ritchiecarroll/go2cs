global using Own = System.Func<go.@string, go.@string>;
global using Again = System.Func<go.@string, go.@string>;
global using AN = go.FuncAliasConversion.lib_package.Named;
global using Walk = System.Func<go.main_package.node, go.main_package.visitor>;
global using others_loc = System.Func<go.@string, go.@string>;

namespace go;

using fmt = fmt_package;
using strings = strings_package;
using lib = FuncAliasConversion.lib_package;
using FuncAliasConversion;
using System.Runtime.CompilerServices;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

public delegate @string MyH(@string _);

public delegate @string MyA(@string _);
public delegate (nint, error) MyP(nint _Δp0, params ꓸꓸꓸstring _ʗp);
// type G[T any] = func(T) T
public delegate nint MyG(nint _);

internal static partial void main() {
    var h = new MyH(strings.ToUpper);
    fmt.Println((h is {} fnᴛ1 ? new libꓸHandler(fnᴛ1) : null)("a"), (h is {} fnᴛ2 ? new Func<@string, @string>(fnᴛ2) : null)("b"), (h is {} fnᴛ3 ? new Own(fnᴛ3) : null)("c"), lib.Use((h is {} fnᴛ4 ? new libꓸHandler(fnᴛ4) : null)));
    var a = new MyA(strings.ToUpper);
    var x = a is {} fnᴛ5 ? new libꓸHandler(fnᴛ5) : null;
    fmt.Println(x("d"), (a is {} fnᴛ6 ? new Own(fnᴛ6) : null)("e"), (a is {} fnᴛ7 ? new lib.Named(fnᴛ7) : null)("f"), (a is {} fnᴛ8 ? new MyH(fnᴛ8) : null)("g"));
    any i = ((h is {} fnᴛ9 ? new libꓸHandler(fnᴛ9) : null)).OrTypedNilFunc();
    var (_, isFunc) = i._ᶠ<Func<@string, @string>>(ᐧ);
    var (_, isMyH) = i._ᶠ<MyH>(ᐧ);
    fmt.Printf("%T %v %v\n"u8, i, isFunc, isMyH);
    var p = new MyP([GoFunc("main.func1")] (nint nΔ1, params ꓸꓸꓸstring sʗp) => {
        var s = sʗp.sslice();
        return (nΔ1 + len(s), default);
    });
    var (n, err) = (p is {} fnᴛ10 ? new libꓸPair(fnᴛ10) : null)(1, "x", "y");
    fmt.Println(n, err);
    fmt.Println(((new MyG([GoFunc("main.func2")] (nint iΔ1) => iΔ1 + 1)) is {} fnᴛ11 ? new Func<nint, nint>(fnᴛ11) : null)(4));
    MyH np = default;
    fmt.Println((np is {} fnᴛ12 ? new libꓸHandler(fnᴛ12) : null) == nil, (np is {} fnᴛ13 ? new Own(fnᴛ13) : null) == nil);
    var f = h is {} fnᴛ14 ? new libꓸHandler(fnᴛ14) : null;
    h = default;
    fmt.Println(f("k"));
    others();
}

public static partial @string Twice(this MyH h, @string s) { return h(h(s)); }

internal static libꓸHandler global = ((new MyH(strings.ToTitle)) is {} fnᴛ1 ? new libꓸHandler(fnᴛ1) : null);

public delegate visitor visitor(node n);
public partial struct node {
    internal slice<node> next;
}

internal static partial T inGeneric<T>(MyG2<T> f, T v) {
    // type local = func(T) T
    return (f is {} fnᴛ1 ? new Func<T, T>(fnᴛ1) : null)(v);
}

public delegate T MyG2<T>(T _);

internal static partial @string fromParam<F>(F f)
    where F : /* ~func(string) string */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<libꓸHandler>(f)("p"); }

internal static partial void others() { GoFrame ᒐ = default; try {
    var h = new MyH(strings.ToUpper);
    var evalᴛ1 = (h is {} fnᴛ1 ? new Again(fnᴛ1) : null)("a");
    var evalᴛ2 = (h is {} fnᴛ2 ? new AN(fnᴛ2) : null)("b");
    var evalᴛ3 = global("g");
    var hʗ1 = h;
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3, ((Again)([GoWrapper("MyH.Twice-fm")] (@string p1) => hʗ1.Twice(p1)))("t"), ((libꓸHandler)([GoFunc("others.func1")] (@string s) => s + "!"u8))("lit"));
    fmt.Println((h is {} fnᴛ3 ? new others_loc(fnᴛ3) : null)("l"), inGeneric([GoFunc("others.func2")] nint (nint i) => i * 2, 21), fromParam(h), fromParam<Func<@string, @string>>(strings.ToUpper));
    var hʗ2 = h;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("others.func3")] () => { GoFrame ᒐ = default; try {
        var hʗ3 = hʗ2;
        defer((hʗ3 is {} fnᴛ4 ? new libꓸHandler(fnᴛ4) : null), (@string)"deferred", ref ᒐ);
        (hʗ2 is {} fnᴛ5 ? new libꓸHandler(fnᴛ5) : null)("statement");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var hs = slice<libꓸHandler>([h is {} fnᴛ6 ? new libꓸHandler(fnᴛ6) : null, (h is {} fnᴛ7 ? new libꓸHandler(fnᴛ7) : null), strings.ToLower]);
    var m = new map<@string, libꓸHandler>{["k"] = (h is {} fnᴛ8 ? new libꓸHandler(fnᴛ8) : null)};
    fmt.Println(hs[0]("X"), hs[1]("y"), hs[2]("Z"), m["k"]("m"));
    nint calls = 0;
    var hʗ4 = h;
    [GoFunc("others.func4")] MyH next() {
        calls++;
        return hʗ4;
    }
    fmt.Println(((next()) is {} fnᴛ9 ? new libꓸHandler(fnᴛ9) : null)("n"), calls);
    nint count = 0;
    var v = new visitor([GoFunc("others.func5")] (node n) => {
        count += len(n.next);
        return default;
    });
    fmt.Println((v is {} fnᴛ10 ? new Walk(fnᴛ10) : null)(new node(new slice<node>(3))) == nil, count);
    defer([GoFunc("others.func6")] () => {
        fmt.Println("recovered", recover() != nil);
    }, ref ᒐ);
    MyH nilH = default;
    (nilH is {} fnᴛ11 ? new libꓸHandler(fnᴛ11) : null)("x");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
