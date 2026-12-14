namespace go.ForeignAdapterNameCollision;

using kinds = go.ForeignAdapterNameCollision.kinds_package;
using meta = go.ForeignAdapterNameCollision.meta_package;
using go.ForeignAdapterNameCollision;

partial class objs_package {

partial struct Item {
    internal @string kind, name;
}

internal static @string Kind⁔(/*this*/ ref Item i) { return i.kind; }

internal static @string Name⁔(/*this*/ ref Item i) { return i.name; }

public static ж<Item> New(@string kind, @string name) { return Ꮡ(new Item(kind: kind, name: name)); }

public static kinds.Object AsKinds(ж<Item> i) { return new Itemжkinds_Object(i); }

public static meta.Object AsMeta(ж<Item> i) { return new Itemжmeta_Object(i); }

partial struct Solo {
    internal @string kind;
}

internal static @string Kind⁔(/*this*/ ref Solo s) { return s.kind; }

public static ж<Solo> NewSolo(@string kind) { return Ꮡ(new Solo(kind: kind)); }

public static kinds.Object SoloAsKinds(ж<Solo> s) { return new SoloжObject(s); }

} // end objs_package
