namespace go.IfaceMapKeyCrossPackage;

partial class proto_package {

partial struct ICMPType /*num:nint*/;

public static ICMPType TypeEchoReply => 0;
public static ICMPType TypeEcho => 8;

internal static nint Protocol⁔(/*this*/ ICMPType t) { return 1; }

internal static @string String⁔(/*this*/ ICMPType t) {
    switch (t) {
    case var ᴛ when ᴛ == TypeEchoReply: {
        return "echo reply";
    }
    case var ᴛ when ᴛ == TypeEcho: {
        return "echo";
    }}

    return "unknown";
}

} // end proto_package
