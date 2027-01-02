namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface locker {
    nint @lock();
    bool @checked();
}

partial struct gate {
    internal nint holds;
    internal ж<gate> self;
}

internal static nint @lock(this ж<gate> Ꮡg) {
    ref var g = ref Ꮡg.DerefOrNull();

    g.self = Ꮡg;
    g.self.holds++;
    return g.holds;
}

internal static bool @checked(this ж<gate> Ꮡg) {
    ref var g = ref Ꮡg.DerefOrNull();

    g.self = Ꮡg;
    return g.self.holds > 1;
}

partial struct label {
    internal @string text;
}

partial struct inner {
    /*embed*/ internal gate gate;
}

partial struct outer {
    /*embed*/ internal label label;
    /*embed*/ internal inner inner;
}

partial struct overOuter {
    /*embed*/ internal ж<outer> outer;
}

partial struct withGate {
    /*embed*/ internal label label;
    /*embed*/ internal gate gate;
}

partial struct overWithGate {
    /*embed*/ internal ж<withGate> withGate;
}

internal static partial void hold(@string text, locker l) { fmt.Println(text, l.@checked(), l.@lock(), l.@lock(), l.@checked()); }

internal static void keywordMethods() {
    ref var a = ref heap<overOuter>(new overOuter(Ꮡ(new outer(new label("two"), new inner()))), out var Ꮡa);
    hold("value, two embeds down", a);
    hold("pointer, two embeds down", new overOuterжlocker(Ꮡa));
    fmt.Println(a.outer.of(outer.Ꮡinner).of(inner.Ꮡgate).@lock(), a.holds, a.self == a.outer.Ꮡinner.Ꮡgate);

    ref var b = ref heap<overWithGate>(new overWithGate(Ꮡ(new withGate(new label("one"), new gate()))), out var Ꮡb);
    hold("value, one embed down", b);
    hold("pointer, one embed down", new overWithGateжlocker(Ꮡb));
    fmt.Println(b.withGate.of(withGate.Ꮡgate).@lock(), b.holds, b.self == b.withGate.Ꮡgate);
}

} // end main_package
