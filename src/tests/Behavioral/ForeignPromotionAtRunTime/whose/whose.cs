global using BI = go.ForeignPromotionAtRunTime.whose.b_package.I;

namespace go.ForeignPromotionAtRunTime;

using fmt = fmt_package;
using a = go.ForeignPromotionAtRunTime.whose.a_package;
using b = go.ForeignPromotionAtRunTime.whose.b_package;
using go.ForeignPromotionAtRunTime.whose;

partial class whose_package {

partial interface AI :
    a.K
{
}

partial struct U {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.a_package.T T;
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.b_package.I I;
}
partial struct Two {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.a_package.K K;
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.b_package.I I;
}
partial struct TwoP {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.whose.a_package.V> V;
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.b_package.I I;
}
partial struct Same {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.a_package.I I;
    /*embed*/ public Low Low;
}
partial struct Low {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.b_package.I I;
}
partial struct Def /*U*/;
partial struct DefTwo /*Two*/;
partial struct Gen<X> {
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.a_package.T T;
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.b_package.I I;
    public X V;
}
partial struct Third {
    /*embed*/ public AI AI;
    /*embed*/ public go.ForeignPromotionAtRunTime.whose.b_package.I I;
}

internal static void ask(@string n, any v) { GoFrame ᒐ = default; try {
    defer([GoFunc("ask.func1")] () => {
        if (recover() != nil) {
            fmt.Println(n, "panic");
        }
    }, ref ᒐ);
    fmt.Println(n, a.Lit(v), a.Hid(v), a.Exp(v), a.Sw(v), "|", b.Lit(v), b.Exp(v));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void Run() {
    ref var i = ref heap<b.T>(out var Ꮡi);
    i = new b.T();
    ref var k = ref heap<a.T>(out var Ꮡk);
    k = new a.T();
    ask("U", new U(I: i));
    ask("&U", Ꮡ(new U(I: i)));
    ask("Two", new Two(k, i));
    ask("&Two", Ꮡ(new Two(k, i)));
    ask("TwoP", new TwoP(Ꮡ(new a.V()), i));
    ask("Same", new Same(k, new Low(i)));
    ask("Low", new Low(i));
    ask("Def", new Def(new U(I: i)));
    ask("DefTwo", new DefTwo(new Two(k, i)));
    ask("Gen", new Gen<nint>(I: i));
    ask("&Gen", Ꮡ(new Gen<@string>(I: i)));
    ask("Third", new Third(new a_TᴠAI(k), i));
    fmt.Println(a.Lit(new U()), a.Hid(Ꮡ(new U())), a.Exp(new U()), a.Sw(new U()));
    fmt.Println(new U(I: i), new Two(k, i));
    variadic();
}

} // end whose_package
