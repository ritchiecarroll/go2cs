namespace go.ReservedImportNames;

partial class any_package {

partial struct Any {
    public @string URL;
}

internal static @string String⁔(/*this*/ ref Any a) { return "any:"u8 + a.URL; }

} // end any_package
