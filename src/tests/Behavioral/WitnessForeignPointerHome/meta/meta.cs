namespace go.WitnessForeignPointerHome;

partial class meta_package {

partial struct ObjectMeta {
    public @string Name;
    public @string Namespace;
}

internal static @string GetName⁔(/*this*/ ref ObjectMeta m) { return m.Name; }
internal static @string GetNamespace⁔(/*this*/ ref ObjectMeta m) { return m.Namespace; }

internal static void SetNamespace⁔(/*this*/ ref ObjectMeta m, @string ns) { m.Namespace = ns; }

} // end meta_package
