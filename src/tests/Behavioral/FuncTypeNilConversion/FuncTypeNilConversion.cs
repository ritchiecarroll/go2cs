namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸжPoint = variadic<ж<main_package.Point>>;

partial class main_package {

partial struct Point {
    public nint X, Y;
}

internal static partial void main() {
    var a = (Actionꓸꓸꓸ<nint>)(default);
    fmt.Println("A1 variadic-1-param Action nil:", a == nil);

    var b = (Funcꓸꓸꓸ<Point, nint>)(default);
    fmt.Println("A2 variadic-1-param Func nil:", b == nil);

    var c = (Funcꓸꓸꓸ<@string, (nint, bool)>)(default);
    fmt.Println("A3 variadic-1-param multi-result nil:", c == nil);

    var d = (Funcꓸꓸꓸ<Point, Point, nint>)(default);
    fmt.Println("B1 variadic-2-param nil:", d == nil);

    var e = (Func<Point, nint>)(default);
    fmt.Println("B2 non-variadic nil:", e == nil);

    var f = (Func<nint, bool>)(default);
    fmt.Println("B3 non-variadic bool nil:", f == nil);

    var g = (Action)(default);
    fmt.Println("B4 no-param nil:", g == nil);

    var h = (Funcꓸꓸꓸ<nint, nint>)(sum);
    fmt.Println("B5 conversion of a real func:", h(1, 2, 3));

    fmt.Println("C1 one nil arg:", countArgs("x", (any)(default)));
    fmt.Println("C2 nil among others:", countArgs("x", (nint)1, (any)(default), "y"));
    fmt.Println("C3 no variadic args:", countArgs("x"));
    fmt.Println("C4 spread:", countArgs("x"u8, slice<any>([(nint)1, default, (nint)3]).ꓸꓸꓸ));
    fmt.Println("C5 typed nil slice arg:", countPtrs((ж<Point>)(nil), (ж<Point>)(nil)));
    fmt.Println("C6 sum:", sum(4, 5, 6));

    var d1 = (Func<nint, nint>)(default);
    fmt.Println("D1 unparenthesized local nil:", d1 == nil);

    holder hold = default;
    hold.f = (Func<nint, nint>)(default);
    fmt.Println("D2 unparenthesized field nil:", hold.f == nil);
    fmt.Println("D3 unparenthesized return nil:", unparenthesizedNil() == nil);

    var held = new holder(f: (Func<nint, nint>)(default));
    fmt.Println("D4 parenthesized field nil:", held.f == nil);
    fmt.Println("D5 parenthesized return nil:", parenthesizedNil() == nil);

    var d6 = (Func<nint, nint>)(@double);
    fmt.Println("D6 unparenthesized real func:", d6(21));

    var d7 = (Func<nint, nint>)([GoFunc("main.func1")] (nint x) => x + 1);
    fmt.Println("D7 unparenthesized func literal:", d7(41));

    fmt.Println("D8 generic local nil:", genericNil<nint>() == nil, genericNil<@string>() == nil);
    fmt.Println("D9 generic field nil:", genericField<nint>().f == nil);

    any boxed = ((Func<nint, nint>)(default)).OrTypedNilFunc();
    fmt.Println("D10 typed nil in an interface:", boxed == nil, boxed._ᶠ<Func<nint, nint>>() == nil);

    conversionsCalled();
}

partial struct holder {
    internal Func<nint, nint> f;
}

partial struct genericHolder<T> {
    internal Func<T, T> f;
}

internal static Func<nint, nint> unparenthesizedNil() { return (Func<nint, nint>)(default); }

internal static Func<nint, nint> parenthesizedNil() { return (Func<nint, nint>)(default); }

internal static Func<T, T> genericNil<T>() {
    var f = (Func<T, T>)(default);
    return f;
}

internal static genericHolder<T> genericField<T>() {
    return new genericHolder<T>(f: (Func<T, T>)(default));
}

internal static nint @double(nint x) { return 2 * x; }

internal static nint sum(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    nint t = 0;
    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    return t;
}

internal static nint countArgs(@string s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    return len(args);
}

internal static nint countPtrs(params ꓸꓸꓸжPoint argsʗp) {
    var args = argsʗp.sslice();

    return len(args);
}

internal static partial void conversionsCalled() { GoFrame ᒐ = default; try {
    fmt.Println("E1 called where converted:", ((Func<nint, nint>)(@double))(3), ((Func<nint, nint>)(@double))(4));
    fmt.Println("E2 variadic:", ((Funcꓸꓸꓸ<nint, nint>)(sum))(1, 2, 3), ((Funcꓸꓸꓸ<nint, nint>)(sum))(slice<nint>([4, 5]).ꓸꓸꓸ));
    var (ᴛ1, ᴛ2) = ((Func<nint, (@string, error)>)(described))(5);
    fmt.Println(ᴛ1, ᴛ2);

    var (text, err) = ((Func<nint, (@string, error)>)(described))(6);
    fmt.Println("E3 two results:", text, err);
    fmt.Println("E4 its result called:", ((Func<Func<nint, nint>, Func<nint, nint>>)(same))(@double)(8));

    var done = new channel<@string>(0);
    goǃ(((Action<channel<@string>>)(finish)), done);
    fmt.Println("E5 go:", ᐸꟷ(done));

    defer([GoFunc("conversionsCalled.func1")] () => {
        fmt.Println("E7 nil, called:", recover());
    }, ref ᒐ);
    defer(((Action<@string>)(report)), (@string)"E6 deferred", ref ᒐ);
    ((Action)(default))();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static (@string, error) described(nint n) { return (fmt.Sprint("n=", n), default); }

internal static Func<nint, nint> same(Func<nint, nint> f) { return f; }

internal static void finish(channel<@string> done) { done.ᐸꟷ("finished"); }

internal static void report(@string what) { fmt.Println(what); }

} // end main_package
