namespace go;

using fmt = fmt_package;
using lib = ForeignDefinedEmbedNames.lib_package;
using lib3 = ForeignDefinedEmbedNames.lib3_package;
using ForeignDefinedEmbedNames;

partial class main_package {

partial interface namer {
    @string Name();
}
partial interface tagger {
    @string Kind();
    @string Tag();
}
partial struct says {
}

internal static @string Name(this says _) { return "Name()"; }
internal static @string Kind(this says _) { return "Kind()"; }
internal static @string Tag(this says _) { return "Tag()"; }

partial struct hInner {
    public @string Name;
}
partial struct hMid {
    /*embed*/ internal hInner hInner;
}
partial struct hDef /*hMid*/;
partial struct hPlain {
    public @string Name;
}
partial struct hOver /*hPlain*/;
partial struct hGen<T> {
    public T Name;
}
partial struct hInst /*hGen<nint>*/;
partial struct h1 {
    /*embed*/ internal hDef hDef;
}
partial struct h2 {
    /*embed*/ internal ж<hOver> hOver;
}
partial struct h3 {
    /*embed*/ internal hInst hInst;
}
partial struct h4 {
    /*embed*/ public ForeignDefinedEmbedNames.lib_package.Def Def;
}
partial struct h5 {
    /*embed*/ public ж<ForeignDefinedEmbedNames.lib3_package.AD10> AD10;
}
partial struct h6 /*h4*/;

partial struct w1 {
    /*embed*/ internal h1 h1;
    /*embed*/ internal namer namer;
}
partial struct w2 {
    /*embed*/ internal h2 h2;
    /*embed*/ internal namer namer;
}
partial struct w3 {
    /*embed*/ internal ж<h3> h3;
    /*embed*/ internal namer namer;
}
partial struct w4 {
    /*embed*/ internal h4 h4;
    /*embed*/ internal namer namer;
}
partial struct w5 {
    /*embed*/ internal h5 h5;
    /*embed*/ internal tagger tagger;
}
partial struct w6 {
    /*embed*/ internal h6 h6;
    /*embed*/ internal namer namer;
}

internal static partial void hidden() {
    var s = new says();
    var a = new w1(new h1(new hDef(new hMid(new hInner("field")))), s);
    var d = new w4(new h4(lib.NewDef("field")), s);
    foreach (var (_, v) in range(slice<namer>([a, new w2(new h2(Ꮡ(new hOver(new hPlain("field")))), s), new w3(Ꮡ(new h3(new hInst(new hGen<nint>(3)))), s), d, new w6(new h6(new h4(lib.NewDef("field"))), s)]))) {
        fmt.Print(v.Name(), " ");
    }
    var e = new w5(new h5(Ꮡ(new lib3.AD10())), s);
    tagger t = e;
    fmt.Println(t.Kind(), t.Tag(), e.tagger.Kind(), a.namer.Name(), a.h1.Name, d.h4.Name);
}

} // end main_package
