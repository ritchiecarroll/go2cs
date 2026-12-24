namespace go;

using fmt = fmt_package;
using far = DynamicInterfaceKeywordMethod.far_package;
using lib = DynamicInterfaceKeywordMethod.lib_package;
using DynamicInterfaceKeywordMethod;

partial class main_package {

partial struct overLibNamed {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.lib_package.Named> Named;
}

partial struct overFar {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.far_package.Far> Far;
}

partial struct overFarValue {
    /*embed*/ public DynamicInterfaceKeywordMethod.far_package.FarValue FarValue;
}

partial struct overFarNamed {
    /*embed*/ public DynamicInterfaceKeywordMethod.far_package.FarNamed FarNamed;
}

partial struct overFarther {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.far_package.Farther> Farther;
}

partial struct overFarDefined {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.far_package.FarDefined> FarDefined;
}

partial struct overTwice {
    /*embed*/ internal ж<overFarther> overFarther;
}

partial struct overFarLock {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.far_package.Far> Far;
}

partial struct mine /*global::go.DynamicInterfaceKeywordMethod.lib_package.Holds*/;

// Go method set entry for 'mine.Name()', which Holds promotes from an embedded field; mine is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Name(this mine recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<mine, lib.Holds>(ref recvᴛ).Gate.Name();

// Go method set entry for 'mine.lock()', which Holds promotes from an embedded field; mine is defined over it.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.DynamicInterfaceKeywordMethod.lib_package.Gate))] internal static @string @lock(this mine recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<mine, lib.Holds>(ref recvᴛ).Gate.@lock();

partial struct overMine {
    /*embed*/ internal ж<mine> mine;
}

partial struct overFarGeneric<T> {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.far_package.Far> Far;
    internal T v;
}

internal static @string @lock(this overFarLock _) { return "own"; }

internal static void behindFar(ж<lib.Holds> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    ref var n = ref heap<lib.Named>(out var Ꮡn);
    n = (lib.Named)(h);
    ref var f = ref heap<far.Far>(out var Ꮡf);
    f = new far.Far(Holds: Ꮡh);
    ref var fd = ref heap<far.FarDefined>((far.FarDefined)f, out var Ꮡfd);
    ref var ln = ref heap<overLibNamed>(out var Ꮡln);
    ln = new overLibNamed(Ꮡn);
    ref var fr = ref heap<overFar>(out var Ꮡfr);
    fr = new overFar(Ꮡf);
    ref var fv = ref heap<overFarValue>(out var Ꮡfv);
    fv = new overFarValue(new far.FarValue(Holds: h));
    ref var fn = ref heap<overFarNamed>(out var Ꮡfn);
    fn = new overFarNamed(new far.FarNamed(Named: Ꮡn));
    ref var ft = ref heap<overFarther>(out var Ꮡft);
    ft = new overFarther(Ꮡ(new far.Farther(Far: Ꮡf)));
    ref var de = ref heap<overFarDefined>(out var Ꮡde);
    de = new overFarDefined(Ꮡfd);
    ref var lo = ref heap<overFarLock>(out var Ꮡlo);
    lo = new overFarLock(Ꮡf);
    ref var tw = ref heap<overTwice>(out var Ꮡtw);
    tw = new overTwice(Ꮡft);
    ref var ge = ref heap<overFarGeneric<nint>>(out var Ꮡge);
    ge = new overFarGeneric<nint>(Ꮡf, 1);
    ref var mi = ref heap<mine>((mine)(h), out var Ꮡmi);
    ref var om = ref heap<overMine>(new overMine(Ꮡmi), out var Ꮡom);

    fmt.Println(lib.Use(ln), "|", lib.Use(new overLibNamedжGate(Ꮡln)));
    fmt.Println(lib.Use(fr), "|", lib.Use(new overFarжGate(Ꮡfr)));
    fmt.Println(lib.Use(fv), "|", lib.Use(new overFarValueжGate(Ꮡfv)));
    fmt.Println(lib.Use(fn), "|", lib.Use(new overFarNamedжGate(Ꮡfn)));
    fmt.Println(lib.Use(ft), "|", lib.Use(new overFartherжGate(Ꮡft)));
    fmt.Println(lib.Use(de), "|", lib.Use(new overFarDefinedжGate(Ꮡde)));
    fmt.Println(lib.Use(tw), "|", lib.Use(new overTwiceжGate(Ꮡtw)));
    fmt.Println(lib.Use(ge), "|", lib.Use(new overFarGenericжGate<nint>(Ꮡge)));
    fmt.Println(lib.Use(mi), "|", lib.Use(new mineжGate(Ꮡmi)));
    fmt.Println(lib.Use(om), "|", lib.Use(new overMineжGate(Ꮡom)));
    fmt.Println(lib.Use(lo), "|", lib.Use(new overFarLockжGate(Ꮡlo)), "|", lo.@lock());

    foreach (var (i, v) in range(slice<any>([ln, Ꮡln, fr, Ꮡfr, fv, Ꮡfv, fn, Ꮡfn, ft, Ꮡft, de, Ꮡde, tw, Ꮡtw, ge, Ꮡge, mi, Ꮡmi, om, Ꮡom, lo, Ꮡlo]))) {
        fmt.Println(i, lib.Ask(v));
    }
}

} // end main_package
