namespace go.ExportedFieldTypeArgUnexported;

partial class lib_package {

partial struct Box<T> {
    internal slice<T> items;
    public @string Tag;
}

internal static void Put⁔<T>(/*this*/ ref Box<T> b, T v) { b.items = append(b.items, v.ΔCopy()); }
internal static nint Len⁔<T>(/*this*/ Box<T> b) { return len(b.items); }
internal static T At⁔<T>(/*this*/ Box<T> b, nint i) { return b.items[i].ΔCopy(); }

} // end lib_package
