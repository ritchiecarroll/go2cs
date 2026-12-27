namespace go.NamedInterfaceField;

partial class base_package {

partial struct Pos /*num:nint*/;

internal static nint Position⁔(/*this*/ Pos p) { return (nint)p; }

partial struct Place {
    public nint At;
}

internal static nint Position⁔(/*this*/ ref Place p) { return p.At; }

} // end base_package
