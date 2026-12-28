namespace go;

using fmt = fmt_package;
using lib = UnnamedTypesInTypes.lib_package;
using reflect = reflect_package;
using time = time_package;
using UnnamedTypesInTypes;

partial class main_package {

partial struct Pair<K, V> {
    public K Key;
    public V Val;
}

public static @string String<K, V>(this Pair<K, V> p) {
    p = p.ΔClone();

    return fmt.Sprint((p.Key.ΔCopy()).OrTypedNilOf(), "=", (p.Val.ΔCopy()).OrTypedNilOf());
}

partial struct events {
    internal channel<Pair<packages_type, packages_typeᴛ1>> ch;
    internal array<Pair<packages_type, error>> done = new(2);
}

internal static void each<K, V>(map<K, V> m, Action<K, V> f) {
    foreach (var (k, v) in m) {
        f(k, v);
    }
}

internal static (map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, UnnamedTypesInTypes.lib_package.Page_Index> r, error err) named() {
    map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, UnnamedTypesInTypes.lib_package.Page_Index> r = default;
    error err = default;

    r = new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, UnnamedTypesInTypes.lib_package.Page_Index>{[new(7)] = new("seven")};
    return (r, err);
}

internal static UnnamedTypesInTypes.lib_package.Load_type _ᴛ1ʗ = new UnnamedTypesInTypes.lib_package.Load_type();

internal partial struct packages_type /*dyn*/ {
    public nint ID;
}

internal partial struct packages_typeᴛ1 /*dyn*/ {
    public @string Name;
}

internal partial struct packages_typeᴛ2 /*dyn*/ {
    public @string C;
}

internal partial struct packages_local /*dyn*/ {
    public nint N;
}

internal partial struct packages_z /*dyn*/ {
    public packages_local M;
}

internal partial struct packages_typeᴛ3_F /*dyn*/ {
    public nint U;
}

internal partial struct packages_typeᴛ3 /*dyn*/ {
    public map<packages_typeᴛ3_F, Pair<packages_typeᴛ4, slice<UnnamedTypesInTypes.lib_package.Globalᴛ1>>> F;
}

internal static void packages() {
    var (p, l) = lib.Load(new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, UnnamedTypesInTypes.lib_package.Page_Index>{[new(1)] = new("one")});
    fmt.Println(p.Rows, p.Index, l, p.Rows[0].Get().N);
    var (a, b) = p.Two(new UnnamedTypesInTypes.lib_package.Page_Two(5), new UnnamedTypesInTypes.lib_package.Page_Twoᴛ1([new(6)]));
    fmt.Println(a, b, a.P, b.Q);
    p.Index[new UnnamedTypesInTypes.lib_package.Page_Indexᴛ1(2)] = new UnnamedTypesInTypes.lib_package.Page_Index("two");
    each(p.Index, [GoFunc("packages.func1")] (UnnamedTypesInTypes.lib_package.Page_Indexᴛ1 k, UnnamedTypesInTypes.lib_package.Page_Index v) => {
        if (k.A == 2) {
            fmt.Println(k, v);
        }
    });
    fmt.Printf("%T %v\n"u8, lib.Global, lib.Global);
    var t = new lib.Table(new map<UnnamedTypesInTypes.lib_package.Tableᴛ1, lib.Box<UnnamedTypesInTypes.lib_package.Tableᴛ2>>{[new("k")] = new(V: new time_DurationᴠTableᴛ2(time.Second))});
    foreach (var (k, v) in t) {
        fmt.Println(k.K, v.V.String());
    }
    var e = new events(ch: new channel<Pair<packages_type, packages_typeᴛ1>>(1));
    e.ch.ᐸꟷ(new Pair<packages_type, packages_typeᴛ1>(new packages_type(1), new packages_typeᴛ1("x")));
    e.done[1].Key.ID = 4;
    var got = ᐸꟷ(e.ch);
    fmt.Println(got, got.Key == e.done[0].Key, e.done[1].Key);
    var (r, _) = named();
    var evalᴛ1 = reflect.TypeOf(r);
    var evalᴛ2 = reflect.TypeOf(p.Index);
    fmt.Println(r[new UnnamedTypesInTypes.lib_package.Page_Indexᴛ1(7)].B, AreEqual(evalᴛ1, evalᴛ2));
    any x = p.Index;
    var (m, ok) = x._<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, UnnamedTypesInTypes.lib_package.Page_Index>>(ᐧ);
    fmt.Println(ok, len(m));
    switch (x.type()) {
    case {} Δv when Δv._<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, packages_typeᴛ2>>(out var v): {
        fmt.Println("no");
        break;
    }
    case {} Δv when Δv._<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, UnnamedTypesInTypes.lib_package.Page_Index>>(out var v): {
        fmt.Println("yes", len(v));
        break;
    }}
    var z = new map<packages_typeᴛ5, packages_z>{[new(new packages_local(1))] = new(new packages_local(2))};
    fmt.Println(z);
    var w = @new<packages_typeᴛ3>();
    fmt.Printf("%T %v\n"u8, w.OrTypedNil(), (~w).F == nil);
}

partial struct packages_typeᴛ4 /*dyn*/ {
    public nint V;
}

partial struct packages_typeᴛ5 /*dyn*/ {
    public packages_local L;
}

} // end main_package
