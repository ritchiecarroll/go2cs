namespace go.go;

using errors = errors_package;
using fmt = fmt_package;

partial class dtpmlib_package {

partial struct inner {
    internal nint n;
}

internal static void Bump⁔(/*this*/ ref inner @in, @string s) {
    @in.n++;
    fmt.Println("Bump", s, @in.n);
}

internal static nint Count⁔(/*this*/ inner @in) { return @in.n; }

internal static @string Name⁔(/*this*/ ref inner @in) { return "inner.Name"; }

partial struct Outer {
    /*embed*/ internal inner inner;
    public @string Tag;
}

internal static @string Own⁔(/*this*/ ref Outer o) { return "Outer.Own"; }

partial struct D /*Outer*/;

// Go method set entry for 'D.Bump()', which Outer promotes from an embedded field; D is defined over it.
internal static void Bump⁔(/*this*/ ref D recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<D, Outer>(ref recvᴛ).inner.Bump(s);

// Go method set entry for 'D.Count()', which Outer promotes from an embedded field; D is defined over it.
internal static nint Count⁔(/*this*/ D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, Outer>(ref recvᴛ).inner.Count();

internal static void BumpTwice⁔(/*this*/ ref D d, @string s) {
    d.inner.Bump(s);
    d.inner.Bump(s);
}

internal static @string Name⁔(/*this*/ ref D d) { return "D.Name"; }

partial interface hidden {
    @string Hid();
}

partial struct secret /*@string*/;

internal static @string Hid⁔(/*this*/ secret s) { return "hidden "u8 + ((@string)s); }

internal static @string Label⁔(/*this*/ secret s) { return "label "u8 + ((@string)s); }

partial struct Holder {
    /*embed*/ internal hidden hidden;
}

public static Holder NewHolder(@string s) { return new Holder((secret)s); }

partial struct Failure {
    /*embed*/ internal error error;
}

public static Failure NewFailure(@string s) { return new Failure(errors.New(s)); }

partial struct middle {
    /*embed*/ internal hidden hidden;
}

partial struct Wrapped {
    /*embed*/ internal middle middle;
}

public static Wrapped NewWrapped(@string s) { return new Wrapped(new middle((secret)s)); }

partial interface Labeler {
    @string Label();
}

partial struct shown {
    /*embed*/ public Labeler Labeler;
}

partial struct Shown {
    /*embed*/ internal shown shown;
}

public static Shown NewShown(@string s) { return new Shown(new shown((secret)s)); }

} // end dtpmlib_package
