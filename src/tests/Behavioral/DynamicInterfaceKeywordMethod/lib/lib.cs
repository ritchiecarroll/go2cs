namespace go.DynamicInterfaceKeywordMethod;

partial class lib_package {

partial interface Gate {
    @string Name();
    @string @lock();
}

partial interface Mark {
    @string @base();
}

partial struct Door {
    public @string N;
}

internal static @string Name⁔(/*this*/ Door d) { return d.N; }
internal static @string lock⁔(/*this*/ Door d) { return d.N + ".lock"u8; }

partial struct Knob {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Knob k) { return k.N; }

internal static @string lock⁔(/*this*/ ref Knob k) {
    k.N += "+"u8;
    return k.N + ".lock"u8;
}

partial struct Tag {
    public nint N;
}

internal static @string base⁔(/*this*/ Tag t) { return (@string)(rune)('a' + t.N); }

partial struct Holds {
    /*embed*/ public Gate Gate;
}

partial struct HoldsPointer {
    /*embed*/ public ж<Holds> Holds;
}

partial struct Named /*Holds*/;

// Go method set entry for 'Named.Name()', which Holds promotes from an embedded field; Named is defined over it.
internal static @string Name⁔(/*this*/ Named recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Named, Holds>(ref recvᴛ).Gate.Name();

// Go method set entry for 'Named.lock()', which Holds promotes from an embedded field; Named is defined over it.
internal static @string lock⁔(/*this*/ Named recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Named, Holds>(ref recvᴛ).Gate.@lock();

partial struct Both {
    /*embed*/ public Gate Gate;
    /*embed*/ public Mark Mark;
}

public static partial @string Use(Gate g) { return g.Name() + " "u8 + g.@lock(); }

public static partial @string Ask(any v) {
    @string s = "";

    if (v._<Gate>(out var g)) {
        s += "gate "u8 + g.@lock();
    }

    if (v._<Mark>(out var m)) {
        s += " mark "u8 + m.@base();
    }

    return s;
}

} // end lib_package
