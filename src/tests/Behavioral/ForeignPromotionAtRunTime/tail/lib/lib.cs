namespace go.ForeignPromotionAtRunTime.tail;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;

partial class lib_package {

partial struct S {
    public nint N;
}

internal static @string arg⁔(/*this*/ S s, nint a, @string b, params ꓸꓸꓸnint cʗp) {
    var c = cʗp.slice();

    return fmt.Sprint("S.arg ", s.N, a, b, len(c), c);
}

internal static @string plain⁔(/*this*/ S s) { return fmt.Sprint("S.plain ", s.N); }

partial struct P {
    public nint N;
}

internal static @string arg⁔(/*this*/ ж<P> Ꮡp, nint a, @string b, params ꓸꓸꓸnint cʗp) {
    var c = cʗp.slice();
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "nil P";
    }
    p.N++;
    foreach (var i in range(len(c))) {
        c[i]++;
    }
    return fmt.Sprint("P.arg ", p.N, a, b, c);
}

partial interface arger {
    @string arg(nint _Δp0, @string _Δp1, params ꓸꓸꓸnint ʗp);
}
partial interface Arger {
    @string arg(nint _Δp0, @string _Δp1, params ꓸꓸꓸnint ʗp);
}
partial struct Mid {
    /*embed*/ public S S;
}
partial struct MidP {
    /*embed*/ public ж<P> P;
}
partial struct Hold {
    /*embed*/ public Arger Arger;
}
partial struct L {
    internal slice<@string> log;
}

internal static void printf⁔(/*this*/ ref L l, @string f, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    var evalᴛ1 = fmt.Sprintf(f, a.ꓸꓸꓸ);
    l.log = append(l.log, evalᴛ1);
}

internal static slice<@string> Log⁔(/*this*/ ref L l) { return l.log; }

partial struct G<T> {
    public T V;
}

internal static @string arg⁔<T>(/*this*/ G<T> g, nint a, @string b, params ꓸꓸꓸnint cʗp) {
    var c = cʗp.slice();
    g = g.ΔClone();

    return fmt.Sprint("G.arg ", (g.V.ΔCopy()).OrTypedNilOf(), a, b, c);
}

internal partial interface Asks_type /*dyn*/ {
    @string arg(nint _Δp0, @string _Δp1, params ꓸꓸꓸnint ʗp);
}

public static bool Asks(any v) {
    var (_, ok) = v._<Asks_type>(ᐧ);
    return ok;
}
public static partial @string Call(any v) {
    var (x, ok) = v._<arger>(ᐧ);
    if (!ok) {
        return "no";
    }
    var c = slice<nint>([7, 8]);
    
    var xʗ1 = x;
    Funcꓸꓸꓸ<nint, @string, nint, @string> f = xʗ1.arg;
    @string r = x.arg(1, "a") + "; "u8 + x.arg(2, "b", 3, 4) + "; "u8 + x.arg(3, "c"u8, c.ꓸꓸꓸ) + "; "u8 + f(4, "d", 5);
    return r + fmt.Sprint(" ", c);
}

public static partial @string Later(any v, Action change) {
    var x = v._<Asks_type>();
    
    var xʗ1 = x;
    Funcꓸꓸꓸ<nint, @string, nint, @string> f = xʗ1.arg;
    change();
    return x.arg(1, "x") + "; "u8 + f(2, "y", 1);
}
internal partial interface Printf_type /*dyn*/ {
    void printf(@string _Δp0, params ꓸꓸꓸany ʗp);
}

public static partial bool Printf(any v, @string f, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    var (x, ok) = v._<Printf_type>(ᐧ);
    if (ok) {
        x.printf(f, a.ꓸꓸꓸ);
        x.printf("none");
    }
    return ok;
}
internal partial interface Many_type /*dyn*/ {
    @string plain();
    @string arg(nint _Δp0, @string _Δp1, params ꓸꓸꓸnint ʗp);
}

public static partial @string Many(any v) {
    var (x, ok) = v._<Many_type>(ᐧ);
    if (!ok) {
        return "no";
    }
    return x.plain() + x.arg(9, "m");
}

} // end lib_package
