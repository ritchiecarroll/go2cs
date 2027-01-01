namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static nint announce(@string n) {
    fmt.Println("  runs", n);
    return 10;
}

internal static nint use(params ꓸꓸꓸany aʗp) {
    var a = aʗp.sslice();

    return len(a);
}

internal static nint add(nint a, nint b) { return a + b; }

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint div(nint x, nint y) {
    var evalᴛ1 = announce("div");
    return add(quo(x, y), evalᴛ1);
}

internal static nint rem(nint x, nint y) {
    var evalᴛ1 = announce("rem");
    return builtin.rem(x, y) + evalᴛ1;
}

internal static nint shl(nint x, nint n) {
    var evalᴛ1 = announce("shl");
    return x.Lsh((int64)(n)) + evalᴛ1;
}

internal static nint ushl(nint x, nuint n) { return x.Lsh(n) + announce("ushl"); }
internal static nint str(@string s, nint i) { return use(s[i], announce("str")); }

internal static nint arr(nint i) {
    var a = array<nint>([1, 2, 3]);
    var evalᴛ1 = announce("arr");
    return a[i] + evalᴛ1;
}

internal static nint fdiv(float64 x, float64 y) { return use(x / y, announce("fdiv")); }
internal static nint conv(slice<nint> s) { return use(new array<nint>(s, 2), announce("conv")); }
internal static nint cmp(any a, any b) { return use(AreEqual(a, b), announce("cmp")); }

internal static (nint, nint) results(nint x, nint y) {
    var evalᴛ1 = announce("results");
    return (quo(x, y), evalᴛ1);
}

internal static bool cond(nint x, nint y) { return x > 0 && ((announce("cond")) is var evalᴛ1 && quo(x, y) == evalᴛ1); }
internal static nint after(nint x, nint y) { return announce("after") + quo(x, y); }
internal static nint inner(nint x, nint y) { return add(add(quo(x, y), 1), announce("inner")); }

internal static nint opAssign(nint x, nint y) {
    x = quo(x, y + announce("op") - 10);
    return x;
}

internal static slice<nint> lit(nint x, nint y) {
    var evalᴛ1 = announce("lit");
    return slice<nint>([quo(x, y), evalᴛ1]);
}

internal static nint key(map<any, nint> m, any k) {
    var evalᴛ1 = announce("key");
    return m[k] + evalᴛ1;
}

internal static nint Δslice(slice<nint> s, nint i) { return len(s.slice(i)) + announce("slice"); }
internal static nint assert(any a) { return a._<nint>() + announce("assert"); }

internal static void operations() {
    @try("div", [GoFunc("operations.func1")] () => {
        fmt.Println(div(6, 3));
        fmt.Println(div(1, 0));
    });
    @try("rem", [GoFunc("operations.func2")] () => {
        fmt.Println(rem(6, 4));
        fmt.Println(rem(1, 0));
    });
    @try("shl", [GoFunc("operations.func3")] () => {
        fmt.Println(shl(6, 4));
        fmt.Println(shl(1, -1));
    });
    @try("ushl", [GoFunc("operations.func4")] () => {
        fmt.Println(ushl(6, 4));
    });
    @try("str", [GoFunc("operations.func5")] () => {
        fmt.Println(str("abc", 1));
        fmt.Println(str("abc", 5));
    });
    @try("arr", [GoFunc("operations.func6")] () => {
        fmt.Println(arr(1));
        fmt.Println(arr(5));
    });
    @try("fdiv", [GoFunc("operations.func7")] () => {
        fmt.Println(fdiv(1D, 0D));
    });
    @try("conv", [GoFunc("operations.func8")] () => {
        fmt.Println(conv([1, 2]));
        fmt.Println(conv([1]));
    });
    @try("cmp", [GoFunc("operations.func9")] () => {
        fmt.Println(cmp((nint)1, (nint)2));
        fmt.Println(cmp(slice<nint>([1]), slice<nint>([1])));
    });
    @try("results", [GoFunc("operations.func10")] () => {
        var (ᴛ1, ᴛ2) = results(6, 3);
        fmt.Println(ᴛ1, ᴛ2);
        var (ᴛ3, ᴛ4) = results(1, 0);
        fmt.Println(ᴛ3, ᴛ4);
    });
    @try("cond", [GoFunc("operations.func11")] () => {
        fmt.Println(cond(6, 3));
        fmt.Println(cond(1, 0));
    });
    @try("after", [GoFunc("operations.func12")] () => {
        fmt.Println(after(6, 3));
        fmt.Println(after(1, 0));
    });
    @try("inner", [GoFunc("operations.func13")] () => {
        fmt.Println(inner(6, 3));
        fmt.Println(inner(1, 0));
    });
    @try("op", [GoFunc("operations.func14")] () => {
        fmt.Println(opAssign(6, 3));
        fmt.Println(opAssign(1, 0));
    });
    @try("lit", [GoFunc("operations.func15")] () => {
        fmt.Println(lit(6, 3));
        fmt.Println(lit(1, 0));
    });
    @try("key", [GoFunc("operations.func16")] () => {
        fmt.Println(key(new map<any, nint>{[(nint)1] = 2}, (nint)1));
        fmt.Println(key(new map<any, nint>{[(nint)1] = 2}, slice<nint>([1])));
    });
    @try("slice", [GoFunc("operations.func17")] () => {
        fmt.Println(Δslice([1, 2], 1));
        fmt.Println(Δslice([1], 3));
    });
    @try("assert", [GoFunc("operations.func18")] () => {
        fmt.Println(assert((nint)2));
        fmt.Println(assert("a"));
    });
}

} // end main_package
