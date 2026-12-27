namespace go;

using fmt = fmt_package;
using wide = DynamicInterfaceKeywordMethod.wide_package;
using DynamicInterfaceKeywordMethod;

partial class main_package {

partial struct beside {
    internal nint n;
}

internal static @string Beside(this beside _) { return "beside"; }

partial interface onlyGate :
    wide.Gate
{
}

partial struct overWide {
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.NamedWide NamedWide;
}

partial struct overWidePointer {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.wide_package.NamedWide> NamedWide;
}

partial struct overOverWide {
    /*embed*/ internal ж<overWidePointer> overWidePointer;
}

partial struct mineWide /*global::go.DynamicInterfaceKeywordMethod.wide_package.HoldsWide*/;

// Go method set entry for 'mineWide.More()', which HoldsWide promotes from an embedded field; mineWide is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string More(this mineWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<mineWide, wide.HoldsWide>(ref recvᴛ).Wide.More();

// Go method set entry for 'mineWide.Title()', which HoldsWide promotes from an embedded field; mineWide is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Title(this mineWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<mineWide, wide.HoldsWide>(ref recvᴛ).Wide.Title();

// Go method set entry for 'mineWide.lock()', which HoldsWide promotes from an embedded field; mineWide is defined over it.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.DynamicInterfaceKeywordMethod.wide_package.Gate))] internal static @string @lock(this mineWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<mineWide, wide.HoldsWide>(ref recvᴛ).Wide.@lock();

// Go method set entry for 'mineWide.seal()', which HoldsWide promotes from an embedded field; mineWide is defined over it.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.DynamicInterfaceKeywordMethod.wide_package.Wide))] internal static void seal(this mineWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<mineWide, wide.HoldsWide>(ref recvᴛ).Wide.seal();

partial struct overMineWide {
    /*embed*/ internal mineWide mineWide;
}

partial struct gateBeside {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.wide_package.Holds> Holds;
    /*embed*/ internal beside beside;
}

partial struct onlyBeside {
    /*embed*/ internal onlyGate onlyGate;
    /*embed*/ internal beside beside;
}

partial struct apart {
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.HoldsLocker HoldsLocker;
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.HoldsTitler HoldsTitler;
}

partial struct apartPointers {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.wide_package.HoldsLocker> HoldsLocker;
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.wide_package.HoldsTitler> HoldsTitler;
}

partial struct apartNamed {
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.NamedLocker NamedLocker;
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.Titler Titler;
}

partial struct apartMore {
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.HoldsMore HoldsMore;
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.HoldsTitler HoldsTitler;
}

partial struct apartOwn {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.wide_package.HoldsLocker> HoldsLocker;
    /*embed*/ internal beside beside;
}

partial struct overApart {
    /*embed*/ internal ж<apart> apart;
}

partial struct apartGeneric<T> {
    /*embed*/ internal apart apart;
    internal T v;
}

partial struct wideApart {
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.HoldsLocker HoldsLocker;
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.HoldsSealer HoldsSealer;
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.wide_package.HoldsTitler> HoldsTitler;
    /*embed*/ internal beside beside;
}

partial struct wideUnsealed {
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.Unsealed Unsealed;
    /*embed*/ public DynamicInterfaceKeywordMethod.wide_package.HoldsLocker HoldsLocker;
    /*embed*/ internal beside beside;
}

internal static @string Title(this apartOwn _) { return "own"; }
internal static @string More(this wideApart _) { return "apart"; }
internal static @string More(this wideUnsealed _) { return "unsealed"; }
internal static @string Title(this wideUnsealed _) { return "own"; }

internal static partial @string useOnly(onlyGate g) { return wide.Use(g); }

internal static void behindOthers() {
    ref var d = ref heap<wide.Door>(out var Ꮡd);
    d = new wide.Door(N: "d");
    var o = new wide.Door(N: "o");
    ref var nw = ref heap<wide.NamedWide>(new wide.NamedWide(new wide.HoldsWide(Wide: d)), out var Ꮡnw);
    ref var hl = ref heap<wide.HoldsLocker>(out var Ꮡhl);
    hl = new wide.HoldsLocker(Locker: o);
    ref var hn = ref heap<wide.HoldsTitler>(out var Ꮡhn);
    hn = new wide.HoldsTitler(Titler: d);
    ref var w = ref heap<overWide>(out var Ꮡw);
    w = new overWide(nw);
    ref var wp = ref heap<overWidePointer>(out var Ꮡwp);
    wp = new overWidePointer(Ꮡnw);
    ref var mw = ref heap<mineWide>(out var Ꮡmw);
    mw = new mineWide(new wide.HoldsWide(Wide: d));
    ref var ow = ref heap<overOverWide>(out var Ꮡow);
    ow = new overOverWide(Ꮡwp);
    ref var om = ref heap<overMineWide>(out var Ꮡom);
    om = new overMineWide(mw);
    ref var gb = ref heap<gateBeside>(out var Ꮡgb);
    gb = new gateBeside(Ꮡ(new wide.Holds(Gate: new wide_DoorᴠGate(d))), new beside());
    ref var ob = ref heap<onlyBeside>(out var Ꮡob);
    ob = new onlyBeside(new wide_DoorᴠonlyGate(d), new beside());
    ref var a = ref heap<apart>(out var Ꮡa);
    a = new apart(hl, hn);
    ref var ap = ref heap<apartPointers>(out var Ꮡap);
    ap = new apartPointers(Ꮡhl, Ꮡhn);
    ref var an = ref heap<apartNamed>(out var Ꮡan);
    an = new apartNamed(new wide.NamedLocker(new wide.HoldsLocker(Locker: o)), d);
    ref var am = ref heap<apartMore>(out var Ꮡam);
    am = new apartMore(new wide.HoldsMore(HoldsLocker: hl), hn);
    ref var ao = ref heap<apartOwn>(out var Ꮡao);
    ao = new apartOwn(Ꮡhl, new beside());
    ref var oa = ref heap<overApart>(out var Ꮡoa);
    oa = new overApart(Ꮡa);
    ref var ag = ref heap<apartGeneric<nint>>(out var Ꮡag);
    ag = new apartGeneric<nint>(a, 1);
    ref var wa = ref heap<wideApart>(out var Ꮡwa);
    wa = new wideApart(hl, new wide.HoldsSealer(Sealer: o), Ꮡhn, new beside());
    ref var wu = ref heap<wideUnsealed>(out var Ꮡwu);
    wu = new wideUnsealed(new wide.Unsealed(Sealer: o), hl, new beside());

    fmt.Println(useOnly(w), "|", useOnly(new overWideжonlyGate(Ꮡw)), "|", wide.UseWide(w), "|", wide.UseWide(new overWideжWide(Ꮡw)));
    fmt.Println(useOnly(wp), "|", useOnly(new overWidePointerжonlyGate(Ꮡwp)), "|", wide.UseWide(wp), "|", wide.UseWide(new overWidePointerжWide(Ꮡwp)));
    fmt.Println(useOnly(ow), "|", useOnly(new overOverWideжonlyGate(Ꮡow)), "|", wide.UseWide(ow), "|", wide.UseWide(new overOverWideжWide(Ꮡow)));
    fmt.Println(useOnly(mw), "|", useOnly(new mineWideжonlyGate(Ꮡmw)), "|", wide.UseWide(mw), "|", wide.UseWide(new mineWideжWide(Ꮡmw)));
    fmt.Println(useOnly(om), "|", useOnly(new overMineWideжonlyGate(Ꮡom)), "|", wide.UseWide(om), "|", wide.UseWide(new overMineWideжWide(Ꮡom)));
    fmt.Println(useOnly(gb), "|", useOnly(new gateBesideжonlyGate(Ꮡgb)), "|", wide.Use(gb), "|", wide.Use(new gateBesideжGate(Ꮡgb)));
    fmt.Println(useOnly(ob), "|", useOnly(new onlyBesideжonlyGate(Ꮡob)), "|", wide.Use(ob), "|", wide.Use(new onlyBesideжGate(Ꮡob)));
    fmt.Println(useOnly(a), "|", useOnly(new apartжonlyGate(Ꮡa)), "|", wide.Use(a), "|", wide.Use(new apartжGate(Ꮡa)));
    fmt.Println(useOnly(ap), "|", useOnly(new apartPointersжonlyGate(Ꮡap)), "|", wide.Use(ap), "|", wide.Use(new apartPointersжGate(Ꮡap)));
    fmt.Println(useOnly(an), "|", useOnly(new apartNamedжonlyGate(Ꮡan)), "|", wide.Use(an), "|", wide.Use(new apartNamedжGate(Ꮡan)));
    fmt.Println(useOnly(am), "|", useOnly(new apartMoreжonlyGate(Ꮡam)), "|", wide.Use(am), "|", wide.Use(new apartMoreжGate(Ꮡam)));
    fmt.Println(useOnly(ao), "|", useOnly(new apartOwnжonlyGate(Ꮡao)), "|", wide.Use(ao), "|", wide.Use(new apartOwnжGate(Ꮡao)));
    fmt.Println(useOnly(oa), "|", useOnly(new overApartжonlyGate(Ꮡoa)), "|", wide.Use(oa), "|", wide.Use(new overApartжGate(Ꮡoa)));
    fmt.Println(wide.Use(ag), "|", wide.Use(new apartGenericжGate<nint>(Ꮡag)));
    fmt.Println(useOnly(wa), "|", useOnly(new wideApartжonlyGate(Ꮡwa)), "|", wide.UseWide(wa), "|", wide.UseWide(new wideApartжWide(Ꮡwa)));
    fmt.Println(useOnly(wu), "|", useOnly(new wideUnsealedжonlyGate(Ꮡwu)), "|", wide.UseWide(wu), "|", wide.UseWide(new wideUnsealedжWide(Ꮡwu)));

    foreach (var (i, v) in range(slice<any>([w, Ꮡw, wp, Ꮡwp, ow, Ꮡow, mw, Ꮡmw, om, Ꮡom, gb, Ꮡgb, ob, Ꮡob, a, Ꮡa, ap, Ꮡap, an, Ꮡan, am, Ꮡam, ao, Ꮡao, oa, Ꮡoa, ag, Ꮡag, wa, Ꮡwa, wu, Ꮡwu]))) {
        fmt.Println(i, wide.Ask(v));
    }
}

} // end main_package
