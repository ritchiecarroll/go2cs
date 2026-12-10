global using RawMessage = go.encoding.json_package.RawMessage;

namespace go.ForeignAdapterSameNamePackage;

using gojson = encoding.json_package;
using json = encoding.json_package;

partial class json_package {

partial interface Marshaler {
    (slice<byte>, error) MarshalJSON();
}

internal static Marshaler _ᴛ1ʗ = new gojson.RawMessageжMarshaler(((ж<RawMessage>)nil));

public static @string Encode(Marshaler m) {
    var (b, err) = m.MarshalJSON();

    if (err != nil) {
        return "error: "u8 + err.Error();
    }

    return (@string)b;
}

public static Marshaler FromPointer(ж<RawMessage> r) { return new gojson.RawMessageжMarshaler(r); }

public static Marshaler FromValue(RawMessage r) { return new json_RawMessageᴠMarshaler(r); }

} // end json_package
