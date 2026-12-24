namespace go.AdapterOfReservedNamePackage.encoders;

partial class builtin_package {

partial struct Encoder {
    public nint Count;
}

internal static @string Encode⁔(/*this*/ ref Encoder e, @string subject) {
    e.Count++;
    return "builtin "u8 + subject;
}

partial struct Plain {
    public @string Name;
}

internal static @string Encode⁔(/*this*/ Plain p, @string subject) { return p.Name + " "u8 + subject; }

partial interface Decoder {
    (@string, error) Decode(@string data);
}

partial struct Text /*@string*/;

internal static (@string, error) Decode⁔(/*this*/ Text t, @string data) { return (((@string)t) + data, default); }

} // end builtin_package
