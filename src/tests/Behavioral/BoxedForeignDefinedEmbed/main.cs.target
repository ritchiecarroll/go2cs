namespace go;

using fmt = fmt_package;
using lib = BoxedForeignDefinedEmbed.lib_package;
using BoxedForeignDefinedEmbed;

partial class main_package {

partial struct low {
    public @string Name, Tag, Item;
}
partial struct deep {
    /*embed*/ internal low low;
}
partial struct deeper {
    /*embed*/ internal deep deep;
}

partial struct over /*global::go.BoxedForeignDefinedEmbed.lib_package.Def*/;

partial struct value {
    /*embed*/ internal deep deep;
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.Def Def;
}

partial struct pointer {
    /*embed*/ internal deep deep;
    /*embed*/ public ж<BoxedForeignDefinedEmbed.lib_package.Def> Def;
}

partial struct twice {
    /*embed*/ internal deep deep;
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.DefDef DefDef;
}

partial struct promoted {
    /*embed*/ internal deeper deeper;
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.Mid Mid;
}

partial struct embedded {
    /*embed*/ internal deeper deeper;
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.DefWrap DefWrap;
}

partial struct generic {
    /*embed*/ internal deep deep;
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.DefGen DefGen;
}

partial struct local {
    /*embed*/ internal deep deep;
    /*embed*/ internal over over;
}

partial struct farther {
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.Far Far;
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.Def Def;
}

partial struct mid {
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.Def Def;
}

partial struct through {
    /*embed*/ internal deeper deeper;
    /*embed*/ internal mid mid;
}

partial struct alone {
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.Def Def;
}

partial struct aloneIn {
    /*embed*/ public BoxedForeignDefinedEmbed.lib_package.DefWrap DefWrap;
}

internal static void main() {
    var v = Ꮡ(new value());
    v.Name = "w";
    fmt.Printf("value %q %q %q\n"u8, v.Name, v.Def.Name, v.deep.Name);
    var at = v.of(value.ᏑName);
    at.Value += "x"u8;
    fmt.Printf("address %q %q %q\n"u8, v.Name, v.Def.Name, v.deep.Name);

    var p = Ꮡ(new pointer(Def: Ꮡ(new lib.Def())));
    p.Name = "w";
    fmt.Printf("pointer %q %q %q\n"u8, p.Name, p.Def.Name, p.deep.Name);

    var t = Ꮡ(new twice());
    t.Name = "w";
    fmt.Printf("twice %q %q %q\n"u8, t.Name, t.DefDef.Name, t.deep.Name);

    var m = Ꮡ(new promoted());
    m.Name = "w";
    fmt.Printf("promoted %q %q %q\n"u8, m.Name, m.Mid.Name, m.deeper.Name);

    var e = Ꮡ(new embedded());
    e.Tag = "w";
    fmt.Printf("embedded %q %q %q %q\n"u8, e.Tag, e.In.Tag, e.DefWrap.Tag, e.deeper.Tag);

    var g = Ꮡ(new generic());
    g.Item = "w";
    fmt.Printf("generic %q %q %q\n"u8, g.Item, g.DefGen.Item, g.deep.Item);

    var l = Ꮡ(new local());
    l.Value.Name = "w";
    fmt.Printf("local %q %q %q\n"u8, (~l).Name, l.over.Name, l.deep.Name);

    var f = Ꮡ(new farther());
    f.Name = "w";
    fmt.Printf("farther %q %q %q\n"u8, f.Name, f.Def.Name, f.Far.Name);

    var h = Ꮡ(new through());
    h.Name = "w";
    fmt.Printf("through %q %q %q\n"u8, h.Name, h.mid.Name, h.deeper.Name);

    var a = Ꮡ(new alone());
    a.Name += "w"u8;
    fmt.Printf("alone %q %q\n"u8, a.Name, a.Def.Name);

    var i = Ꮡ(new aloneIn());
    i.In.Tag = "v";
    i.Tag += "w"u8;
    fmt.Printf("aloneIn %q %q\n"u8, i.Tag, i.DefWrap.In.Tag);
}

} // end main_package
