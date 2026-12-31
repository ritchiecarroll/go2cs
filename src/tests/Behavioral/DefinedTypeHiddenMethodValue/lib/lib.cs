namespace go.DefinedTypeHiddenMethodValue;

using ꓸꓸꓸnint = variadic<nint>;

partial class lib_package {

partial interface decoderI {
    @string Decode();
    nint Add(nint n, params ꓸꓸꓸnint moreʗp);
}
partial struct impl {
    internal @string n;
}

internal static @string Decode⁔(/*this*/ impl i) { return "impl "u8 + i.n; }
internal static nint Add⁔(/*this*/ impl i, nint n, params ꓸꓸꓸnint moreʗp) {
    var more = moreʗp.sslice();

    foreach (var (_, m) in range(more)) {
        n += m;
    }
    return n;
}

partial struct holder {
    /*embed*/ internal decoderI decoderI;
}

partial struct Handle {
    /*embed*/ internal holder holder;
}

public static Handle NewHandle(@string n) { return new Handle(new holder(new impl(n))); }

partial struct LH /*Handle*/;

// Go method set entry for 'LH.Add()', which Handle promotes from an embedded field; LH is defined over it.
internal static nint Add⁔(/*this*/ LH recvᴛ, nint n, params ꓸꓸꓸnint moreʗp) => global::System.Runtime.CompilerServices.Unsafe.As<LH, Handle>(ref recvᴛ).holder.decoderI.Add(n, moreʗp);

// Go method set entry for 'LH.Decode()', which Handle promotes from an embedded field; LH is defined over it.
internal static @string Decode⁔(/*this*/ LH recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<LH, Handle>(ref recvᴛ).holder.decoderI.Decode();

public static LH NewLH(@string n) { return (LH)NewHandle(n); }

partial struct Direct {
    /*embed*/ internal decoderI decoderI;
}

public static Direct NewDirect(@string n) { return new Direct(new impl(n)); }

} // end lib_package
