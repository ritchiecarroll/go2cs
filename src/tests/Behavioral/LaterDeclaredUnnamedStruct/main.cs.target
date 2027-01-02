namespace go;

using fmt = fmt_package;
using lib = LaterDeclaredUnnamedStruct.lib_package;
using LaterDeclaredUnnamedStruct;

partial class main_package {

partial struct item {
    internal nint n;
}

internal static @string Name(this item i) { return "item"; }
internal static nint Size(this item i) { return i.n; }

partial struct counter {
    internal nint n;
}

internal static @string Name(this ref counter c) {
    c.n++;
    return fmt.Sprint("counter ", c.n);
}

partial struct output {
    /*embed*/ internal both both;
    internal nint id;
}

internal static partial @string show(both b) { return fmt.Sprint(b.Name(), " ", b.Size()); }

internal static both pick(bool first) {
    if (first) {
        return nop;
    }

    return late;
}

internal partial struct main_type /*dyn*/ {
    /*embed*/ internal namer namer;
    /*embed*/ internal sizer sizer;
}

internal static partial void main() {
    var o = Ꮡ(new output(both: nop, id: 3));
    fmt.Println((~o).both.Name(), (~o).both.Size(), o.id);

    both b = nop;
    fmt.Println(b.Size(), AreEqual(b, ((both)nop)), AreEqual(b, ((both)late)));

    b = late;
    fmt.Println(show(b), show(nop), show(pick(true)), show(pick(false)));

    both p = new nopᴛ1жboth(Ꮡlate);
    late.sizer = new item(20);
    fmt.Println(show(p), show(b));

    var list = slice<both>([nop, late, new nopᴛ1жboth(Ꮡnop), new item(5)]);
    var byName = new map<@string, both>{["nop"] = nop};
    var names = slice<namer>([tick, tick]);

    foreach (var (_, one) in range(list)) {
        fmt.Print(one.Size(), " ");
    }

    fmt.Println(byName["nop"].Name(), names[0].Name(), names[1].Name());

    any a = b;
    var (_, isNop) = a._<main_type>(ᐧ);
    fmt.Printf("%v %T\n"u8, isNop, tick);

    lib.Namer n = far;
    lib.Sizer s = far;
    fmt.Println(n.Name(), s.Size());

    lib.Namer m = lib.Pair;
    fmt.Println(m.Name(), lib.Pair.Sizer.Size());

    var ch = new channel<both>(1);
    ch.ᐸꟷ(nop);
    fmt.Println((ᐸꟷ(ch)).Size());
}

} // end main_package
