namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = PromotedForeignDepth.lib_package;
using PromotedForeignDepth;

partial class main_package {

partial struct Level1 {
    /*embed*/ public PromotedForeignDepth.lib_package.Meter Meter;
}
partial struct Level2 {
    /*embed*/ public Level1 Level1;
}
partial struct Level3 {
    /*embed*/ public Level2 Level2;
}

partial struct Over1 {
    /*embed*/ public PromotedForeignDepth.lib_package.Held Held;
}
partial struct Over2 {
    /*embed*/ public Over1 Over1;
}

partial struct Pointer1 {
    /*embed*/ public ж<PromotedForeignDepth.lib_package.Meter> Meter;
}
partial struct Pointer2 {
    /*embed*/ public Pointer1 Pointer1;
}
partial struct PointerAbove {
    /*embed*/ public ж<Level2> Level2;
}
partial struct PointerBetween {
    /*embed*/ public PointerAbove PointerAbove;
}

partial struct dial {
    internal @string s;
}

internal static ж<@string> lastDial;

internal static @string Decode(this ж<dial> Ꮡd) {
    lastDial = Ꮡd.Ꮡs;
    return "dial"u8 + lastDial.Value;
}

internal static @string String(this ж<dial> Ꮡd) {
    lastDial = Ꮡd.Ꮡs;
    return "<dial"u8 + lastDial.Value + ">"u8;
}

partial struct Own1 {
    /*embed*/ internal dial dial;
}
partial struct Own2 {
    /*embed*/ public Own1 Own1;
}
partial struct Own3 {
    /*embed*/ public Own2 Own2;
}

partial struct Beside {
    /*embed*/ public Level2 Level2;
    public nint X;
    /*embed*/ public PromotedForeignDepth.lib_package.Mid Mid;
}

internal partial interface method_type /*dyn*/ {
    @string Decode();
}

internal static partial void method(@string name, any v) {
    var (d, ok) = v._<method_type>(ᐧ);
    var t = reflect.TypeOf(v);
    var (_, has) = t.MethodByName("Decode");
    fmt.Print(name, " ", ok, " ", has, " ", t.NumMethod());
    if (ok) {
        fmt.Print(" ", d.Decode());
    }
    if (has) {
        fmt.Print(" ", reflect.ValueOf(v).MethodByName("Decode").Call(default)[0]);
    }
    var (_, prints) = v._<fmt.Stringer>(ᐧ);
    fmt.Print(" ", prints);
    if (prints) {
        fmt.Printf(" %v"u8, v);
    }
    fmt.Println();
}

internal partial interface boxLevels_type /*dyn*/ {
    void Set(@string _);
}

internal static partial void boxLevels() {
    method("Level1", new Level1());
    method("&Level1", Ꮡ(new Level1()));
    method("Level2", new Level2());
    method("&Level2", Ꮡ(new Level2()));
    method("&Level3", Ꮡ(new Level3()));
    method("&Over1", Ꮡ(new Over1()));
    method("&Over2", Ꮡ(new Over2()));
    method("Pointer1", new Pointer1(Ꮡ(new lib.Meter())));
    method("Pointer2", new Pointer2(new Pointer1(Ꮡ(new lib.Meter()))));
    method("&Pointer2", Ꮡ(new Pointer2(new Pointer1(Ꮡ(new lib.Meter())))));
    method("PointerAbove", new PointerAbove(Ꮡ(new Level2())));
    method("&PointerBetween", Ꮡ(new PointerBetween(new PointerAbove(Ꮡ(new Level2())))));
    method("&Own1", Ꮡ(new Own1()));
    method("Own2", new Own2());
    method("&Own2", Ꮡ(new Own2()));
    method("&Own3", Ꮡ(new Own3()));
    method("&Beside", Ꮡ(new Beside()));

    ref var l = ref heap(new Level3(), out var Ꮡl);
    ((any)(Ꮡl))._<boxLevels_type>().Set("/set");
    fmt.Println(Ꮡl.of(Level3.ᏑMeter).Decode(), ((any)(Ꮡl))._<method_type>().Decode());
    reflect.ValueOf(Ꮡl).MethodByName("Set").Call(slice<reflect.Value>([reflect.ValueOf("/reflect")]));
    fmt.Println(Ꮡl.of(Level3.ᏑMeter).Decode(), Ꮡl.of(Level3.ᏑMeter).String());
}

} // end main_package
