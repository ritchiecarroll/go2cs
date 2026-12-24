namespace go.AdapterOfReservedNamePackage;

partial class token_package {

partial struct Encoder {
    public @string Last;
}

internal static @string Encode⁔(/*this*/ ref Encoder e, @string subject) {
    e.Last = subject;
    return "token "u8 + subject;
}

} // end token_package
