namespace go;

using fmt = fmt_package;
using lib = DynamicInterfaceKeywordMethod.lib_package;
using DynamicInterfaceKeywordMethod;

partial class main_package {

partial struct genericGate<T> {
    /*embed*/ public DynamicInterfaceKeywordMethod.lib_package.Gate Gate;
    internal T v;
}

partial struct overValue {
    /*embed*/ public DynamicInterfaceKeywordMethod.lib_package.Holds Holds;
}

partial struct overPointer {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.lib_package.Holds> Holds;
}

partial struct overPointers {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.lib_package.HoldsPointer> HoldsPointer;
}

partial struct overBelow {
    /*embed*/ internal overPointer overPointer;
}

partial struct overBelowPointer {
    /*embed*/ internal ж<overPointer> overPointer;
}

partial struct overDoor {
    /*embed*/ public DynamicInterfaceKeywordMethod.lib_package.Door Door;
}

partial struct overDoorPointer {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.lib_package.Door> Door;
}

partial struct overKnob {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.lib_package.Knob> Knob;
}

partial struct overBoth {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.lib_package.Both> Both;
}

partial struct overBeside {
    /*embed*/ public ж<DynamicInterfaceKeywordMethod.lib_package.Holds> Holds;
    /*embed*/ public DynamicInterfaceKeywordMethod.lib_package.Tag Tag;
}

partial struct overGate {
    /*embed*/ public DynamicInterfaceKeywordMethod.lib_package.Gate Gate;
}

partial struct overNamed /*overPointer*/;

// Go method set entry for 'overNamed.Name()', which overPointer promotes from an embedded field; overNamed is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static @string Name(this overNamed recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overNamed, overPointer>(ref recvᴛ).Holds.Value.Gate.Name();

// Go method set entry for 'overNamed.lock()', which overPointer promotes from an embedded field; overNamed is defined over it.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.DynamicInterfaceKeywordMethod.lib_package.Gate))] internal static @string @lock(this overNamed recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overNamed, overPointer>(ref recvᴛ).Holds.Value.Gate.@lock();

internal static void behindPointers() {
    ref var d = ref heap<lib.Door>(new lib.Door(N: "d"), out var Ꮡd);
    var h = Ꮡ(new lib.Holds(Gate: d));
    ref var g = ref heap<genericGate<nint>>(out var Ꮡg);
    g = new genericGate<nint>(d, 1);
    ref var v = ref heap<overValue>(out var Ꮡv);
    v = new overValue(h.Value);
    ref var p = ref heap<overPointer>(out var Ꮡp);
    p = new overPointer(h);
    ref var pp = ref heap<overPointers>(out var Ꮡpp);
    pp = new overPointers(Ꮡ(new lib.HoldsPointer(Holds: h)));
    ref var b = ref heap<overBelow>(out var Ꮡb);
    b = new overBelow(p);
    ref var bp = ref heap<overBelowPointer>(out var Ꮡbp);
    bp = new overBelowPointer(Ꮡp);
    ref var @do = ref heap<overDoor>(out var Ꮡdo);
    @do = new overDoor(d);
    ref var dp = ref heap<overDoorPointer>(out var Ꮡdp);
    dp = new overDoorPointer(Ꮡd);
    ref var k = ref heap<overKnob>(out var Ꮡk);
    k = new overKnob(Ꮡ(new lib.Knob(N: "k")));
    ref var bo = ref heap<overBoth>(out var Ꮡbo);
    bo = new overBoth(Ꮡ(new lib.Both(Gate: d, Mark: new lib.Tag(N: 1))));
    ref var bs = ref heap<overBeside>(out var Ꮡbs);
    bs = new overBeside(h, new lib.Tag(N: 2));
    ref var di = ref heap<overGate>(out var Ꮡdi);
    di = new overGate(new lib.KnobжGate(Ꮡ(new lib.Knob(N: "q"))));
    ref var n = ref heap<overNamed>(out var Ꮡn);
    n = (overNamed)p;

    fmt.Println(lib.Use(g), "|", lib.Use(new genericGateжGate<nint>(Ꮡg)));
    fmt.Println(lib.Use(v), "|", lib.Use(new overValueжGate(Ꮡv)));
    fmt.Println(lib.Use(p), "|", lib.Use(new overPointerжGate(Ꮡp)));
    fmt.Println(lib.Use(pp), "|", lib.Use(new overPointersжGate(Ꮡpp)));
    fmt.Println(lib.Use(b), "|", lib.Use(new overBelowжGate(Ꮡb)));
    fmt.Println(lib.Use(bp), "|", lib.Use(new overBelowPointerжGate(Ꮡbp)));
    fmt.Println(lib.Use(@do), "|", lib.Use(new overDoorжGate(Ꮡdo)));
    fmt.Println(lib.Use(dp), "|", lib.Use(new overDoorPointerжGate(Ꮡdp)));
    fmt.Println(lib.Use(k), "|", lib.Use(new overKnobжGate(Ꮡk)));
    fmt.Println(lib.Use(bo), "|", lib.Use(new overBothжGate(Ꮡbo)));
    fmt.Println(lib.Use(bs), "|", lib.Use(new overBesideжGate(Ꮡbs)));
    fmt.Println(lib.Use(di), "|", lib.Use(new overGateжGate(Ꮡdi)));
    fmt.Println(lib.Use(n), "|", lib.Use(new overNamedжGate(Ꮡn)));

    foreach (var (i, vΔ1) in range(slice<any>([g, Ꮡg, v, Ꮡv, p, Ꮡp, pp, Ꮡpp, b, Ꮡb, bp, Ꮡbp, @do, Ꮡdo, dp, Ꮡdp, k, Ꮡk, bo, Ꮡbo, bs, Ꮡbs, di, Ꮡdi, n, Ꮡn]))) {
        fmt.Println(i, lib.Ask(vΔ1));
    }

    behindFar(h);
}

} // end main_package
