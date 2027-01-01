global using aliased = go.main_package.aliasedᴛ1;

namespace go;

using fmt = fmt_package;
using lib = SealedInterfaceThroughEmbed.lib_package;
using mid = SealedInterfaceThroughEmbed.mid_package;
using SealedInterfaceThroughEmbed;

partial class main_package {


partial struct packagedᴛ1 /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
    internal nint size;
}
internal static readonly ж<packagedᴛ1> Ꮡpackaged = new StaticBox<packagedᴛ1>(new packagedᴛ1(new lib.V(Name: "packaged"), 1));
internal static ref packagedᴛ1 packaged => ref ((StaticBox<packagedᴛ1>)Ꮡpackaged).ValueSlot;

partial struct aliasedᴛ1 /*dyn*/ {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.V> V;
    internal @string key;
}

partial struct holdsUnnamed_Field /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}

partial struct holdsUnnamed_List /*dyn*/ {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Counter> Counter;
}

partial struct holdsUnnamed {
    public holdsUnnamed_Field Field;
    public slice<holdsUnnamed_List> List;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string textˢ = "text"u8;

internal partial struct unnamed_value /*dyn*/ {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.V> V;
}

internal partial struct unnamed_valueᴛ1 /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.M M;
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}

internal partial struct unnamed_valueᴛ2 /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.M M;
}

internal partial struct unnamed_valueᴛ3 /*dyn*/ {
    /*embed*/ internal byValue byValue;
}

internal partial struct unnamed_type /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.mid_package.Mid Mid;
}

internal partial struct unnamed_valueᴛ4 /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Counter Counter;
}

internal partial struct unnamed_local /*dyn*/ {
    /*embed*/ internal extra extra;
    internal nint n;
}

internal partial struct unnamed_valueᴛ5 /*dyn*/ {
    internal nint n;
}

internal static void unnamed(lib.V vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    show("struct{ V }", new holdsUnnamed_Field(v));
    show("*struct{ V }", Ꮡ(new holdsUnnamed_Field(v)));
    show("struct{ *V }", new unnamed_value(Ꮡv));
    show("struct{ M; V }", new unnamed_valueᴛ1(V: v));
    show("struct{ M }", new unnamed_valueᴛ2());
    show("struct{ byValue }", new unnamed_valueᴛ3(new byValue(v)));
    show("struct{ mid.Mid }", Ꮡ(new unnamed_type(new mid.Mid(V: v))));

    show("struct{ Counter }", new unnamed_valueᴛ4());
    var counted = Ꮡ(new unnamed_valueᴛ4());
    show("*struct{ Counter }", counted.OrTypedNil());
    fmt.Println((~counted).Count);

    show("packaged", packaged);
    show("*packaged", Ꮡpackaged);
    ref var h = ref heap<holdsUnnamed>(new holdsUnnamed(List: [new(Ꮡ(new lib.Counter(Count: 5)))]), out var Ꮡh);
    h.Field.Name = "field";
    show("field", h.Field);
    show("*field", Ꮡh.ᏑField);
    show("element", h.List[0]);
    fmt.Println(h.List[0].Count);

    ref var local = ref heap<unnamed_local>(new unnamed_local(new extra(v), 1), out var Ꮡlocal);
    show("local", local);
    show("*local", Ꮡlocal);
    show("aliased", new aliased(Ꮡv, "k"));
    show("*aliased", Ꮡ(new aliased(Ꮡv, "k")));
    show("nothing", new unnamed_valueᴛ5(1));
    unnamedOver(textˢ, v);
    unnamedOver(slice<nint>([1]), v);
}

internal partial struct unnamedOver_value<E> /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
    internal E e;
}

internal partial struct unnamedOver_counted<E> /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Counter Counter;
    internal slice<E> e;
}

internal partial struct unnamedOver_valueᴛ1<E> /*dyn*/ {
    internal lib.V v;
    internal E e;
}

internal static void unnamedOver<E>(E e, lib.V v) {
    e = e.ΔCopy();

    show("struct{ V; E }", new unnamedOver_value<E>(v, e.ΔCopy()));
    var counted = Ꮡ(new unnamedOver_counted<E>(e: [e.ΔCopy()]));
    show("*struct{ Counter; []E }", counted.OrTypedNil());
    fmt.Println((~counted).Count);
    show("no embed", new unnamedOver_valueᴛ1<E>(v, e.ΔCopy()));
}

} // end main_package
