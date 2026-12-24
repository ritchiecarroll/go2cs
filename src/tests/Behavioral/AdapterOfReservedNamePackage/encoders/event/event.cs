namespace go.AdapterOfReservedNamePackage.encoders;

partial class event_package {

partial struct Encoder {
}

internal static @string Encode⁔(/*this*/ ref Encoder _, @string subject) { return "event "u8 + subject; }

partial struct Level /*num:nint*/;

internal static @string Encode⁔(/*this*/ Level l, @string subject) { return subject + ((@string)(rune)((rune)'0' + l)); }

} // end event_package
