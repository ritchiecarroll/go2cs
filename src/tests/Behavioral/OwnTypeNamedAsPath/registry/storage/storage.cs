namespace go.OwnTypeNamedAsPath.registry;

partial class storage_package {

public partial struct registry {
    internal nint limit;
}

public static ж<registry> New(nint limit) { return Ꮡ(new registry(limit: limit)); }

public partial struct repository {
    /*embed*/ internal ж<registry> registry;
    internal @string name;
}

internal static ж<repository> Repository⁔(/*this*/ ж<registry> Ꮡr, @string name) { return Ꮡ(new repository(registry: Ꮡr, name: name)); }

internal static (@string, nint) Describe⁔(/*this*/ ref repository r) { return (r.name, r.limit); }

public partial struct held {
    /*embed*/ internal registry registry;
    internal ж<registry> next;
}

internal static held Hold⁔(/*this*/ ж<registry> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    return new held(registry: r, next: Ꮡr);
}

internal static nint Sum⁔(/*this*/ held h) { return h.limit + h.next.limit; }

partial struct OwnTypeNamedAsPath<T> {
    internal slice<T> items;
}

internal static T Last⁔<T>(/*this*/ ref OwnTypeNamedAsPath<T> o) { return o.items[len(o.items) - 1].ΔCopy(); }

partial struct storage {
    internal @string name;
}

internal static void Rename⁔(/*this*/ ref storage s, @string name) { s.name = name; }

public partial struct page {
    /*embed*/ public ж<OwnTypeNamedAsPath<nint>> OwnTypeNamedAsPath;
    /*embed*/ internal ж<storage> storage;
    /*embed*/ internal registry registry;
}

internal static page Page⁔(/*this*/ ref registry r, nint n) {
    return new page(Ꮡ(new OwnTypeNamedAsPath<nint>(items: [r.limit, n])), Ꮡ(new storage("page")), r);
}

internal static @string Name⁔(/*this*/ page p) { return p.name; }

} // end storage_package
