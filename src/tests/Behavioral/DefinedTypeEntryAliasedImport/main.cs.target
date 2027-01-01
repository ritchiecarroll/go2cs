namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using inner = DefinedTypeEntryAliasedImport.inner_package;
using DefinedTypeEntryAliasedImport;
using meta = DefinedTypeEntryAliasedImport.meta_package;

partial class main_package {

partial interface versioned {
    @string GetResourceVersion();
    void SetResourceVersion(@string _);
}

partial interface counted {
    nint Inc();
    nint Value();
}

internal static partial void main() {
    ref var l = ref heap<List>(new List(new meta.List(Items: ["a", "b"])), out var Ꮡl);
    l.Counter = Ꮡ(new inner.Counter());

    versioned v = new Listжversioned(Ꮡl);
    v.SetResourceVersion("42");
    fmt.Println(v.GetResourceVersion(), l.Describe(), len(l.Items));

    Ꮡl.of(List.ᏑTypeMeta).SetKind("PodList");
    fmt.Println(l.GetKind(), Ꮡl.of(List.ᏑListMeta).Bump(), Ꮡl.of(List.ᏑListMeta).Bump());

    counted c = new Listжcounted(Ꮡl);
    c.Inc();
    c.Inc();
    fmt.Println(c.Value(), l.N);

    var t = reflect.TypeOf(Ꮡl);
    for (nint i = 0; i < t.NumMethod(); i++) {
        fmt.Println(t.Method(i).Name);
    }
}

} // end main_package
