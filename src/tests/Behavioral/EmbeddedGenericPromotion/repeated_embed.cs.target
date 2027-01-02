namespace go;

using fmt = fmt_package;
using lib = EmbeddedGenericPromotion.lib_package;
using EmbeddedGenericPromotion;

partial class main_package {

partial struct @in {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
}

partial struct inV {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Val Val;
}

partial struct inG<T> {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
    internal T v;
}

partial struct deeper {
    /*embed*/ internal @in @in;
}

partial struct direct {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
    /*embed*/ internal @in @in;
}

partial struct directLast {
    /*embed*/ internal @in @in;
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
}

partial struct directGeneric<T> {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
    /*embed*/ internal @in @in;
    internal T v;
}

partial struct directLastGeneric<T> {
    /*embed*/ internal @in @in;
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
    internal T v;
}

partial struct value<T> {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Val Val;
    /*embed*/ internal inV inV;
    internal T v;
}

partial struct valueLast {
    /*embed*/ internal inV inV;
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Val Val;
}

partial struct overInstance {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
    /*embed*/ internal inG<nint> inG;
}

partial struct overInstanceGeneric<T> {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Box Box;
    /*embed*/ internal inG<T> inG;
    internal T v;
}

partial struct below {
    /*embed*/ internal @in @in;
    /*embed*/ internal deeper deeper;
}

partial struct belowLast {
    /*embed*/ internal deeper deeper;
    /*embed*/ internal @in @in;
}

partial struct tied {
    /*embed*/ internal @in @in;
    /*embed*/ internal inG<nint> inG;
}

internal partial interface calls_type /*dyn*/ {
    @string Decode();
}

internal partial interface calls_typeᴛ1 /*dyn*/ {
    @string Encode();
}

internal static partial @string calls(any v) {
    var (d, decodes) = v._<calls_type>(ᐧ);
    var (e, encodes) = v._<calls_typeᴛ1>(ᐧ);
    switch (ᐧ) {
    case {} when decodes: {
        return d.Decode();
    }
    case {} when encodes: {
        return e.Encode();
    }}

    return "none";
}

internal static void repeatedEmbeds() {
    var near = new lib.Box(S: "near");
    ref var far = ref heap<@in>(out var Ꮡfar);
    far = new @in(new lib.Box(S: "far"));
    var (vNear, vFar) = (new lib.Val(S: "near"), new inV(new lib.Val(S: "far")));
    var farthest = new deeper(new @in(new lib.Box(S: "farthest")));

    ref var a = ref heap<direct>(out var Ꮡa);
    a = new direct(near, far);
    ref var b = ref heap<directLast>(out var Ꮡb);
    b = new directLast(far, near);
    fmt.Println(Ꮡa.of(direct.ᏑBox).Decode(), calls(Ꮡa), calls(a), Ꮡb.of(directLast.ᏑBox).Decode(), calls(Ꮡb));
    ref var c = ref heap<directGeneric<nint>>(out var Ꮡc);
    c = new directGeneric<nint>(near, far, 1);
    ref var d = ref heap<directLastGeneric<@string>>(out var Ꮡd);
    d = new directLastGeneric<@string>(far, near, "v");
    fmt.Println(Ꮡc.of(directGeneric<nint>.ᏑBox).Decode(), calls(Ꮡc), calls(c), Ꮡd.of(directLastGeneric<@string>.ᏑBox).Decode(), calls(Ꮡd));
    ref var e = ref heap<value<nint>>(out var Ꮡe);
    e = new value<nint>(vNear, vFar, 1);
    var f = new valueLast(vFar, vNear);
    fmt.Println(e.Val.Encode(), calls(Ꮡe), calls(e), f.Val.Encode(), calls(f));
    ref var g = ref heap<overInstance>(out var Ꮡg);
    g = new overInstance(near, new inG<nint>(far.Box, 1));
    ref var h = ref heap<overInstanceGeneric<bool>>(out var Ꮡh);
    h = new overInstanceGeneric<bool>(near, new inG<bool>(far.Box, true), false);
    fmt.Println(Ꮡg.of(overInstance.ᏑBox).Decode(), calls(Ꮡg), Ꮡh.of(overInstanceGeneric<bool>.ᏑBox).Decode(), calls(Ꮡh));
    ref var i = ref heap<below>(out var Ꮡi);
    i = new below(far, farthest);
    ref var j = ref heap<belowLast>(out var Ꮡj);
    j = new belowLast(farthest, far);
    fmt.Println(Ꮡi.of(below.Ꮡin).of(@in.ᏑBox).Decode(), calls(Ꮡi), Ꮡj.of(belowLast.Ꮡin).of(@in.ᏑBox).Decode(), calls(Ꮡj));
    fmt.Println(calls(Ꮡ(new tied(far, new inG<nint>(near, 1)))));
}

} // end main_package
