namespace go;

using fmt = fmt_package;
using lib = PromotedPointerEmbedUnexportedTail.lib_package;
using PromotedPointerEmbedUnexportedTail;

partial class main_package {

partial struct events {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Client<@string>> Client;
}

internal static slice<@string> search(this ref events e, @string prefix) {
    slice<@string> @out = default;

    foreach (var (_, s) in range(e.Client.List())) {
        if (len(s) >= len(prefix) && s.slice(0, len(prefix)) == prefix) {
            @out = append(@out, s);
        }
    }

    return @out;
}

partial struct plainHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Plain> Plain;
}

partial struct deepHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Deep> Deep;
}

partial struct openHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Open> Open;
}

partial struct outerHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Outer> Outer;
}

partial struct revHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Rev> Rev;
}

partial struct thirdHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Third> Third;
}

partial struct valueHolder {
    /*embed*/ public PromotedPointerEmbedUnexportedTail.lib_package.Plain Plain;
}

partial struct local {
    /*embed*/ public PromotedPointerEmbedUnexportedTail.lib_package.Plain Plain;
}

partial struct localHolder {
    /*embed*/ internal ж<local> local;
}

partial struct ptrInHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.PtrIn> PtrIn;
}

partial struct chainHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Chain> Chain;
}

partial struct gridHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.GridIn> GridIn;
}

internal static void deferShow(ptrInHolder pi) { GoFrame ᒐ = default; try {
    var piʗ1 = pi;
    defer(ᴛ0 => ᴛ0.Show(), piʗ1.PtrIn.Value.counter.Value, ref ᒐ);
    pi.Bump();
    pi.PtrIn.Value.Show();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string podAˢ = "pod-a"u8;
private static readonly @string nodeBˢ = "node-b"u8;
private static readonly @string podCˢ = "pod-c"u8;
private static readonly @string podDˢ = "pod-d"u8;
private static readonly @string svcEˢ = "svc-e"u8;

internal static void main() {
    ref var e = ref heap<events>(new events(lib.NewClient<@string>("events")), out var Ꮡe);
    e.Client.Add(podAˢ);
    e.Client.Add(nodeBˢ);
    e.Client.Add(podCˢ);
    var evalᴛ1 = e.Client.Count();
    var evalᴛ2 = e.Client.List();
    var evalᴛ3 = e.search("pod");
    fmt.Println(e.Client.Name, evalᴛ1, evalᴛ2, evalᴛ3);

    var other = new events(e.Client);
    other.Client.Add(podDˢ);
    fmt.Println(e.Client.Count(), other.Client.Count(), e.search("pod"));

    var pe = Ꮡe;
    pe.Value.Client.Add(svcEˢ);
    fmt.Println(pe.Value.Client.Count(), len(pe.Value.Client.List()));

    var p = new plainHolder(Ꮡ(new lib.Plain()));
    p.Plain.Bump();
    fmt.Println(p.Plain.Bump());

    var d = new deepHolder(Ꮡ(new lib.Deep()));
    d.Deep.Bump();
    d.Deep.Bump();
    fmt.Println(d.Deep.Bump());

    var o = new openHolder(Ꮡ(new lib.Open()));
    o.Open.of(lib.Open.ᏑTally).Plus(2);
    fmt.Println(o.Open.of(lib.Open.ᏑTally).Plus(3));

    var oh = new outerHolder(Ꮡ(new lib.Outer()));
    oh.Outer.Bump();
    var rh = new revHolder(Ꮡ(new lib.Rev()));
    rh.Rev.Plus(4);
    var th = new thirdHolder(Ꮡ(new lib.Third()));
    th.Third.Spin();
    var lh = new localHolder(Ꮡ(new local()));
    lh.local.Bump();
    var bump = Ꮡ(p).Bump;
    bump();
    fmt.Println(oh.Outer.Bump(), rh.Rev.Plus(5), th.Third.Spin(), lh.local.Bump(), bump());

    var vh = new valueHolder();
    vh.Bump();
    var recvʗ1 = p.Plain.Value;
    var read = () => recvʗ1.Read();
    p.Plain.Bump();
    fmt.Println(p.Plain.Value.Read(), vh.Plain.Read(), oh.Outer.Value.Inner.Read(), th.Third.Value.Shell.Peek(), lh.local.Value.Plain.Read(), read(), ((Func<plainHolder, nint>)((p0) => p0.Plain.Value.Read()))(p));

    var pi = new ptrInHolder(lib.NewPtrIn());
    pi.Bump();
    var recvʗ2 = pi.PtrIn.Value.counter.Value;
    var pir = () => recvʗ2.Read();
    pi.Bump();
    var ch = new chainHolder(lib.NewChain());
    ch.Plus(3);
    var recvʗ3 = ch.Chain.Value.link.Tally.Value;
    var cht = () => recvʗ3.Total();
    ch.Plus(4);
    var g = new gridHolder(lib.NewGridIn());
    g.Set(0, 5);
    var recvʗ4 = g.GridIn.Value.grid.Value.ΔClone();
    var gs = () => recvʗ4.Sum();
    g.Set(1, 6);
    fmt.Println(pir(), pi.PtrIn.Value.Read(), cht(), ch.Chain.Value.Total(), gs(), g.GridIn.Value.Sum());
    deferShow(pi);
}

} // end main_package
