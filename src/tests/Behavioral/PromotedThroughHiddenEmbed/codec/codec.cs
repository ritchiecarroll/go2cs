namespace go.PromotedThroughHiddenEmbed;

using fmt = fmt_package;

partial class codec_package {

partial interface decoderI {
    error Decode(any v);
    void MustDecode(any v);
    nint NumBytesRead();
    bool isBytes();
}

partial interface encoderI {
    error Encode(any v);
    void MustEncode(any v);
}

partial struct Decoder {
    /*embed*/ internal decoderI decoderI;
}

partial struct Encoder {
    /*embed*/ internal encoderI encoderI;
}

partial struct decImpl {
    internal @string src;
}

internal static error Decode⁔(/*this*/ ref decImpl d, any v) {
    var (p, ok) = v._<ж<@string>>(ᐧ); if (ok) {
        p.Value = d.src;
        return default;
    }
    return fmt.Errorf("cannot decode into %T"u8, v);
}

internal static void MustDecode⁔(/*this*/ ref decImpl d, any v) {
    var err = d.Decode(v); if (err != nil) {
        throw panic(err);
    }
}

internal static nint NumBytesRead⁔(/*this*/ ref decImpl d) { return len(d.src); }
internal static bool isBytes⁔(/*this*/ ref decImpl d) { return false; }

partial struct encImpl {
    internal ж<@string> @out;
}

internal static error Encode⁔(/*this*/ ref encImpl e, any v) {
    var evalᴛ1 = fmt.Sprint(v);
    e.@out.Value = evalᴛ1;
    return default;
}

internal static void MustEncode⁔(/*this*/ ref encImpl e, any v) { _ = e.Encode(v); }

partial struct Handle {
    /*embed*/ internal decHolder decHolder;
}

partial struct decHolder {
    /*embed*/ internal decoderI decoderI;
}

public static ж<Decoder> NewDecoderString(@string s) { return Ꮡ(new Decoder(new decImplжdecoderI(Ꮡ(new decImpl(src: s))))); }

public static ж<Handle> NewHandle(@string s) { return Ꮡ(new Handle(new decHolder(new decImplжdecoderI(Ꮡ(new decImpl(src: s)))))); }

public static ж<Encoder> NewEncoder(ж<@string> @out) { return Ꮡ(new Encoder(new encImplжencoderI(Ꮡ(new encImpl(@out: @out))))); }

internal static partial bool Bytes⁔(/*this*/ ref Decoder d) { return d.decoderI.isBytes(); }

} // end codec_package
