namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface namer {
    @string name();
}

partial interface counter {
    @string name();
    nint add();
}

partial struct leaf {
    internal @string s;
    internal nint n;
    internal ж<leaf> self;
}

internal static @string name(this ref leaf l) { return l.s; }

internal static nint add(this ж<leaf> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.n++;
    l.self = Ꮡl;
    return l.self.n;
}

partial struct mid {
    /*embed*/ internal leaf leaf;
}

internal static nint other(this ref mid m) { return 100 + m.n; }

partial struct low {
    /*embed*/ internal mid mid;
}

partial struct near {
    /*embed*/ internal ж<leaf> leaf;
    /*embed*/ internal mid mid;
}

partial struct nearLast {
    /*embed*/ internal mid mid;
    /*embed*/ internal ж<leaf> leaf;
}

partial struct nearValue {
    /*embed*/ internal mid mid;
    /*embed*/ internal leaf leaf;
}

partial struct deeper {
    /*embed*/ internal ж<leaf> leaf;
    /*embed*/ internal low low;
}

partial struct tie {
    /*embed*/ internal mid mid;
    /*embed*/ internal second second;
}

partial struct second {
    /*embed*/ internal leaf leaf;
}

partial struct overNear {
    /*embed*/ internal ж<near> near;
}
partial struct overNearLast {
    /*embed*/ internal ж<nearLast> nearLast;
}
partial struct overNearValue {
    /*embed*/ internal ж<nearValue> nearValue;
}
partial struct overDeeper {
    /*embed*/ internal ж<deeper> deeper;
}
partial struct overTie {
    /*embed*/ internal ж<tie> tie;
}
partial struct twoUp {
    /*embed*/ internal overNear overNear;
}

internal static mid far() { return new mid(new leaf(s: "far", n: 50)); }

internal static partial void show(@string what, counter c) { fmt.Println(what, c.name(), c.add(), c.add()); }

internal partial interface main_type /*dyn*/ {
    nint other();
}

internal static partial void main() {
    var a = Ꮡ(new overNear(Ꮡ(new near(Ꮡ(new leaf(s: "near")), far()))));
    show("near", new overNearжcounter(a));
    show("near by value", a.Value);
    var evalᴛ1 = a.name();
    var evalᴛ2 = a.Value.near.of(near.Ꮡmid).other();
    fmt.Println(evalᴛ1, a.n, a.leaf.n, a.mid.n, evalᴛ2);

    var b = Ꮡ(new overNearLast(Ꮡ(new nearLast(far(), Ꮡ(new leaf(s: "near"))))));
    show("nearLast", new overNearLastжcounter(b));
    var evalᴛ3 = b.name();
    var evalᴛ4 = b.Value.nearLast.of(nearLast.Ꮡmid).other();
    fmt.Println(evalᴛ3, b.n, b.mid.n, evalᴛ4);

    var c = new overNearValue(Ꮡ(new nearValue(far(), new leaf(s: "near"))));
    show("nearValue", c);
    var evalᴛ5 = c.nearValue.of(nearValue.Ꮡleaf).name();
    var evalᴛ6 = c.nearValue.of(nearValue.Ꮡmid).other();
    fmt.Println(evalᴛ5, c.n, c.mid.n, evalᴛ6);

    var d = new overDeeper(Ꮡ(new deeper(Ꮡ(new leaf(s: "near")), new low(far()))));
    show("deeper", d);
    var evalᴛ7 = d.name();
    var evalᴛ8 = d.deeper.of(deeper.Ꮡlow).of(low.Ꮡmid).other();
    fmt.Println(evalᴛ7, d.n, d.mid.n, evalᴛ8);

    var e = new twoUp(a.Value);
    show("twoUp", e);
    fmt.Println(e.name(), e.n, a.mid.n);

    var (other, ok) = ((any)a.OrTypedNil())._<main_type>(ᐧ);
    fmt.Println(ok, other.other());

    (_, ok) = ((any)new overTie(Ꮡ(new tie())))._<namer>(ᐧ);
    fmt.Println("tie", ok);

    var f = ((Func<namer, @string>)([GoWrapper("namer.name")] (p0) => builtin.wrapperRecv(p0).name()));
    fmt.Println(f(new overNearжnamer(a)), f(new overNearLastжnamer(b)), f(c), f(d), f(e));

    keywordMethods();
}

} // end main_package
