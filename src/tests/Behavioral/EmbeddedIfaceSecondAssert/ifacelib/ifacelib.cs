namespace go.EmbeddedIfaceSecondAssert;

partial class ifacelib_package {

partial interface Hidden {
    @string tag();
    @string Other();
}

partial interface tagger {
    @string tag();
}

partial struct Impl {
    public @string ID;
}

internal static @string tag⁔(/*this*/ Impl i) { return "tag:"u8 + i.ID; }
internal static @string Other⁔(/*this*/ Impl i) { return "other:"u8 + i.ID; }

public static partial @string Tagged(any v) {
    var (t, ok) = v._<tagger>(ᐧ); if (ok) {
        return "true  "u8 + t.tag();
    }

    return "false";
}

} // end ifacelib_package
