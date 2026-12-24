global using RawMessage = go.encoding.json_package.RawMessage;

namespace go.ForeignAdapterSameNamePackage;

using gojson = encoding.json_package;
using xml = encoding.xml_package;
using encoding;
using json = encoding.json_package;

partial class json_package {

partial interface Marshaler {
    (slice<byte>, error) MarshalJSON();
}

internal static Marshaler _ᴛ1ʗ = new json_RawMessageжMarshaler(((ж<RawMessage>)nil));

public static partial @string Encode(Marshaler m) {
    var (b, err) = m.MarshalJSON();

    if (err != nil) {
        return "error: "u8 + err.Error();
    }

    return (@string)b;
}

public static Marshaler FromPointer(ж<RawMessage> r) { return new json_RawMessageжMarshaler(r); }

public static Marshaler FromValue(RawMessage r) { return new json_RawMessageᴠMarshaler(r); }

partial struct Text {
    internal @string s;
}

internal static (slice<byte>, error) MarshalJSON⁔(/*this*/ ref Text t) { return (slice<byte>(@"""" + t.s + @""""), default); }

partial struct Upper /*@string*/;

internal static (slice<byte>, error) MarshalJSON⁔(/*this*/ Upper u) { return (slice<byte>(@"""" + ((@string)u) + @"!"""), default); }

public static (Marshaler, Marshaler) Own(@string s) { return (new TextжMarshaler(Ꮡ(new Text(s))), ((Upper)s)); }

public static (gojson.Marshaler, gojson.Marshaler) Standard(@string s) { return (new Textжjson_Marshaler(Ꮡ(new Text(s))), ((Upper)s)); }

partial struct Both {
    internal @string s;
}

internal static (slice<byte>, error) MarshalJSON⁔(/*this*/ ref Both b) { return (slice<byte>(@"""" + b.s + @""""), default); }

internal static error MarshalXML⁔(/*this*/ ref Both b, ж<xml.Encoder> e, xml.StartElement start) {
    return e.EncodeElement(b.s, start);
}

public static gojson.Marshaler BothJSON(@string s) { return new Bothжjson_Marshaler(Ꮡ(new Both(s))); }

public static xml.Marshaler BothXML(@string s) { return new Bothжxml_Marshaler(Ꮡ(new Both(s))); }

} // end json_package
