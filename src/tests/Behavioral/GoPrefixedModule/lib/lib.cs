namespace go.go.example.org;

partial class lib_package {

partial interface Marshaler {
    @string Mark();
}

partial struct Tag /*@string*/;

internal static @string Mark⁔(/*this*/ Tag t) { return "<"u8 + ((@string)t) + ">"u8; }

} // end lib_package
