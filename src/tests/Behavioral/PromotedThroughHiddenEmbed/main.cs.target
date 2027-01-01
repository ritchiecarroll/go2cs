namespace go;

using fmt = fmt_package;
using codec = PromotedThroughHiddenEmbed.codec_package;
using PromotedThroughHiddenEmbed;

partial class main_package {

internal static partial error decodeMsgPack(@string s, any obj) {
    var err = (~codec.NewDecoderString(s)).Decode(obj); if (err != nil) {
        return err;
    }
    return default;
}

internal static partial error encodeMsgPack(ж<@string> @out, any v) {
    return (~codec.NewEncoder(@out)).Encode(v);
}

internal static partial nint forms(@string s) {
    var d = codec.NewDecoderString(s);
    ref var x = ref heap(new @string(), out var Ꮡx);
    (~d).MustDecode(Ꮡx);
    var value = d.Value;
    var f = builtin.nonnilEmbed(value, "decoderI").NumBytesRead;
    return f() + len(x);
}

internal static partial (@string, error) methodValues(@string s) {
    var d = codec.NewDecoderString(s);
    var decode = builtin.nonnilEmbed(d.Value, "decoderI").Decode;
    ref var x = ref heap(new @string(), out var Ꮡx);
    var err = decode(Ꮡx); if (err != nil) {
        return ("", err);
    }
    var evalᴛ1 = apply(builtin.nonnilEmbed(d.Value, "decoderI").Decode, (nint)1);
    return (x, evalᴛ1);
}

internal static partial error apply(Func<any, error> f, any v) { return f(v); }

internal static partial (@string, nint, error) methodValuesTwoHops(@string s) {
    var h = codec.NewHandle(s);
    var decode = builtin.nonnilEmbed(h.Value, "decHolder", "decoderI").Decode;
    ref var x = ref heap(new @string(), out var Ꮡx);
    ref var y = ref heap(new @string(), out var Ꮡy);
    {
        var err = decode(Ꮡx); if (err != nil) {
            return ("", 0, err);
        }
    }
    var value = h.Value;
    var count = builtin.nonnilEmbed(value, "decHolder", "decoderI").NumBytesRead;
    {
        var err = (~h).Decode(Ꮡy); if (err != nil) {
            return ("", 0, err);
        }
    }
    decoder asDecoder = new codec_Handleжdecoder(h);
    ref var z = ref heap(new @string(), out var Ꮡz);
    {
        var err = asDecoder.Decode(Ꮡz); if (err != nil) {
            return ("", 0, err);
        }
    }
    var evalᴛ1 = count();
    var evalᴛ2 = apply(builtin.nonnilEmbed(h.Value, "decHolder", "decoderI").Decode, (nint)1);
    return (x + y + z, evalᴛ1, evalᴛ2);
}

partial interface decoder {
    error Decode(any v);
}

internal static partial (@string, @string, error, error) asInterface(@string s) {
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
    var (ᴛ3, ᴛ4, ᴛ5) = methodValuesTwoHops("sf");
    fmt.Println(ᴛ3, ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7, ᴛ8, ᴛ9) = asInterface("if");
    fmt.Println(ᴛ6, ᴛ7, ᴛ8, ᴛ9);
    deferredCalls();
    aliasedCalls();
    expressions();
}

} // end main_package
