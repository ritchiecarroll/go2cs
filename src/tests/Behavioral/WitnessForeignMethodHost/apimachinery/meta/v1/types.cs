global using Labels = go.map<go.@string, go.@string>;

namespace go.WitnessForeignMethodHost.apimachinery.meta;

partial class v1_package {

partial struct ObjectMeta {
    public @string Name;
    public @string Namespace;
}

internal static @string GetName⁔(/*this*/ ref ObjectMeta m) { return m.Name; }
internal static @string GetNamespace⁔(/*this*/ ref ObjectMeta m) { return m.Namespace; }

} // end v1_package
