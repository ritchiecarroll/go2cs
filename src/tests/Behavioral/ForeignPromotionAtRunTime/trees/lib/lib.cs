namespace go.ForeignPromotionAtRunTime.trees;

using fmt = fmt_package;

partial class lib_package {

partial struct L0 {
    public nint N;
}

internal static @string m⁔(/*this*/ L0 x) { return fmt.Sprint("L0", x.N); }
internal static @string M⁔(/*this*/ L0 x) { return fmt.Sprint("L0", x.N); }

partial struct L1 {
    public nint N;
}

internal static @string m⁔(/*this*/ ref L1 x) { return fmt.Sprint("L1", x.N); }
internal static @string M⁔(/*this*/ ref L1 x) { return fmt.Sprint("L1", x.N); }

partial struct L2 {
    public nint N;
}

internal static @string m⁔(/*this*/ L2 x) { return fmt.Sprint("L2", x.N); }
internal static @string M⁔(/*this*/ L2 x) { return fmt.Sprint("L2", x.N); }

partial struct L3 {
    public nint N;
}

internal static @string m⁔(/*this*/ ref L3 x) { return fmt.Sprint("L3", x.N); }
internal static @string M⁔(/*this*/ ref L3 x) { return fmt.Sprint("L3", x.N); }

partial struct L4 {
    public nint N;
}

internal static @string m⁔(/*this*/ L4 x) { return fmt.Sprint("L4", x.N); }
internal static @string M⁔(/*this*/ L4 x) { return fmt.Sprint("L4", x.N); }

partial struct L5 {
    public nint N;
}

internal static @string m⁔(/*this*/ ref L5 x) { return fmt.Sprint("L5", x.N); }
internal static @string M⁔(/*this*/ ref L5 x) { return fmt.Sprint("L5", x.N); }

partial struct L6 {
    public nint N;
}
partial struct L7 {
    public nint N;
}
partial struct E0 {
    /*embed*/ public L0 L0;
    /*embed*/ public L6 L6;
}
partial struct E1 {
    /*embed*/ public L3 L3;
}

internal static @string m⁔(/*this*/ E1 _) { return "own E1"; }
internal static @string M⁔(/*this*/ E1 _) { return "own E1"; }

partial struct E2 {
    /*embed*/ public E0 E0;
    /*embed*/ public L3 L3;
}

internal static @string m⁔(/*this*/ E2 _) { return "own E2"; }
internal static @string M⁔(/*this*/ E2 _) { return "own E2"; }

partial struct E3 {
    /*embed*/ public ж<L4> L4;
    /*embed*/ public ж<L0> L0;
}
partial struct E4 {
    /*embed*/ public ж<E0> E0;
}
partial struct E5 {
    /*embed*/ public L6 L6;
}
partial struct E6 {
    /*embed*/ public E3 E3;
    /*embed*/ public L2 L2;
}
partial struct E7 {
    /*embed*/ public L0 L0;
    /*embed*/ public E3 E3;
}

internal static @string m⁔(/*this*/ E7 _) { return "own E7"; }
internal static @string M⁔(/*this*/ E7 _) { return "own E7"; }

partial interface Mer {
    @string m();
    @string M();
}
partial interface hasm {
    @string m();
}
partial interface HasM {
    @string M();
}
partial struct I0 {
    /*embed*/ public Mer Mer;
}
partial struct I1 {
    /*embed*/ public I0 I0;
    public nint X;
}

public static partial @string /*r*/ Small(any v) { @string r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("Small.func1")] () => {
        var e = recover(); if (e != nil) {
            r = "panic";
        }
    }, ref ᒐ);
    var (x, ok) = v._<hasm>(ᐧ); if (ok) {
        r = x.m(); goto ᒐdone;
    }
    r = "no";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return r; }
public static partial @string /*r*/ Big(any v) { @string r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("Big.func1")] () => {
        var e = recover(); if (e != nil) {
            r = "panic";
        }
    }, ref ᒐ);
    var (x, ok) = v._<HasM>(ᐧ); if (ok) {
        r = x.M(); goto ᒐdone;
    }
    r = "no";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return r; }
public static Mer New() { return new L0(77); }

partial struct F0 {
    internal nint m;
    public nint M;
}

} // end lib_package
