namespace go;

using fmt = fmt_package;
using lib = PromotedForeignDepth.lib_package;
using PromotedForeignDepth;

partial class main_package {

partial struct GBox<T> {
    /*embed*/ public PromotedForeignDepth.lib_package.BNear BNear;
    internal T v;
}

partial struct GTwice<K, V> {
    /*embed*/ public GNear<V> GNear;
    internal K k;
}

partial struct GLocal<T> {
    /*embed*/ public LX LX;
    /*embed*/ public GNear<T> GNear;
}

partial struct BoxOverGenericBox {
    /*embed*/ public PromotedForeignDepth.lib_package.BFar BFar;
    /*embed*/ public GBox<nint> GBox;
}

partial struct TiedTwice {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public GTwice<@string, nint> GTwice;
}

partial struct GenericOverFar<T> {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public GNear<T> GNear;
}

partial struct GIfaceTied<T> {
    /*embed*/ public PromotedForeignDepth.lib_package.Direct Direct;
    /*embed*/ public PromotedForeignDepth.lib_package.Decoder Decoder;
    internal T v;
}

partial struct GIfaceNearer<T> {
    /*embed*/ public PromotedForeignDepth.lib_package.Near Near;
    /*embed*/ public PromotedForeignDepth.lib_package.Decoder Decoder;
    internal T v;
}

partial struct OverGIfaceTied {
    /*embed*/ public GIfaceTied<nint> GIfaceTied;
}

internal static void inside<T>(T v) {
    ref var g = ref heap<GenericOverFar<T>>(new GenericOverFar<T>(GNear: new GNear<T>(v: v.ΔCopy())), out var Ꮡg);
    var evalᴛ1 = g.GNear.Near.Decode();
    show("inside", g.ΔClone(), evalᴛ1);
    show("&inside", new GenericOverFarжDecoder<T>(Ꮡg), g.GNear.Near.Decode());
}

internal static void generics() {
    show("GNear", new GNear<nint>(), new GNear<nint>().Near.Decode());
    ref var gb = ref heap(new GBox<@string>(), out var Ꮡgb);
    show("&GBox", new GBoxжDecoder<@string>(Ꮡgb), Ꮡgb.Decode());
    var (_, isDecoder) = ((any)gb)._<lib.Decoder>(ᐧ);
    fmt.Println("GBox by value is a Decoder:", isDecoder);
    show("GTwice", new GTwice<@string, nint>(), new GTwice<@string, nint>().GNear.Near.Decode());
    show("GLocal", new GLocal<nint>(), new GLocal<nint>().Decode());
    ref var bg = ref heap(new BoxOverGenericBox(), out var Ꮡbg);
    show("&BoxOverGenericBox", new BoxOverGenericBoxжDecoder(Ꮡbg), Ꮡbg.Decode());
    (_, isDecoder) = ((any)new TiedTwice())._<lib.Decoder>(ᐧ);
    fmt.Println("TiedTwice is a Decoder:", isDecoder);
    show("GenericOverFar", new GenericOverFar<bool>(), new GenericOverFar<bool>().GNear.Near.Decode());
    inside((@string)"s");
    inside(new lib.Near());
    ranked("GIfaceTied", new GIfaceTied<nint>(Decoder: new impl()));
    ranked("&GIfaceTied", Ꮡ(new GIfaceTied<@string>(Decoder: new impl())));
    ranked("OverGIfaceTied", new OverGIfaceTied(new GIfaceTied<nint>(Decoder: new impl())));
    ranked("GIfaceNearer", new GIfaceNearer<nint>(Decoder: new impl()));
    ranked("&GIfaceNearer", Ꮡ(new GIfaceNearer<nint>(Decoder: new impl())));
}

} // end main_package
