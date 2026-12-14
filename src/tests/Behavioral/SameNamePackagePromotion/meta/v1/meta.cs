namespace go.SameNamePackagePromotion.meta;

partial class v1_package {

partial struct TypeMeta {
    public @string Kind;
    public @string APIVersion;
}

internal static @string GroupVersionKind⁔(/*this*/ TypeMeta t) { return t.APIVersion + "/"u8 + t.Kind; }
internal static void SetKind⁔(/*this*/ ref TypeMeta t, @string kind) { t.Kind = kind; }

partial struct ObjectMeta {
    public @string Name;
    public @string SelfLink;
    public map<@string, @string> Labels;
}

internal static @string GetName⁔(/*this*/ ref ObjectMeta m) { return m.Name; }
internal static void SetName⁔(/*this*/ ref ObjectMeta m, @string name) { m.Name = name; }
internal static @string GetSelfLink⁔(/*this*/ ref ObjectMeta m) { return m.SelfLink; }
internal static void SetSelfLink⁔(/*this*/ ref ObjectMeta m, @string link) { m.SelfLink = link; }
internal static map<@string, @string> GetLabels⁔(/*this*/ ref ObjectMeta m) { return m.Labels; }
internal static void SetLabels⁔(/*this*/ ref ObjectMeta m, map<@string, @string> l) { m.Labels = l; }

partial struct ListMeta {
    public @string ResourceVersion;
}

internal static @string GetResourceVersion⁔(/*this*/ ref ListMeta m) { return m.ResourceVersion; }
internal static void SetResourceVersion⁔(/*this*/ ref ListMeta m, @string v) { m.ResourceVersion = v; }

partial interface Object {
    @string GetName();
    @string GetSelfLink();
    void SetSelfLink(@string link);
}

} // end v1_package
