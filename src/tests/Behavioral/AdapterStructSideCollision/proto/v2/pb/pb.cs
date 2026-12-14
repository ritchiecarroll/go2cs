namespace go.AdapterStructSideCollision.proto.v2;

using fmt = fmt_package;

partial class pb_package {

partial struct Identity {
    public isIdentity_IdentityOneof IdentityOneof;
}

public partial interface isIdentity_IdentityOneof {
    void isIdentity_IdentityOneof();
}

partial struct Identity_Uid {
    public @string Uid;
}

internal static void isIdentity_IdentityOneof⁔(/*this*/ ref Identity_Uid _) { }

internal static @string Describe⁔(/*this*/ ref Identity x) {
    var (u, ok) = x.IdentityOneof._<ж<Identity_Uid>>(ᐧ); if (ok) {
        return "v2 uid "u8 + u.Uid;
    }

    return "v2 none";
}

partial struct Kind /*num:uint8*/;

internal static @string Show⁔(/*this*/ Kind k) { return fmt.Sprintf("v2 kind %d"u8, (uint8)k); }

} // end pb_package
