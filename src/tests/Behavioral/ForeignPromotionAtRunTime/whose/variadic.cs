namespace go.ForeignPromotionAtRunTime;

using fmt = fmt_package;
using a = go.ForeignPromotionAtRunTime.whose.a_package;
using b = go.ForeignPromotionAtRunTime.whose.b_package;
using c = go.ForeignPromotionAtRunTime.whose.c_package;
using System.Runtime.CompilerServices;
using go.ForeignPromotionAtRunTime.whose;

partial class whose_package {

partial struct OverU {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.c_package.U U;
}
partial struct OverUP {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.whose.c_package.U> U;
}
partial struct OverH {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.c_package.H H;
}
partial struct OverOver {
    /*embed*/ public OverU OverU;
}
partial struct Beside {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.a_package.T T;
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.b_package.W W;
}

internal static partial void askV(@string n, any v) {
    foreach (var (_, f) in range(slice<Func<any, @string>>([a.Variadic, b.Variadic]))) {
        var fʗ1 = f;
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("askV.func1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("askV.func1.1")] () => {
                if (recover() != nil) {
                    fmt.Println(n, "panic");
                }
            }, ref ᒐ);
            fmt.Println(n, "-", fʗ1(v));
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    }
}

internal partial struct variadic_v /*dyn*/ {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.c_package.U U;
}

internal partial struct variadic_type /*dyn*/ {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.whose.c_package.U> U;
}

internal static void variadic() {
    var (i, p) = (new b.T(), Ꮡ(new b.P()));
    ref var u = ref heap<c.U>(new c.U(I: i, W: i), out var Ꮡu);
    askV("c.U", u);
    askV("&c.U", Ꮡ(new c.U(I: new b.PжI(p), W: new b.PжW(p))));
    askV("OverU", new OverU(u));
    askV("&OverU", Ꮡ(new OverU(new c.U(I: new b.PжI(p), W: new b.PжW(p)))));
    askV("OverU nil", new OverU());
    askV("OverUP", new OverUP(Ꮡu));
    askV("&OverUP", Ꮡ(new OverUP(Ꮡu)));
    askV("OverUP nil", new OverUP());
    askV("OverOver", new OverOver(new OverU(u)));
    askV("&OverOver", Ꮡ(new OverOver(new OverU(u))));
    askV("c.H", new c.H(i));
    askV("&c.H", Ꮡ(new c.H(new b.PжW(p))));
    askV("OverH", new OverH(new c.H(new b.PжW(p))));
    askV("&OverH", Ꮡ(new OverH(new c.H(i))));
    askV("OverH nil", Ꮡ(new OverH()));
    askV("Beside", new Beside(W: i));
    askV("&Beside", Ꮡ(new Beside(W: new b.PжW(p))));
    askV("no name", new variadic_v(u));
    askV("&no name", Ꮡ(new variadic_type(Ꮡu)));
}

} // end whose_package
