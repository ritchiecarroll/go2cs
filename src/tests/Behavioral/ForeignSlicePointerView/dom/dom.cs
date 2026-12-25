namespace go.ForeignSlicePointerView;

partial class dom_package {

partial struct User {
    public @string Name;
    public ж<@string> ID;
}

partial struct Labels /*[]User*/;

partial struct List<T> /*[]T*/;

partial struct Reply {
    public ж<Labels> Labels;
    public Codes Codes;
}

partial struct Codes /*[]nint*/;

internal static void Add⁔(/*this*/ ref Codes c, nint n) { c = append(c, n); }

} // end dom_package
