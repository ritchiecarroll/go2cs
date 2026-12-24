namespace go.NearerNamespaceRoot;

partial class meta_package {

partial interface Object {
    @string GetName();
}

partial struct Meta {
    public @string Name;
}

internal static @string GetName⁔(/*this*/ ref Meta m) { return m.Name; }

partial struct GroupVersion {
    public @string Group, Version;
}

internal static @string Bump⁔(/*this*/ ref GroupVersion gv) {
    gv.Version += "+"u8;
    return gv.Group + "/"u8 + gv.Version;
}

} // end meta_package
