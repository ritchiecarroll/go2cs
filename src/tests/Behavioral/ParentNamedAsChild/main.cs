namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using above = ParentNamedAsChild.discovery.cachedΔ.memory_package;
using disk = ParentNamedAsChild.discovery.cached.disk_package;
using below = ParentNamedAsChild.discovery.cached.memory_package;
using plain = ParentNamedAsChild.discovery.plain_package;
using boxes = ParentNamedAsChild.discovery.sliceΔ.box_package;
using box = ParentNamedAsChild.discovery.Δslice.box_package;
using ParentNamedAsChild.discovery;
using ParentNamedAsChild.discovery.cached;
using ParentNamedAsChild.discovery.cachedΔ;
using ParentNamedAsChild.discovery.Δslice;

partial class main_package {

partial interface Getter {
    @string Get(@string key);
}

partial struct both {
    /*embed*/ public ж<ParentNamedAsChild.discovery.cachedΔ.memory_package.Store> Store;
    internal below.Store inner;
}

internal static void describe(@string name, any v) {
    switch (v.type()) {
    case ж<above.Store>: {
        fmt.Println(name, "is the store above");
        break;
    }
    case ж<below.Store>: {
        fmt.Println(name, "is the store below");
        break;
    }
    case above.Item: {
        fmt.Println(name, "is an item above");
        break;
    }
    case below.Item: {
        fmt.Println(name, "is an item below");
        break;
    }
    default: {
        fmt.Println(name, "is neither");
        break;
    }}

}

internal static partial void main() {
    var (a, b) = (above.New(), below.New());
    a.Put("k", "above");
    b.Put("k", "below");

    foreach (var (i, g) in range(slice<Getter>([new cachedΔ_memory_StoreжGetter(a), new cached_memory_StoreжGetter(b), new memory_ItemᴠGetter(new above.Item(Key: "k", Value: "v"))]))) {
        fmt.Printf("%d %T %s\n"u8, i, g, g.Get("k"));
    }

    describe("a", a.OrTypedNil());
    describe("b", b.OrTypedNil());
    describe("an item", new above.Item());
    describe("an item", new below.Item());
    describe("a number", (nint)1);

    fmt.Println(AreEqual(reflect.TypeOf(a.OrTypedNil()), reflect.TypeOf(b.OrTypedNil())), reflect.TypeOf(a.OrTypedNil()).String() == reflect.TypeOf(b.OrTypedNil()).String());
    fmt.Println(reflect.TypeOf(a.Value).PkgPath(), reflect.TypeOf(b.Value).PkgPath());

    fmt.Println(above.Below().Get("from above"), len(above.Copy(b)));
    below.Item alias = new below.Item(Key: "x", Value: "y");
    fmt.Println(alias.Key, alias.Value);

    var w = new both(Store: a);
    w.inner.Put("k", "inner");
    fmt.Println(w.Store.Get("k"), w.inner.Get("k"));

    fmt.Println(errors.Is(above.ErrMissing, below.ErrMissing), above.ErrMissing, below.ErrMissing);
    fmt.Println(above.Map([GoFunc("main.func1")] @string (above.Item i) => i.Key, new above.Item(Key: "p"), new above.Item(Key: "q")));
    fmt.Println(disk.Open().Get("k"), plain.Name());

    fmt.Println(boxes.Name(), box.Name());
}

} // end main_package
