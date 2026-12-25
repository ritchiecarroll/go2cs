namespace go.PromotedForeignDepth;

partial class lib_package {

partial interface Teller {
    @string Tell();
    nint Count();
}

partial struct Told {
    /*embed*/ public Teller Teller;
    public nint K;
}

partial struct Retold /*Told*/;

// Go method set entry for 'Retold.Count()', which Told promotes from an embedded field; Retold is defined over it.
internal static nint Count⁔(/*this*/ Retold recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Retold, Told>(ref recvᴛ).Teller.Count();

// Go method set entry for 'Retold.Tell()', which Told promotes from an embedded field; Retold is defined over it.
internal static @string Tell⁔(/*this*/ Retold recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Retold, Told>(ref recvᴛ).Teller.Tell();

partial struct Voice {
    public @string Text;
    public nint N;
}

internal static @string Tell⁔(/*this*/ Voice v) { return "tell "u8 + v.Text; }

internal static nint Count⁔(/*this*/ Voice v) { return v.N; }

} // end lib_package
