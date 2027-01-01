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

partial struct plain {
}

internal static @string Own⁔(/*this*/ plain _) { return "plain's"; }

partial struct cell<T> {
    internal T val;
}

internal static @string Own⁔<T>(/*this*/ cell<T> _) { return "cell's"; }

internal static void Bump⁔<T>(/*this*/ ref cell<T> _Δp0, @string _Δp1) { }

partial struct Cell<T> {
    /*embed*/ internal plain plain;
    internal T val;
}

partial struct OverCell {
    /*embed*/ public Cell<nint> Cell;
}

partial struct OverHidden {
    /*embed*/ internal cell<nint> cell;
}

partial struct OverPointer {
    /*embed*/ internal ж<cell<@string>> cell;
}

partial struct hides {
    /*embed*/ internal cell<nint> cell;
}

partial struct OverDeep {
    /*embed*/ internal hides hides;
}

partial interface getter<T> {
    T Get();
}

partial struct seven {
}

internal static nint Get⁔(/*this*/ seven _) { return 7; }

partial struct OverGetter {
    /*embed*/ internal getter<nint> getter;
}

public static OverGetter NewOverGetter() { return new OverGetter(new seven()); }

partial struct Dial {
    public nint Turns;
}

internal static nint Read⁔(/*this*/ Dial d, nint step) { return d.Turns * step; }

internal static nint Turn⁔(/*this*/ ref Dial d, nint by) {
    d.Turns += by;
    return d.Turns;
}

partial struct Panel {
    /*embed*/ public Dial Dial;
}

partial struct PanelPointer {
    /*embed*/ public ж<Dial> Dial;
}

partial struct HiddenPanel {
    /*embed*/ internal inner inner;
}

partial struct Knob<T> {
    public T Val;
}

internal static T Held⁔<T>(/*this*/ Knob<T> k) { return k.Val.ΔCopy(); }
internal static void Hold⁔<T>(/*this*/ ref Knob<T> k, T v) { assign(ref k.Val, v); }

partial struct CellPanel {
    /*embed*/ public Knob<@string> Knob;
}

partial struct GenericPanel<T> {
    /*embed*/ public Knob<T> Knob;
}

} // end dtpmlib_package
