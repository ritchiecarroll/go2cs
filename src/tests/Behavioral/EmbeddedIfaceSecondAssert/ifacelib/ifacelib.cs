global using Figure = go.EmbeddedIfaceSecondAssert.shapes_package.Shape;
global using Open = go.EmbeddedIfaceSecondAssert.ifacelib_package.hidden;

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

internal static partial @string Text⁔(/*this*/ Failure f) { return "failure: "u8 + f.error.Error(); }

partial interface Registry {
    @string Entry();
}

partial struct Option {
    /*embed*/ public Registry Registry;
}

partial struct Word /*@string*/;

internal static @string Entry⁔(/*this*/ Word w) { return "entry "u8 + ((@string)w); }

public partial struct cause {
    /*embed*/ internal error error;
}

public partial struct hidden /*cause*/;

// Go method set entry for 'hidden.Error()', which cause promotes from an embedded field; hidden is defined over it.
internal static @string Error⁔(/*this*/ hidden recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<hidden, cause>(ref recvᴛ).error.Error();

partial struct Shown /*cause*/;

// Go method set entry for 'Shown.Error()', which cause promotes from an embedded field; Shown is defined over it.
internal static @string Error⁔(/*this*/ Shown recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Shown, cause>(ref recvᴛ).error.Error();

public static (Open, Shown) NewCauses(error err) { return (new Open(new cause(err)), new Shown(new cause(err))); }

} // end ifacelib_package
