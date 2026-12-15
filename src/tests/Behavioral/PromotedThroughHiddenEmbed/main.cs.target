namespace go;

using fmt = fmt_package;
using codec = PromotedThroughHiddenEmbed.codec_package;
using PromotedThroughHiddenEmbed;

partial class main_package {

internal static error decodeMsgPack(@string s, any obj) {
    var err = (~codec.NewDecoderString(s)).Decode(obj); if (err != nil) {
        return err;
    }
    return default;
}

internal static error encodeMsgPack(ж<@string> @out, any v) {
    return (~codec.NewEncoder(@out)).Encode(v);
}

internal static nint forms(@string s) {
    var d = codec.NewDecoderString(s);
    ref var x = ref heap(new @string(), out var Ꮡx);
    (~d).MustDecode(Ꮡx);
    var value = d.Value;
    
    var valueʗ1 = value;
    var f = valueʗ1.NumBytesRead;
    return f() + len(x);
}

internal static (@string, error) methodValues(@string s) {
    var d = codec.NewDecoderString(s);
    var decode = d.Value.Decode;
    ref var x = ref heap(new @string(), out var Ꮡx);
    var err = decode(Ꮡx); if (err != nil) {
        return ("", err);
    }
    var evalᴛ1 = apply(d.Value.Decode, (nint)1);
    return (x, evalᴛ1);
}

internal static error apply(Func<any, error> f, any v) { return f(v); }

partial interface decoder {
    error Decode(any v);
}

internal static (@string, @string, error, error) asInterface(@string s) {
    var p = codec.NewDecoderString(s);
    decoder byPointer = new codec_Decoderжdecoder(p);
    decoder byValue = new codec_Decoderᴠdecoder(p.Value);
    ref var x = ref heap(new @string(), out var Ꮡx);
    ref var y = ref heap(new @string(), out var Ꮡy);
    var errPointer = byPointer.Decode(Ꮡx);
    var errValue = byValue.Decode(Ꮡy);
    return (x, y, errPointer, errValue);
}

internal static void main() {
    ref var s = ref heap(new @string(), out var Ꮡs);
    fmt.Println(decodeMsgPack("hello", Ꮡs), s);
    fmt.Println(decodeMsgPack("hello", (nint)42));
    ref var @out = ref heap(new @string(), out var Ꮡout);
    fmt.Println(encodeMsgPack(Ꮡout, (nint)17), @out);
    fmt.Println(forms("abc"));
    fmt.Println(codec.NewDecoderString("").Bytes());
    var (ᴛ1, ᴛ2) = methodValues("mv");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4, ᴛ5, ᴛ6) = asInterface("if");
    fmt.Println(ᴛ3, ᴛ4, ᴛ5, ᴛ6);
}

} // end main_package
