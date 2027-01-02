namespace go.ForeignPromotionAtRunTime.forms;

using fmt = fmt_package;
using reflect = reflect_package;

partial class lib_package {

partial struct T {
    public nint N;
}

internal static @string m⁔(/*this*/ T t) { return fmt.Sprint("lib.T.m ", t.N); }

internal static (nint, error) p⁔(/*this*/ ref T t, nint d) {
    t.N += d;
    return (t.N, default);
}

internal static @string Shown⁔(/*this*/ T t) { return fmt.Sprint("shown ", t.N); }

partial struct Q {
    public nint N;
}

internal static @string m⁔(/*this*/ Q q) { return fmt.Sprint("lib.Q.m ", q.N); }

partial struct Own {
    /*embed*/ public T T;
}

internal static @string m⁔(/*this*/ Own o) { return "lib.Own.m over "u8 + o.T.m(); }

partial struct inner {
    /*embed*/ public T T;
}
partial struct Hid {
    /*embed*/ internal inner inner;
}

public static Hid NewHid(nint n) { return new Hid(new inner(new T(n))); }

partial struct Un {
}

internal static void testEmbeddedByValue⁔(/*this*/ Un _) { }

partial interface hasM {
    @string m();
}
partial interface hasP {
    (nint, error) p(nint _);
}
partial interface both {
    @string m();
    (nint, error) p(nint _);
    @string Shown();
}
partial interface gen<X> {
    X m();
}
partial interface Exp {
    @string m();
}

public static partial @string Name(any v) {
    var (x, ok) = v._<hasM>(ᐧ); if (ok) {
        return x.m();
    }
    return "no";
}
public static partial @string Ptr(any v) {
    var (x, ok) = v._<hasP>(ᐧ); if (ok) {
        var (a, err) = x.p(10);
        var (b, _) = x.p(1);
        return fmt.Sprint(a, b, err);
    }
    return "no";
}
public static partial @string Both(any v) {
    var (x, ok) = v._<both>(ᐧ); if (ok) {
        var (n, _) = x.p(1);
        return fmt.Sprint(x.m(), n, x.Shown());
    }
    return "no";
}
public static partial @string Gen(any v) {
    var (_, i) = v._<gen<nint>>(ᐧ);
    var (x, s) = v._<gen<@string>>(ᐧ);
    if (s) {
        return x.m();
    }
    return fmt.Sprint("no ", i, s);
}
internal partial interface Lit_type /*dyn*/ {
    @string m();
}

public static partial @string Lit(any v) {
    var (x, ok) = v._<Lit_type>(ᐧ); if (ok) {
        return x.m();
    }
    return "no";
}
public static partial @string Switch(any v) {
    switch (v.type()) {
    case {} Δx when Δx._<hasP>(out var x): {
        return "p";
    }
    case {} Δx when Δx._<hasM>(out var x): {
        return "m "u8 + x.m();
    }}
    return "none";
}
internal partial interface Register_type /*dyn*/ {
    void testEmbeddedByValue();
}

public static partial @string Register(any srv) {
    var (t, ok) = srv._<Register_type>(ᐧ); if (ok) {
        t.testEmbeddedByValue();
        return "checked";
    }
    return "unchecked";
}
public static partial @string ExpOf(any v) {
    var (x, ok) = v._<Exp>(ᐧ); if (ok) {
        return x.m();
    }
    return "no";
}

public static partial @string Impl(any v) {
    var t = reflect.TypeOf(v);
    return fmt.Sprint(t.Implements(reflect.TypeFor<hasM>()), t.Implements(reflect.TypeFor<hasP>()), t.Implements(reflect.TypeFor<both>()), t.ConvertibleTo(reflect.TypeFor<hasM>()));
}

public static partial @string /*r*/ Set(any v) { @string r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("Set.func1")] () => {
        if (recover() != nil) {
            r = "refused";
        }
    }, ref ᒐ);
    ref var x = ref heap<hasM>(out var Ꮡx);
    reflect.ValueOf(Ꮡx).Elem().Set(reflect.ValueOf(v));
    r = x.m();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

public static partial @string /*r*/ Must(any v) { @string r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("Must.func1")] () => {
        var e = recover(); if (e != nil) {
            r = fmt.Sprint(e);
        }
    }, ref ᒐ);
    r = v._<hasM>().m();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

} // end lib_package
