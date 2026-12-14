namespace go.DefinedTypeEntryAliasedImport;

using inner = go.DefinedTypeEntryAliasedImport.inner_package;
using go.DefinedTypeEntryAliasedImport;

partial class meta_package {

partial struct TypeMeta {
    public @string Kind;
}

internal static @string GetKind⁔(/*this*/ TypeMeta t) { return t.Kind; }

internal static void SetKind⁔(/*this*/ ref TypeMeta t, @string kind) { t.Kind = kind; }

partial struct ListMeta {
    public @string ResourceVersion;
    internal nint bumps;
}

internal static @string GetResourceVersion⁔(/*this*/ ref ListMeta m) { return m.ResourceVersion; }

internal static void SetResourceVersion⁔(/*this*/ ref ListMeta m, @string version) { m.ResourceVersion = version; }

internal static @string Describe⁔(/*this*/ ListMeta m) { return "rv="u8 + m.ResourceVersion; }

internal static nint Bump⁔(/*this*/ ж<ListMeta> Ꮡm) {
    var p = Ꮡm.Ꮡbumps;
    p.Value++;
    return p.Value;
}

partial struct List {
    /*embed*/ public TypeMeta TypeMeta;
    /*embed*/ public ListMeta ListMeta;
    /*embed*/ public ж<go.DefinedTypeEntryAliasedImport.inner_package.Counter> Counter;
    public slice<@string> Items;
}

} // end meta_package
