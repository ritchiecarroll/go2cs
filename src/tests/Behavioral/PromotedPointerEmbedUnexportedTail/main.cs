namespace go;

using fmt = fmt_package;
using strings = strings_package;
using lib = PromotedPointerEmbedUnexportedTail.lib_package;
using PromotedPointerEmbedUnexportedTail;
using System.Runtime.CompilerServices;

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

partial struct chain2Holder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Chain2> Chain2;
}

partial struct boardHolder {
    /*embed*/ public ж<PromotedPointerEmbedUnexportedTail.lib_package.Board> Board;
}

internal static partial nint apply(Func<nint> f) { return f(); }

internal static void reportLater(chainHolder ch) { GoFrame ᒐ = default; try {
    var chʗ1 = ch;
    defer(ᴛ0 => ᴛ0.Report(), chʗ1.Chain.Value.Tally.Value, ref ᒐ);
    ch.Plus(10);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void showAfterBump(ptrInHolder pi) {
    pi.Bump();
    pi.PtrIn.Value.Show();
}

partial struct point {
    internal nint x, y;
}

internal static void Move(this ref point p, nint d) { p.x += d; }

internal static void Report(this point p, channel/*<-*/<nint> c) { c.ᐸꟷ(p.x + p.y); }

internal static nint /*out*/ moveLater() { nint @out = default; GoFrame ᒐ = default; try {
    ref var r = ref heap<point>(new point(1, 2), out var Ꮡr);
    defer([GoFunc("moveLater.func1")] () => {
        @out = Ꮡr.Value.x;
    }, ref ᒐ);
    defer(Ꮡr.Move, (nint)100, ref ᒐ);
    r.Move(5);
    @out = 0;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string podAˢ = "pod-a"u8;
private static readonly @string nodeBˢ = "node-b"u8;
private static readonly @string podCˢ = "pod-c"u8;
private static readonly @string podDˢ = "pod-d"u8;
private static readonly @string svcEˢ = "svc-e"u8;

internal static partial void main() {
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
    var recvʗ1 = p.Plain.nilcheck();
    var bump = recvʗ1.Bump;
    bump();
    fmt.Println(oh.Outer.Bump(), rh.Rev.Plus(5), th.Third.Spin(), lh.local.Bump(), bump());

    var vh = new valueHolder();
    vh.Bump();
    var recvʗ2 = p.Plain.Value;
    var read = [GoWrapper("counter.Read-fm", "PromotedPointerEmbedUnexportedTail/lib")] () => recvʗ2.Read();
    p.Plain.Bump();
    fmt.Println(p.Plain.Value.Read(), vh.Plain.Read(), oh.Outer.Value.Inner.Read(), th.Third.Value.Shell.Peek(), lh.local.Value.Plain.Read(), read(), ((Func<plainHolder, nint>)((p0) => p0.Plain.Value.Read()))(p));

    var pi = new ptrInHolder(lib.NewPtrIn());
    pi.Bump();
    pi.Bump();
    var ch = new chainHolder(lib.NewChain());
    ch.Plus(3);
    var recvʗ3 = ch.Chain.Value.Tally.Value;
    var cht = [GoWrapper("Tally.Total-fm", "PromotedPointerEmbedUnexportedTail/lib")] () => recvʗ3.Total();
    ch.Plus(4);
    var g = new gridHolder(lib.NewGridIn());
    g.Set(0, 5);
    g.Set(1, 6);
    fmt.Println(pi.PtrIn.Value.Read(), cht(), ch.Chain.Value.Total(), g.GridIn.Value.Sum());
    showAfterBump(pi);

    reportLater(ch);
    var sent = new channel<nint>(0);
    var chʗ1 = ch;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Send(ᴛ1), chʗ1.Chain.Value.Tally.Value, sent.AsSendOnly());
    fmt.Println("sent", ᐸꟷ(sent));
    var chʗ2 = ch;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Send(ᴛ1), chʗ2.Chain.Value.Tally.Value, sent.AsSendOnly());
    nint viaEmbed = ᐸꟷ(sent);
    var pp = Ꮡ(new point(7, 1));
    var ppʗ1 = pp;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Report(ᴛ1), (~ppʗ1), sent.AsSendOnly());
    nint viaPointer = ᐸꟷ(sent);
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Report(ᴛ1), new point(8, 2), sent.AsSendOnly());
    fmt.Println("sent", viaEmbed, viaPointer, ᐸꟷ(sent), moveLater());
    ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);
    Ꮡsb.WriteString("built");
    fmt.Println(sb.String());
    var recvʗ4 = ch.Chain.Value.Tally.Value;
    fmt.Println(apply([GoWrapper("Tally.Total-fm", "PromotedPointerEmbedUnexportedTail/lib")] () => recvʗ4.Total()), pi.PtrIn.Value.Read());
    var c2 = new chain2Holder(lib.NewChain2());
    c2.Plus(2);
    var recvʗ5 = c2.Chain2.Value.Tally;
    var c2t = [GoWrapper("Tally.Total-fm", "PromotedPointerEmbedUnexportedTail/lib")] () => recvʗ5.Total();
    c2.Plus(5);
    var b = new boardHolder(lib.NewBoard());
    b.Put(0, 1);
    b.Put(1, 2);
    var recvʗ6 = b.Board.Value.Cells.Value.ΔClone();
    var both = [GoWrapper("Cells.Both-fm", "PromotedPointerEmbedUnexportedTail/lib")] () => recvʗ6.Both();
    b.Put(1, 40);
    fmt.Println(c2t(), c2.Chain2.Value.Total(), both(), b.Board.Value.Both());

    var fs = new fnHolder(fn: [GoFunc("main.func1")] () => 7, add: [GoFunc("main.func2")] (nint dΔ1) => dΔ1 + 1);
    var fo = new fnOuter(f: fs);
    [GoFunc("main.func3")] nint twice(nint dΔ2) => dΔ2 * 2;
    fmt.Println(fs.fn(), fs.add(2), fo.f.add(3), strings.ToUpper("q"), twice(4));
    fmt.Println("paren", "func");
    fmt.Println(deferValue(fs));
}

partial struct fnHolder {
    internal Func<nint> fn;
    internal Func<nint, nint> add;
}

partial struct fnOuter {
    internal fnHolder f;
}

internal static partial nint /*out*/ deferValue(fnHolder fs) { nint @out = default; GoFrame ᒐ = default; try {
    var fsʗ1 = fs;
    defer(ᴛ0 => ᴛ0(), fsʗ1.fn, ref ᒐ);
    var fsʗ2 = fs;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("deferValue.func1")] () => {
        @out = fsʗ2.add(@out);
    }, ref ᒐ);
    @out = 40;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

} // end main_package
