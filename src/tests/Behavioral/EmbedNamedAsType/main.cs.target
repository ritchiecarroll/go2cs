namespace go;

using fmt = fmt_package;
using @in = EmbedNamedAsType.in_package;
using mid = EmbedNamedAsType.mid_package;
using EmbedNamedAsType;

partial class main_package {

partial struct Inline {
    /*embed*/ public EmbedNamedAsType.mid_package.Header Header;
}

partial struct Header {
    /*embed*/ public EmbedNamedAsType.mid_package.Header ΔHeader;
}

partial struct Deep {
    /*embed*/ public ж<Inline> Inline;
}

partial struct Base {
    /*embed*/ public EmbedNamedAsType.mid_package.Base ΔBase;
}

partial struct Wrap {
    /*embed*/ public Header Header;
}

partial struct Both {
    /*embed*/ public Wrap Wrap;
    internal @string name;
}

internal static ж<Both> fill(this ж<Both> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    Ꮡb.of(Both.ᏑWrap).of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("both", b.name);
    Ꮡb.ᏑWrap.of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("wrap", "");
    Ꮡb.of(Both.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("head", "");
    return Ꮡb;
}

partial struct Holder {
    public Header Head;
    public ж<Header> Ptr;
}

internal static partial void initInline(ж<Inline> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    Ꮡh.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Set("a", "1");
    (h).Set("b", "2");
    Ꮡh.ᏑHeader.of(mid.Header.ᏑΔHeader).Set("c", "3");
    h.Header.ΔHeader.Set("d", "4");
    if (Ꮡh.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Len() > 3) {
        var recvʗ1 = Ꮡh.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader);
        var f = [GoWrapper("(*Header).Set-fm", "EmbedNamedAsType/in")] (@string p1, @string p2) => recvʗ1.Set(p1, p2);
        f("e", "5");
        defer(Ꮡh.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Set, (@string)"f", (@string)"6", ref ᒐ);
    }
    add(Ꮡh.ᏑHeader);
    add2(Ꮡh.ᏑHeader.ᏑΔHeader);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void add(ж<mid.Header> h) { h.of(mid.Header.ᏑΔHeader).Set("g", "7"); }

internal static void add2(ж<@in.Header> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    h.Set("h", "8");
}

internal static void own(this ref Header h) {
    var evalᴛ1 = h.ΔHeader.ΔHeader.Len();
    var evalᴛ2 = fmt.Sprint(evalᴛ1);
    h.ΔHeader.ΔHeader.Set("own", evalᴛ2);
    h.ΔHeader.ΔHeader.Set("x", "y");
}

internal static nint value(Header h) {
    h.ΔHeader.ΔHeader.Set("copy", "");
    return h.ΔHeader.ΔHeader.Len();
}

partial interface setter {
    void Set(@string k, @string v);
    nint Len();
}

internal static partial void main() {
    var i = Ꮡ(new Inline());
    initInline(i);
    fmt.Println(i.Value.Header.ΔHeader.All(), i.of(Inline.ᏑHeader).Text());
    ref var h = ref heap(new Header(), out var Ꮡh);
    h.own();
    Ꮡh.of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("z", "0");
    fmt.Println(value(h), h.ΔHeader.ΔHeader.All(), h.ΔHeader.ΔHeader.All(), Ꮡh.of(Header.ᏑΔHeader).Text());
    ref var d = ref heap<Deep>(new Deep(i), out var Ꮡd);
    d.Inline.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Set("deep", "");
    (Ꮡd).Value.Inline.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Set("deeper", "");
    fmt.Println(d.Inline.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Len(), i.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Len());
    ref var o = ref heap<Holder>(new Holder(Ptr: Ꮡh), out var Ꮡo);
    Ꮡo.ᏑHead.of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("q", "r");
    o.Ptr.of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("s", "t");
    Ꮡo.ᏑHead.of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("u", "v");
    fmt.Println(o.Head.ΔHeader.ΔHeader.All(), h.ΔHeader.ΔHeader.All());
    foreach (var (_, s) in range(slice<setter>([new Inlineжsetter(i), new Headerжsetter(Ꮡh), d, new Headerжsetter(Ꮡo.ᏑHead)]))) {
        s.Set("i", "");
        fmt.Print(s.Len(), " ");
    }
    var m = ((Action<ж<Inline>, @string, @string>)([GoWrapper("(*Inline).Set")] (p0, p1, p2) => builtin.wrapperRecv(p0).of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Set(p1, p2)));
    m(i, "m", "");
    var arr = slice<Inline>([new(), new()]);
    arr[1].Header.ΔHeader.Set("arr", "");
    var p = Ꮡ(arr, 1);
    p.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Set("p", "");
    ref var b = ref heap<Base>(new Base(new mid.Base(ΔBase: Ꮡ(new @in.Base()))), out var Ꮡb);
    b.Inc();
    (Ꮡb).Inc();
    fmt.Println(i.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Len(), arr[1].Header.ΔHeader.All(), b.N, b.ΔBase.ΔBase.N);
    fmt.Printf("%+v\n"u8, h);
    ref var w = ref heap<Both>(new Both(name: "n"), out var Ꮡw);
    Ꮡw.of(Both.ᏑWrap).of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("w", "");
    fmt.Println(Ꮡw.fill().of(Both.ᏑWrap).of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Len(), w.Wrap.Header.ΔHeader.ΔHeader.All(), Ꮡw.of(Both.ᏑWrap).of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).Text());
    var bs = new map<@string, ж<Both>>{["b"] = Ꮡw};
    bs["b"].of(Both.ᏑWrap).of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Set("m", "");
    var recvʗ1 = bs["b"].of(Both.ᏑWrap).of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader);
    var f = [GoWrapper("(*Header).Len-fm", "EmbedNamedAsType/in")] () => recvʗ1.Len();
    fmt.Println(f(), @new<Wrap>().of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Len(), ((Func<ж<Both>, nint>)([GoWrapper("(*Both).Len")] (p0) => builtin.wrapperRecv(p0).of(Both.ᏑWrap).of(Wrap.ᏑHeader).of(Header.ᏑΔHeader).of(mid.Header.ᏑΔHeader).Len()))(Ꮡw));
}

} // end main_package
