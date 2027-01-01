namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct node {
    internal @string name;
}

internal static @string kind(this ref node n) { return "node"; }

partial struct one {
    /*embed*/ internal ж<node> node;
}
partial struct two {
    /*embed*/ internal one one;
}
partial struct three {
    /*embed*/ internal ж<two> two;
}
partial struct valued {
    /*embed*/ internal mid mid;
}
partial struct mid {
    /*embed*/ internal ж<under> under;
}
partial struct under {
    /*embed*/ internal node node;
}
partial struct holder {
    internal one o;
}

internal static ж<node> rename(this ж<node> Ꮡn, @string s) {
    ref var n = ref Ꮡn.DerefOrNull();

    n.name = s;
    return Ꮡn;
}

internal static holder mkh() { return new holder(mk()); }
internal static valued mkv() { return new valued(new mid(Ꮡ(new under(new node("u"))))); }

internal static one mk() { return new one(Ꮡ(new node("a"))); }

internal static partial void main() { GoFrame ᒐ = default; try {
    fmt.Println(mk().node.kind());
    var m = new map<@string, one>{["a"] = mk()};
    fmt.Println(m["a"].node.kind());
    any x = mk();
    fmt.Println(x._<one>().node.kind());
    foreach (var (_, vᴛ1) in range(slice<one>([mk()]))) {
        var o = vᴛ1;

        fmt.Println(o.kind());
    }
    var ch = new channel<one>(1);
    ch.ᐸꟷ(mk());
    fmt.Println((ᐸꟷ(ch)).node.kind());
    fmt.Println(new one(Ꮡ(new node())).node.kind());
    fmt.Println(new two(mk()).one.node.kind(), new three(Ꮡ(new two(mk()))).two.Value.one.node.kind(), mkh().o.node.kind(), (mk()).node.kind(), ((one)mk()).node.kind(), mkv().mid.under.of(under.Ꮡnode).kind());
    var evalᴛ1 = mk();
    var evalᴛ2 = evalᴛ1.rename("r");
    var evalᴛ3 = mkv();
    var evalᴛ4 = evalᴛ3.rename("v");
    var evalᴛ5 = m["a"].rename("in map");
    fmt.Println(evalᴛ2.name, evalᴛ4.name, evalᴛ5.name, m["a"].name);
    fmt.Println(array<one>([mk()])[0].node.kind(), func([GoFunc("main.func1")] one () => {
        return mk();
    })().node.kind());
    defer(ᴛ0 => ᴛ0.kind(), mk().node, ref ᒐ);
    var recvʗ1 = mk().node;
    var f = recvʗ1.kind;
    fmt.Println(f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
