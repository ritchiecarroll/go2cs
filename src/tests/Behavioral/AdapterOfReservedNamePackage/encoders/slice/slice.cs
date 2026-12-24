namespace go.AdapterOfReservedNamePackage.encoders;

partial class slice_package {

partial struct Encoder /*[]@string*/;

internal static @string Encode⁔(/*this*/ ref Encoder e, @string subject) {
    e = append(e, subject);
    return "slice "u8 + subject;
}

public delegate @string Func(@string _);

internal static partial @string Encode⁔(/*this*/ Func f, @string subject) { return f(subject); }

} // end slice_package
