namespace go.ForeignPromotionAtRunTime;

using fmt = fmt_package;
using lib = go.ForeignPromotionAtRunTime.forms.lib_package;
using mid = go.ForeignPromotionAtRunTime.forms.mid_package;
using other = go.ForeignPromotionAtRunTime.forms.other_package;
using go.ForeignPromotionAtRunTime.forms;

partial class forms_package {

partial struct U {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.T T;
}
partial struct UP {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.forms.lib_package.T> T;
}
partial struct Deep {
    /*embed*/ public U U;
}
partial struct ownM {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.T T;
}

internal static @string m⁔(/*this*/ ownM _) { return "main's m"; }

partial interface mainM {
    @string m();
}
partial struct tie {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.T T;
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.Q Q;
}
partial struct tieDeep {
    /*embed*/ public U U;
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.Q Q;
}
partial struct twoPkgs {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.T T;
    /*embed*/ public Other Other;
}
partial struct Other {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.other_package.T T;
}
partial struct libOwn {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.Own Own;
}
partial struct hid {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.Hid Hid;
}
partial struct viaMid {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.mid_package.Deep Deep;
}
partial struct viaMidPtr {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.mid_package.Ptr Ptr;
}
partial struct field {
    public lib.T T;
}
partial struct server {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.Un Un;
}
partial struct serverPtr {
    /*embed*/ public ж<go.ForeignPromotionAtRunTime.forms.lib_package.Un> Un;
}
partial struct G<X> {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.T T;
    public X ΔX;
}
partial struct D /*global::go.ForeignPromotionAtRunTime.forms.lib_package.T*/;
partial struct D2 /*U*/;

// Go method set entry for 'D2.Shown()', which U promotes from an embedded field; D2 is defined over it.
internal static @string Shown⁔(/*this*/ D2 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D2, U>(ref recvᴛ).T.Shown();
partial struct sameName {
    /*embed*/ public A A;
    /*embed*/ public B B;
}
partial struct A {
    /*embed*/ public U U;
}
partial struct B {
    /*embed*/ public U U;
}

internal static void all(@string n, any v) {
    fmt.Println(n, "|", lib.Name(v), "|", lib.Ptr(v), "|", lib.Both(v), "|", lib.Gen(v), "|", lib.Lit(v), "|", lib.Switch(v), "|", lib.ExpOf(v), "|", other.Name(v));
    fmt.Println("  ", lib.Impl(v), "|", lib.Set(v), "|", lib.Must(v));
}

internal partial struct Run_v /*dyn*/ {
    /*embed*/ public go.ForeignPromotionAtRunTime.forms.lib_package.T T;
}

internal partial struct Run_vᴛ1 /*dyn*/ {
    public nint X;
    /*embed*/ public U U;
}

public static void Run() {
    all("T", new lib.T(1));
    all("*T", Ꮡ(new lib.T(1)));
    all("U", new U(new lib.T(2)));
    var u = Ꮡ(new U(new lib.T(2)));
    all("*U", u.OrTypedNil());
    fmt.Println(u.N);
    all("UP", new UP(Ꮡ(new lib.T(3))));
    all("*UP", Ꮡ(new UP(Ꮡ(new lib.T(3)))));
    all("Deep", new Deep(new U(new lib.T(4))));
    all("*Deep", Ꮡ(new Deep(new U(new lib.T(4)))));
    all("ownM", new ownM(new lib.T(5)));
    var (_, ok) = ((any)new ownM())._<mainM>(ᐧ);
    var (x, ok2) = ((any)new U())._<mainM>(ᐧ);
    fmt.Println(ok, ok2, x == nil);
    all("tie", new tie(new lib.T(6), new lib.Q(7)));
    all("tieDeep", new tieDeep(new U(new lib.T(6)), new lib.Q(7)));
    all("twoPkgs", new twoPkgs(new lib.T(8), new Other(new other.T(9))));
    all("libOwn", new libOwn(new lib.Own(new lib.T(10))));
    all("hid", new hid(lib.NewHid(11)));
    all("*hid", Ꮡ(new hid(lib.NewHid(11))));
    all("mid", new mid.Deep(new lib.T(12)));
    all("viaMid", new viaMid(new mid.Deep(new lib.T(12))));
    all("viaMidPtr", new viaMidPtr(new mid.Ptr(Ꮡ(new lib.T(13)))));
    all("midM", new mid.M(lib.NewHid(14)));
    all("field", new field(new lib.T(15)));
    all("anon", new Run_v(new lib.T(16)));
    all("*anon", Ꮡ(new Run_v(new lib.T(16))));
    all("anon2", new Run_vᴛ1(1, new U(new lib.T(17))));
    all("G", new G<nint>(new lib.T(18), 1));
    all("*G", Ꮡ(new G<@string>(new lib.T(18), "a")));
    all("D", new D(new lib.T(19)));
    all("D2", new D2(new U(new lib.T(20))));
    all("same", new sameName(new A(new U(new lib.T(1))), new B(new U(new lib.T(2)))));
    fmt.Println(lib.Register(new server()), lib.Register(Ꮡ(new server())), lib.Register(new serverPtr(Ꮡ(new lib.Un()))), lib.Register((nint)1));
    func([GoFunc("Run.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("Run.func1.1")] () => {
            fmt.Println("nil embed:", recover() != nil);
        }, ref ᒐ);
        fmt.Println(lib.Register(new serverPtr()));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    func([GoFunc("Run.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("Run.func2.1")] () => {
            fmt.Println("nil *T:", recover() != nil);
        }, ref ᒐ);
        fmt.Println(lib.Name(new UP()));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end forms_package
