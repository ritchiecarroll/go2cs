namespace go.ForeignPromotionAtRunTime;

using fmt = fmt_package;
using lib = go.ForeignPromotionAtRunTime.tail.lib_package;
using System.Runtime.CompilerServices;
using go.ForeignPromotionAtRunTime.tail;
using ꓸꓸꓸnint = variadic<nint>;

partial class tail_package {

partial struct A {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.S S;
}
partial struct B {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.tail.lib_package.S> S;
}
partial struct C {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.P P;
}
partial struct D {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.tail.lib_package.P> P;
}
partial struct E {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.Mid Mid;
}
partial struct F {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.tail.lib_package.MidP> MidP;
}
partial struct G {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.Hold Hold;
}
partial struct H {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.Arger Arger;
}
partial struct I {
    /*embed*/ public ж<A> A;
}
partial struct J<T> {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.G<T> G;
}
partial struct K {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.tail.lib_package.G<@string>> G;
}
partial struct Q {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.tail.lib_package.L> L;
}
partial struct R {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.L L;
}
partial struct own {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.S S;
}

internal static @string arg⁔(/*this*/ own _Δp0, nint _Δp1, @string _Δp2, params ꓸꓸꓸnint ʗp) { return "own"; }

internal static partial void @try(@string n, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(n, "panic", e);
        }
    }, ref ᒐ);
    fmt.Println(n, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct Run_type /*dyn*/ {
    /*embed*/ public go.ForeignPromotionAtRunTime.tail.lib_package.S S;
}

public static void Run() {
    var (s, p) = (Ꮡ(new lib.S(N: 1)), Ꮡ(new lib.P(N: 10)));
    foreach (var (i, v) in range(slice<any>([new A(s.Value), Ꮡ(new A(s.Value)), new B(s), Ꮡ(new B(s)), new C(p.Value), Ꮡ(new C(p.Value)), new D(p), Ꮡ(new D(p)), new E(new lib.Mid(S: s.Value)), new F(Ꮡ(new lib.MidP(P: p))), Ꮡ(new F(Ꮡ(new lib.MidP(P: p)))),
        new G(new lib.Hold(Arger: s.Value)), Ꮡ(new G(new lib.Hold(Arger: new lib.PжArger(p)))), new H(new lib.PжArger(p)), Ꮡ(new H(s.Value)), new I(Ꮡ(new A(s.Value))), new J<nint>(new lib.G<nint>(V: 3)), Ꮡ(new J<@string>(new lib.G<@string>(V: "j"))),
        new K(Ꮡ(new lib.G<@string>(V: "k"))), new own(s.Value), new Run_type(s.Value), (nint)5]))) {
        var vʗ1 = v;
        @try(fmt.Sprint(i, " ", lib.Asks(v)), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func1")] () => lib.Call(vʗ1));
        var vʗ2 = v;
        @try(fmt.Sprint(i, " many"), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func2")] () => lib.Many(vʗ2));
    }
    foreach (var (i, v) in range(slice<any>([new B(), Ꮡ(new B()), new D(), Ꮡ(new D()), new F(), Ꮡ(new F()), new F(Ꮡ(new lib.MidP())), new G(), new H(), Ꮡ(new H()), new I(), new K(), (ж<A>)nil, (ж<C>)nil, (ж<D>)nil]))) {
        var vʗ3 = v;
        @try(fmt.Sprint("nil ", i, " ", lib.Asks(v)), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func3")] () => lib.Call(vʗ3));
    }
    var (b, d, a, h) = (Ꮡ(new B(s)), Ꮡ(new D(p)), Ꮡ(new A(s.Value)), Ꮡ(new H(s.Value)));
    var bʗ1 = b;
    @try("later b", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func4")] () => {
        var bʗ2 = bʗ1;
        return lib.Later(bʗ1.OrTypedNil(), [GoFunc("Run.func4.1")] () => {
            bʗ2.S = Ꮡ(new lib.S(N: 77));
        });
    });
    var bʗ3 = b;
    @try("later b value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func5")] () => {
        var bʗ4 = bʗ3;
        return lib.Later(bʗ3.Value, [GoFunc("Run.func5.1")] () => {
            bʗ4.S.N = 78;
        });
    });
    var dʗ1 = d;
    @try("later d", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func6")] () => {
        var dʗ2 = dʗ1;
        return lib.Later(dʗ1.OrTypedNil(), [GoFunc("Run.func6.1")] () => {
            dʗ2.P = Ꮡ(new lib.P(N: 80));
        });
    });
    var aʗ1 = a;
    @try("later a", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func7")] () => {
        var aʗ2 = aʗ1;
        return lib.Later(aʗ1.OrTypedNil(), [GoFunc("Run.func7.1")] () => {
            aʗ2.N = 90;
        });
    });
    var aʗ3 = a;
    @try("later a value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func8")] () => {
        var aʗ4 = aʗ3;
        return lib.Later(aʗ3.Value, [GoFunc("Run.func8.1")] () => {
            aʗ4.N = 91;
        });
    });
    var hʗ1 = h;
    @try("later h", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func9")] () => {
        var hʗ2 = hʗ1;
        return lib.Later(hʗ1.OrTypedNil(), [GoFunc("Run.func9.1")] () => {
            hʗ2.Arger = new lib.S(N: 92);
        });
    });
    var q = new Q(Ꮡ(new lib.L()));
    ref var r = ref heap<R>(out var Ꮡr);
    r = new R();
    fmt.Println(lib.Printf(q, "%d %s", (nint)1, "x"), q.L.Log(), lib.Printf(Ꮡr, "%v", (any)(default)), Ꮡr.of(R.ᏑL).Log(), len(Ꮡr.of(R.ᏑL).Log()), lib.Printf(r, ""));
    generic();
}

} // end tail_package
