namespace go;

using fmt = fmt_package;
using emb = PromotedImplFieldShadow.emb_package;
using PromotedImplFieldShadow;

partial class main_package {

partial interface Span :
    emb.Span
{
    void End();
    @string Name();
}

partial interface Finisher :
    emb.Span
{
    void End();
}

partial struct autoSpan {
    /*embed*/ public PromotedImplFieldShadow.emb_package.Span Span;
    internal @string name;
    internal ж<nint> span;
    internal bool ended;
}

internal static void End(this ref autoSpan s) {
    s.ended = true;
    s.span.Value++;
}

internal static @string Name(this ref autoSpan s) { return s.name; }

partial struct valueSpan {
    /*embed*/ public PromotedImplFieldShadow.emb_package.Span Span;
    internal @string name;
    internal nint span;
}

internal static void End(this valueSpan s) { }
internal static @string Name(this valueSpan s) { return fmt.Sprint(s.name, ":", s.span); }

partial struct controlSpan {
    /*embed*/ public PromotedImplFieldShadow.emb_package.Span Span;
    internal @string name;
}

internal static void End(this controlSpan s) { }
internal static @string Name(this controlSpan s) { return s.name; }

partial struct inner {
    internal nint span;
}

partial struct promotedSpan {
    /*embed*/ public PromotedImplFieldShadow.emb_package.Span Span;
    /*embed*/ internal inner inner;
    internal @string name;
}

internal static void End(this promotedSpan s) { }
internal static @string Name(this promotedSpan s) { return fmt.Sprint(s.name, ":", s.span); }

partial struct outer {
    /*embed*/ internal inner inner;
}

partial struct deepSpan {
    /*embed*/ public PromotedImplFieldShadow.emb_package.Span Span;
    /*embed*/ internal outer outer;
    internal @string name;
}

internal static void End(this ref deepSpan s) { s.span++; }
internal static @string Name(this ref deepSpan s) { return fmt.Sprint(s.name, ":", s.span); }

partial struct ptrSpan {
    /*embed*/ public PromotedImplFieldShadow.emb_package.Span Span;
    /*embed*/ internal ж<inner> inner;
    internal @string name;
}

internal static void End(this ptrSpan s) { s.span++; }
internal static @string Name(this ptrSpan s) { return fmt.Sprint(s.name, ":", s.span); }

partial struct ringA {
    /*embed*/ internal ж<ringB> ringB;
    internal nint span;
}

partial struct ringB {
    /*embed*/ internal ж<ringA> ringA;
    internal nint tag;
}

partial struct ringSpan {
    /*embed*/ public PromotedImplFieldShadow.emb_package.Span Span;
    /*embed*/ internal ж<ringB> ringB;
    internal @string name;
}

internal static void End(this ringSpan s) { }
internal static @string Name(this ringSpan s) { return fmt.Sprint(s.name, ":", s.span, s.tag); }

internal static Span _ᴛ1ʗ = new autoSpanжSpan(Ꮡ(new autoSpan()));
internal static Span _ᴛ2ʗ = new valueSpan();
internal static Span _ᴛ3ʗ = new controlSpan();
internal static Finisher _ᴛ4ʗ = new valueSpan();
internal static Span _ᴛ5ʗ = new promotedSpan();
internal static Span _ᴛ6ʗ = new deepSpanжSpan(Ꮡ(new deepSpan()));
internal static Span _ᴛ7ʗ = new ptrSpan();
internal static Span _ᴛ8ʗ = new ringSpan();

internal static partial void main() {
    ref var count = ref heap<nint>(0, out var Ꮡcount);
    var p = Ꮡ(new autoSpan(name: "auto", span: Ꮡcount));

    Span s = new autoSpanжSpan(p);
    s.End();
    s.End();
    fmt.Println(s.Name(), p.ended, count, p.span.Value, s._<ж<autoSpan>>() == p);

    var v = new valueSpan(name: "value", span: 3);
    Span sv = v;
    v.span = 9;
    sv.End();
    fmt.Println(sv.Name(), v.Name());

    Span sc = new controlSpan(name: "control");
    sc.End();
    fmt.Println(sc.Name());

    Finisher f = new valueSpan(name: "finisher", span: 5);
    f.End();
    fmt.Println(f._<Span>().Name());

    emb.Span e = sv;
    var (_, isValue) = e._<valueSpan>(ᐧ);
    fmt.Println(isValue, s._<emb.Span>() != nil);

    Span sp = new promotedSpan(inner: new inner(span: 4), name: "promoted");
    sp.End();
    fmt.Println(sp.Name());

    var d = Ꮡ(new deepSpan(outer: new outer(new inner(span: 6)), name: "deep"));
    Span sd = new deepSpanжSpan(d);
    sd.End();
    fmt.Println(sd.Name(), d.span);

    var @in = Ꮡ(new inner(span: 8));
    Span spp = new ptrSpan(inner: @in, name: "pointer");
    spp.End();
    fmt.Println(spp.Name(), @in.span);

    var b = Ꮡ(new ringB(tag: 2));
    b.ringA = Ꮡ(new ringA(ringB: b, span: 5));
    Span r = new ringSpan(ringB: b, name: "ring");
    r.End();
    fmt.Println(r.Name());
}

} // end main_package
