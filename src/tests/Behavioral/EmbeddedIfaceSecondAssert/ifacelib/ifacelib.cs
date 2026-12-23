global using Figure = go.EmbeddedIfaceSecondAssert.shapes_package.Shape;

namespace go.EmbeddedIfaceSecondAssert;

using shapes = go.EmbeddedIfaceSecondAssert.shapes_package;
using go.EmbeddedIfaceSecondAssert;

partial class ifacelib_package {

partial interface Hidden {
    @string tag();
    @string Other();
}

partial interface Pair {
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

partial struct Failure {
    /*embed*/ internal error error;
}

public static Failure NewFailure(error err) { return new Failure(err); }

internal static @string Text⁔(/*this*/ Failure f) { return "failure: "u8 + f.error.Error(); }

partial interface Registry {
    @string Entry();
}

partial struct Option {
    /*embed*/ public Registry Registry;
}

partial struct Word /*@string*/;

internal static @string Entry⁔(/*this*/ Word w) { return "entry "u8 + ((@string)w); }

} // end ifacelib_package
