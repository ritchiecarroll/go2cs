namespace go.SealedInterfaceHiddenField;

using fmt = fmt_package;
using lib = go.SealedInterfaceHiddenField.held.lib_package;
using go.SealedInterfaceHiddenField.held;

partial class held_package {

partial struct U {
    /*embed*/ public go.SealedInterfaceHiddenField.held.lib_package.T T;
}
partial struct D /*global::go.SealedInterfaceHiddenField.held.lib_package.T*/;
partial struct E /*D*/;
partial struct V {
    /*embed*/ public D D;
}
partial struct P {
    /*embed*/ public ж<D> D;
}
partial struct HU {
    /*embed*/ public go.SealedInterfaceHiddenField.held.lib_package.H<nint> H;
}

internal static @string m⁔(/*this*/ U _) { return "mine"; }

public static void Run() {
    ref var u = ref heap<U>(new U(lib.NewT("x")), out var Ꮡu);
    fmt.Println(lib.CallM(u), u.m());
    fmt.Println(lib.CallM(lib.NewT("y")));
    fmt.Println(lib.CallM(new UжI(Ꮡu)));
    fmt.Println(lib.CallM((D)lib.NewT("z")));
    ref var d = ref heap<D>((D)lib.NewT("z"), out var Ꮡd);
    fmt.Println(lib.CallM(new DжI(Ꮡd)), lib.CallM((E)d), lib.CallM(new V(d)), lib.F(d), lib.CallM(new P(Ꮡd)));
    fmt.Println(lib.Get<nint>(new lib_HᴠGetter<nint>(lib.NewH<nint>(4))), lib.Get<nint>(new HU(lib.NewH<nint>(5))));
    fmt.Println(lib.F(u));
    any v = u;
    var (i, ok) = v._<lib.I>(ᐧ);
    fmt.Println(ok, ok && lib.CallM(i) == "a.x"u8);
}

} // end held_package
