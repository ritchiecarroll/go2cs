namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct point {
    internal nint x, y;
}

internal static @string String(this point p) { return fmt.Sprintf("x=%d, y=%d"u8, p.x, p.y); }

partial struct inner {
    internal nint n;
}

internal static @string Name(this inner i) { return fmt.Sprint("inner ", i.n); }

partial struct outer {
    /*embed*/ internal inner inner;
    internal @string tag;
}

partial interface stringer {
    @string String();
}

partial interface namer {
    @string Name();
}

internal static void @try(@string label, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: panic: %v\n"u8, label, r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Printf("%s: %s\n"u8, label, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string viaAssert(any v) {
    var (s, ok) = v._<stringer>(ᐧ); if (ok) {
        return s.String();
    }
    return "not a stringer";
}

internal static partial @string viaSwitch(any v) {
    switch (v.type()) {
    case {} Δx when Δx._<namer>(out var x): {
        return x.Name();
    }
    case {} Δx when Δx._<stringer>(out var x): {
        return x.String();
    }}
    return "neither";
}

internal static void main() {
    ж<point> np = default;
    ж<outer> no = default;

    var npʗ1 = np;
    @try("declared, nil, assertion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => viaAssert(npʗ1.OrTypedNil()));
    var npʗ2 = np;
    @try("declared, nil, type switch", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => viaSwitch(npʗ2.OrTypedNil()));
    var noʗ1 = no;
    @try("promoted, nil, type switch", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => viaSwitch(noʗ1.OrTypedNil()));
    @try("declared, non-nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => viaAssert(Ꮡ(new point(1, 2))));
    @try("declared, value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => viaAssert(new point(3, 4)));
    @try("promoted, non-nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => viaSwitch(Ꮡ(new outer(inner: new inner(5), tag: "t"))));
}

} // end main_package
