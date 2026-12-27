namespace go.DynamicInterfaceKeywordMethod;

using fmt = fmt_package;

partial class wide_package {

partial interface Gate {
    @string Title();
    @string @lock();
}

partial struct Door {
    public @string N;
}

internal static @string Title⁔(/*this*/ Door d) { return d.N; }
internal static @string lock⁔(/*this*/ Door d) { return d.N + ".lock"u8; }
internal static void seal⁔(/*this*/ Door d) { fmt.Print(d.N, " sealed "); }
internal static @string More⁔(/*this*/ Door d) { return d.N + " more"u8; }

partial struct Holds {
    /*embed*/ public Gate Gate;
}

partial interface Wide :
    Gate
{
    void seal();
    @string More();
}

partial struct HoldsWide {
    /*embed*/ public Wide Wide;
}

partial struct NamedWide /*HoldsWide*/;

// Go method set entry for 'NamedWide.More()', which HoldsWide promotes from an embedded field; NamedWide is defined over it.
internal static @string More⁔(/*this*/ NamedWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<NamedWide, HoldsWide>(ref recvᴛ).Wide.More();

// Go method set entry for 'NamedWide.Title()', which HoldsWide promotes from an embedded field; NamedWide is defined over it.
internal static @string Title⁔(/*this*/ NamedWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<NamedWide, HoldsWide>(ref recvᴛ).Wide.Title();

// Go method set entry for 'NamedWide.lock()', which HoldsWide promotes from an embedded field; NamedWide is defined over it.
internal static @string lock⁔(/*this*/ NamedWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<NamedWide, HoldsWide>(ref recvᴛ).Wide.@lock();

// Go method set entry for 'NamedWide.seal()', which HoldsWide promotes from an embedded field; NamedWide is defined over it.
internal static void seal⁔(/*this*/ NamedWide recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<NamedWide, HoldsWide>(ref recvᴛ).Wide.seal();

partial interface Locker {
    @string @lock();
}

partial interface Titler {
    @string Title();
}

partial interface Sealer {
    void seal();
}

partial struct HoldsLocker {
    /*embed*/ public Locker Locker;
}

partial struct HoldsTitler {
    /*embed*/ public Titler Titler;
}

partial struct HoldsSealer {
    /*embed*/ public Sealer Sealer;
}

partial struct NamedLocker /*HoldsLocker*/;

// Go method set entry for 'NamedLocker.lock()', which HoldsLocker promotes from an embedded field; NamedLocker is defined over it.
internal static @string lock⁔(/*this*/ NamedLocker recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<NamedLocker, HoldsLocker>(ref recvᴛ).Locker.@lock();

partial struct HoldsMore {
    /*embed*/ public HoldsLocker HoldsLocker;
}

partial struct Unsealed {
    /*embed*/ public Sealer Sealer;
}

internal static void seal⁔(/*this*/ Unsealed _) { }

public static partial @string Use(Gate g) { return g.Title() + " "u8 + g.@lock(); }

public static partial @string UseWide(Wide w) {
    w.seal();
    return Use(w) + " "u8 + w.More();
}

public static partial @string Ask(any v) {
    var (g, ok) = v._<Gate>(ᐧ); if (ok) {
        return "gate "u8 + g.@lock();
    }

    return "none";
}

} // end wide_package
