namespace go;

using fmt = fmt_package;
using time = time_package;
using lib = global::go.go.nilvaluelib_package;
using System.Runtime.CompilerServices;
using nilvaluelib = global::go.go.nilvaluelib_package;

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

partial struct cell {
    internal nint v;
}

internal static @string String(this cell c) { return fmt.Sprint("cell ", c.v); }

partial struct @base {
    internal nint n;
}

internal static @string Name(this @base b) { return fmt.Sprint("base ", b.n); }

partial struct derived {
    /*embed*/ internal @base @base;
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

internal static partial @string callStatic(stringer s) { return s.String(); }

internal static partial @string callNamer(namer n) { return n.Name(); }

partial interface shower {
    @string Show();
}

internal static partial @string callShow(shower s) { return s.Show(); }

internal static partial @string callString(fmt.Stringer s) { return s.String(); }

partial struct K {
    internal nint n;
}

internal static @string @event(this K k) { return fmt.Sprint("K ", k.n); }

partial interface eventer {
    @string @event();
}

internal static partial @string callEvent(eventer e) { return e.@event(); }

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

    ж<cell> nc = default;
    ж<derived> nd = default;

    var ncʗ1 = nc;
    @try("declared, nil, source conversion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => callStatic(new cellжstringer(ncʗ1)));
    var ncʗ2 = nc;
    @try("declared, nil, assertion after a source conversion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => viaAssert(ncʗ2.OrTypedNil()));
    var ndʗ1 = nd;
    @try("promoted, nil, source conversion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => callNamer(new derivedжnamer(ndʗ1)));
    @try("declared, non-nil, source conversion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => callStatic(new cellжstringer(Ꮡ(new cell(6)))));
    @try("promoted, non-nil, source conversion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => callNamer(new derivedжnamer(Ꮡ(new derived(new @base(7))))));

    ж<time.Time> tm = default;
    ж<lib.T> lt = default;
    ж<lib.FG<nint>> lg = default;
    ж<lib.D> ld = default;
    ж<K> nk = default;
    ref var day = ref heap<time.Time>(time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC), out var Ꮡday);

    var tmʗ1 = tm;
    @try("foreign declared, nil, source conversion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => callString(new time_TimeжStringer(tmʗ1)));
    @try("foreign declared, non-nil, source conversion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => callString(new time_TimeжStringer(Ꮡday)));
    var ltʗ1 = lt;
    @try("sibling package declared, nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => callShow(new nilvaluelib_Tжshower(ltʗ1)));
    @try("sibling package declared, non-nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func15")] () => callShow(new nilvaluelib_Tжshower(lib.NewT(8))));
    var ldʗ1 = ld;
    @try("sibling package promoted, nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => callShow(new nilvaluelib_Dжshower(ldʗ1)));
    @try("sibling package promoted, non-nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => callShow(new nilvaluelib_Dжshower(lib.NewD(11))));
    var lgʗ1 = lg;
    @try("sibling package generic declared, nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => callShow(new nilvaluelib_FGжshower<nint>(lgʗ1)));
    @try("sibling package generic declared, non-nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => callShow(new nilvaluelib_FGжshower<nint>(lib.NewFG((nint)9))));
    var nkʗ1 = nk;
    @try("keyword-named declared, nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => callEvent(new Kжeventer(nkʗ1)));
    @try("keyword-named declared, non-nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => callEvent(new Kжeventer(Ꮡ(new K(10)))));
}

} // end main_package
