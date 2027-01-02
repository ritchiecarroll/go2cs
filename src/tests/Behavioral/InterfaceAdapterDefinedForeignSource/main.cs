global using List = go.InterfaceAdapterDefinedForeignSource.lib_package.ListInterface;

namespace go;

using fmt = fmt_package;
using lib = InterfaceAdapterDefinedForeignSource.lib_package;
using InterfaceAdapterDefinedForeignSource;

partial class main_package {

partial interface ListAccessor {
    List GetListMeta();
}

partial struct holder {
    internal ж<lib.ListMeta> m;
}

internal static List GetListMeta(this holder h) {
    if (h.m == nil) {
        return default;
    }
    return new lib.ListMetaжListInterface(h.m);
}

internal static lib.Common commonOf(List l) { return lib_ListInterfaceᴠCommon.ᐧFrom(l); }

internal static partial (lib.Common, @string) accessor(any obj) {
    switch (obj.type()) {
    case {} Δt when Δt._<List>(out var t): {
        return (lib_ListInterfaceᴠCommon.ᐧFrom(t), "List");
    }
    case {} Δt when Δt._<ListAccessor>(out var t): {
        var m = t.GetListMeta(); if (m != nil) {
            return (lib_ListInterfaceᴠCommon.ᐧFrom(m), "ListAccessor");
        }
        return (default, "ListAccessor nil");
    }
    default: {
        var t = obj;
        return (default, "none");
    }}
}

internal static partial void main() {
    var m = Ꮡ(new lib.ListMeta(SelfLink: "/self", Continue: "next"));
    var c = commonOf(new lib.ListMetaжListInterface(m));
    fmt.Println("common:", c.GetSelfLink());

    var (l, ok) = c._<List>(ᐧ);
    fmt.Println("back to List:", ok, l.GetContinue());

    List nl = default;
    fmt.Println("nil List converts to nil Common:", commonOf(nl) == nil);

    foreach (var (_, obj) in range(slice<any>([m.OrTypedNil(), new holder(m), new holder(), (nint)42]))) {
        var (cΔ1, how) = accessor(obj);
        if (cΔ1 == nil) {
            fmt.Println(how, "-> nil");
            continue;
        }
        fmt.Println(how, "->", cΔ1.GetSelfLink());
    }
}

} // end main_package
