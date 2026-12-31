namespace go.SealedInterfaceHiddenField;

using fmt = fmt_package;
using lib = go.SealedInterfaceHiddenField.proxied.lib_package;
using go.SealedInterfaceHiddenField.proxied;

partial class proxied_package {

partial struct U {
    /*embed*/ public go.SealedInterfaceHiddenField.proxied.lib_package.T T;
}
partial struct D /*global::go.SealedInterfaceHiddenField.proxied.lib_package.T*/;
partial struct B {
    /*embed*/ public go.SealedInterfaceHiddenField.proxied.lib_package.Box<@string> Box;
}

internal static partial @string own<X>(X x)
    where X : lib.I
{ return lib.Two(x, x); }

public static void Run() {
    var b = Ꮡ(new lib.Box<nint>(V: 3));
    fmt.Println(lib.GetX<nint, BoxжGᴾ<nint>>(b), lib.GetX<nint, lib.Box<nint>>(b.Value), lib.Get<nint>(new lib_BoxжG<nint>(b)), lib.Get<nint>(new lib_BoxᴠG<nint>(b.Value)));
    var h = new lib.Holder<nint, ж<lib.Box<nint>>, lib.GΔshapeDyn<ж<lib.Box<nint>>, nint>>(ΔX: b);
    b.V = 4;
    fmt.Println(h.Ask(), new lib.Holder<nint, lib.Box<nint>, lib.GΔshapeOf<lib.Box<nint>, nint>>(ΔX: b.Value).Ask());
    ref var t = ref heap<lib.T>(lib.NewT("t"), out var Ꮡt);
    ref var u = ref heap<U>(new U(t), out var Ꮡu);
    ref var d = ref heap<D>((D)t, out var Ꮡd);
    fmt.Println(lib.Two(t, t), lib.Two<TжIᴾ>(Ꮡt, Ꮡt), lib.Two(u, u), lib.Two<UжIᴾ>(Ꮡu, Ꮡu), lib.Two(d, d), lib.Two<DжIᴾ>(Ꮡd, Ꮡd));
    fmt.Println(own(u), own<UжIᴾ>(Ꮡu), own<DжIᴾ>(Ꮡd));
    ref var s = ref heap(new lib.Set<ж<U>, lib.IΔshapeDyn<ж<U>>>(), out var Ꮡs);
    fmt.Println(Ꮡs.Add(Ꮡu).Add(Ꮡ(new U(lib.NewT("v")))).All());
    var bb = Ꮡ(new B(new lib.Box<@string>(V: "b")));
    fmt.Println(lib.Two<BжIᴾ>(bb, bb), lib.Two(bb.Value, bb.Value), new lib.Holder<@string, ж<B>, lib.GΔshapeDyn<ж<B>, @string>>(ΔX: bb).Ask());
}

} // end proxied_package
