namespace go;

using fmt = fmt_package;
using Δbuiltin = AdapterOfReservedNamePackage.encoders.builtin_package;
using @event = AdapterOfReservedNamePackage.encoders.event_package;
using Δslice = AdapterOfReservedNamePackage.encoders.slice_package;
using tokens = AdapterOfReservedNamePackage.token_package;
using AdapterOfReservedNamePackage.encoders;
using Δtoken = AdapterOfReservedNamePackage.token_package;

partial class main_package {

partial interface Encoder {
    @string Encode(@string subject);
}

partial struct token {
    internal nint kind;
}

partial struct parser {
    internal token current;
}

internal static token token⁔(/*this*/ ref parser p) { return p.current; }

partial struct decoder {
    /*embed*/ public AdapterOfReservedNamePackage.encoders.builtin_package.Decoder Decoder;
}

internal static partial void main() {
    var (pointer, list, last) = (Ꮡ(new Δbuiltin.Encoder()), Ꮡ(new Δslice.Encoder(new @string[]{}.slice())), Ꮡ(new tokens.Encoder()));
    var encoders = new Encoder[]{new builtin_EncoderжEncoder(pointer), new builtin_PlainᴠEncoder(new Δbuiltin.Plain(Name: "plain")), new slice_EncoderжEncoder(list), new slice_FuncᴠEncoder(new Δslice.Func([GoFunc("main.func1")] (@string s) => "func "u8 + s)), new event_EncoderжEncoder(Ꮡ(new @event.Encoder())), new event_LevelᴠEncoder(((@event.Level)4)), new token_EncoderжEncoder(last)
    }.slice();

    foreach (var (_, encoderΔ1) in range(encoders)) {
        fmt.Printf("%T %s\n"u8, encoderΔ1, encoderΔ1.Encode("x"));
    }

    fmt.Println(pointer.Count, list.ValueSlot, last.Last);

    any value = pointer.OrTypedNil();
    var (encoder, ok) = value._<Encoder>(ᐧ);
    fmt.Println(ok, encoder.Encode("y"), AreEqual(encoder, encoders[0]), pointer.Count);

    var d = new decoder(new builtin_TextᴠDecoder(((Δbuiltin.Text)(@string)"t:")));
    var (ᴛ1, ᴛ2) = d.Decoder.Decode("data");
    fmt.Println(ᴛ1, ᴛ2);

    Δbuiltin.Decoder decode = d;
    var (ᴛ3, ᴛ4) = decode.Decode("more");
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println((Ꮡ(new parser(new token(7)))).token().kind);
}

} // end main_package
