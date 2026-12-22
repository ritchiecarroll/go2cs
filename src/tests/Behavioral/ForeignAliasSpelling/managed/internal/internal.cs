namespace go.ForeignAliasSpelling.managed;

partial class internal_package {

partial interface Converter {
    @string Convert(@string s);
}

partial struct Manager {
    public Converter Conv;
    public nint Calls;
}

internal static partial @string Apply⁔(/*this*/ ref Manager m, @string s) {
    m.Calls++;
    return m.Conv.Convert(s);
}

} // end internal_package
