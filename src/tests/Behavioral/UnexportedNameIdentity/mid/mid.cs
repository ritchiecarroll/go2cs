namespace go.UnexportedNameIdentity;

using lib = go.UnexportedNameIdentity.lib_package;
using go.UnexportedNameIdentity;

partial class mid_package {

partial interface Sealer {
    @string seal();
}

partial interface Sealing :
    lib.Sealed,
    Sealer
{
    new @string seal();
}

partial struct Own {
    /*embed*/ public go.UnexportedNameIdentity.lib_package.Sealed Sealed;
}

internal static @string seal⁔(/*this*/ Own _) { return "mid"; }

partial struct Deep {
    /*embed*/ public Own Own;
}

partial struct Plain {
    /*embed*/ public go.UnexportedNameIdentity.lib_package.Sealed Sealed;
}

public static partial @string Seal(Sealer s) { return s.seal(); }

public static partial @string Ask(any value) {
    var (s, ok) = value._<Sealer>(ᐧ); if (ok) {
        return s.seal();
    }
    return "no";
}

partial struct sealing {
    public @string Tag;
}

internal static @string seal⁔(/*this*/ sealing s) { return "mid "u8 + s.Tag; }

partial struct below {
    /*embed*/ internal sealing sealing;
}
partial struct lower {
    /*embed*/ internal below below;
}
partial struct Both {
    /*embed*/ internal lower lower;
    /*embed*/ public go.UnexportedNameIdentity.lib_package.Wrapped Wrapped;
}
partial struct BothCounter {
    /*embed*/ internal lower lower;
    /*embed*/ public go.UnexportedNameIdentity.lib_package.WrappedCounter<nint> WrappedCounter;
}

public static Both NewBoth(@string tag) { return new Both(new lower(new below(new sealing(tag))), lib.NewWrapped(tag)); }

public static @string Direct() {
    var counter = new BothCounter(lower: new lower(new below(new sealing("counter"))));
    return NewBoth("direct").seal() + ", "u8 + counter.seal();
}

} // end mid_package
