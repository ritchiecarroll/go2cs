global using Alias = nint;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Set<T> {
    internal slice<T> vals;
}

internal partial struct mk_type /*dyn*/ {
    public any V;
}

internal static any mk() { return new mk_type((nint)1); }
internal partial struct mk2_type /*dyn*/ {
    public any V;
}

internal static any mk2() { return new mk2_type((nint)1); }

internal static bool has<T>(any v) {
    var (_, ok) = v._<T>(ᐧ);
    return ok;
}

internal partial struct kind_type /*dyn*/ {
    public any A;
}

internal partial interface kind_typeᴛ1 /*dyn*/ {
    void M(any _);
}

internal static @string kind(any v) {
    switch (v.type()) {
    case slice<kind_type> vΔ1: {
        return fmt.Sprint("slice ", len(vΔ1));
    }
    case map<@string, kind_type> vΔ1: {
        return fmt.Sprint("map ", vΔ1["k"].A);
    }
    case ж<kind_type> vΔ1: {
        return fmt.Sprint("pointer ", (~vΔ1).A);
    }
    case slice<kind_typeᴛ1> vΔ1: {
        return "interfaces";
    }}
    return "other";
}

partial interface mover {
    void M(any _);
}

partial struct impl {
}

internal static void M(this impl _, any v) { fmt.Println("M", v); }

internal partial struct main_type /*dyn*/ {
    public uint8 B;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public int32 R;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    public nint N;
}

internal partial struct main_typeᴛ3 /*dyn*/ {
    public Action<any> F;
}

internal partial struct main_typeᴛ4 /*dyn*/ {
    public slice<any> C;
}

internal partial interface main_typeᴛ5 /*dyn*/ :
    mover
{
}

internal partial struct main_v /*dyn*/ {
    public any B;
}

internal partial struct main_typeᴛ6 /*dyn*/ {
    /*embed*/ internal byte @byte;
}

internal partial struct main_vᴛ1 /*dyn*/ {
    /*embed*/ internal uint8 uint8;
}

internal static partial void main() {
    fmt.Println(AreEqual(mk(), mk2()), has<mk2_type>(mk()), has<mk2_type>(mk2()));
    var m = new map<any, nint>{[new mk2_type((nint)2)] = 1};
    fmt.Println(m[new mk2_type((nint)2)]);

    fmt.Println(kind(slice<kind_type>([new((nint)1), new((nint)2)])), kind(new map<@string, kind_type>{["k"] = new((@string)"v")}), kind(Ꮡ(new kind_type((nint)3))));
    fmt.Println(kind(slice<kind_typeᴛ1>([new impl()])));

    fmt.Println(has<slice<main_type>>(slice<main_type>([])), has<slice<main_typeᴛ1>>(slice<main_typeᴛ1>([])), has<slice<main_typeᴛ2>>(slice<main_typeᴛ2>([])));
    fmt.Println(has<slice<main_typeᴛ3>>(slice<main_typeᴛ3>([])), has<channel<main_typeᴛ4>>(new channel<main_typeᴛ4>(0)));
    fmt.Println(has<Set<mk2_type>>(new Set<mk2_type>()), has<Set<kind_typeᴛ1>>(new Set<kind_typeᴛ1>()));
    fmt.Println(AreEqual(reflect.TypeOf(slice<kind_type>([])), reflect.TypeOf(slice<kind_type>([]))));
    fmt.Println(has<slice<main_typeᴛ5>>(slice<main_typeᴛ5>([])), has<slice<main_typeᴛ5>>(slice<mover>([])));

    fmt.Println(has<slice<kind_type>>(slice<main_v>([])), has<slice<main_typeᴛ6>>(slice<main_vᴛ1>([])));

    slice<kind_type> s = default;
    s = append(s, new kind_type((nint)4));
    var x = slice<kind_type>([new((nint)5)]);
    s = appendꓸꓸꓸ(s, x);
    s = x;
    kind_typeᴛ1 i = new impl();
    kind_typeᴛ1 j = i;
    j.M(s[0].A);
}

} // end main_package
