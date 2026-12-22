namespace go.SameNameInterfaceEmbed;

partial class wire_package {

partial interface Conn {
    nint Handle();
}

partial struct Fixed /*num:nint*/;

internal static nint Handle⁔(/*this*/ Fixed f) { return (nint)f; }

} // end wire_package
