namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Inner {
    public nint N;
}

partial struct Box<T> {
    public T V;
}

partial struct Two<K, V> {
    public K ΔK;
    public V ΔV;
}

partial struct D13 {
    /*embed*/ public ж<Box<D13ᴛ1>> Box;
}

partial struct D14 {
    public Box<D13ᴛ1> F;
}


partial struct D15 {
    public map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> F;
}

partial struct D16 /*map[global::go.UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m]*/;

partial struct D17 {
    /*embed*/ public Two<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> Two;
}

internal static partial void f18(map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> m) { show(m); }

internal static partial void f19(Box<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1> m) { show(m); }

internal partial struct f20_m /*dyn*/ {
    /*embed*/ public Box<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1> Box;
}

internal static f20_m /*m*/ f20() {
    f20_m m = new(nil);

    return m;
}

internal static map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> g21;


partial struct g22ᴛ1 /*dyn*/ {
    /*embed*/ public ж<Box<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1>> Box;
}
internal static g22ᴛ1 g22 = new(nil);

partial interface I23 {
    void M(map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> _);
}

internal static partial void show(any v) {
    var t = reflect.TypeOf(v);
    if (t != nil && t.Kind() == reflect.Struct && t.Field(0).Anonymous) {
        t = t.Field(0).Type;
    }
    fmt.Printf("%v %+v\n"u8, t, v);
}

internal partial struct shapes_v /*dyn*/ {
    /*embed*/ public ж<Box<D13ᴛ1>> Box;
}

internal partial struct shapes_vᴛ1 /*dyn*/ {
    /*embed*/ public Box<D13ᴛ1> Box;
}

internal partial struct shapes_vᴛ2 /*dyn*/ {
    public Box<D13ᴛ1> F;
}

internal partial struct shapes_vᴛ3 /*dyn*/ {
    public slice<ж<Box<D13ᴛ1>>> F;
}

internal partial struct shapes_vᴛ4 /*dyn*/ {
    public Two<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> F;
}

internal partial struct shapes_vᴛ5 /*dyn*/ {
    public Inner I;
}

internal partial struct shapes_vᴛ6 /*dyn*/ {
    /*embed*/ public ж<Box<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>>> Box;
}

internal partial struct shapes_vᴛ7 /*dyn*/ {
    /*embed*/ public ж<Box<Box<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1>>> Box;
}

internal partial struct shapes_vᴛ8 /*dyn*/ {
    public Action<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>> F;
}

internal partial struct shapes_vᴛ9 /*dyn*/ {
    /*embed*/ public ж<Box<reflect_package.packIfaceValueIntoEmptyIface_type>> Box;
}

internal static void shapes() {
    show(new shapes_v());
    show(new shapes_vᴛ1());
    show(new shapes_vᴛ2());
    show(new shapes_vᴛ3());
    show(new shapes_vᴛ4());
    show(new map<D13ᴛ1, shapes_vᴛ5>{});
    show(new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>{});
    show(new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, ж<members_m>>{});
    show(slice<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>>([]));
    {
        map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> m = default;
        show(m);
    }
    {
        shapes_v m = new(nil);
        show(m);
    }
    {
        var m = new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>();
        show(m);
    }
    show(new D13());
    show(new D14());
    show(new D15());
    show(new D16(new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>{}));
    show(new D17());
    f18(default);
    f19(new Box<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1>());
    show(f20());
    show(g21);
    show(g22);
    {
        I23 i = default;
        show(i);
    }
    show(@new<shapes_v>().Value);
    show(@new<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>>());
    show(new shapes_vᴛ6());
    show(new shapes_vᴛ7());
    show(new shapes_vᴛ8());
    show(new shapes_vᴛ9());
    show(new map<reflect_package.packIfaceValueIntoEmptyIface_type, members_m>{});
}

public partial struct D13ᴛ1 /*dyn*/ {
    /*embed*/ public Inner Inner;
}

} // end main_package
