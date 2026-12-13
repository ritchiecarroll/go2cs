namespace go.DefinedTypeEntryAliasedImport;

partial class inner_package {

partial struct Counter {
    public nint N;
}

internal static nint Inc⁔(/*this*/ ref Counter c) {
    c.N++;
    return c.N;
}

internal static nint Value⁔(/*this*/ Counter c) { return c.N; }

} // end inner_package
