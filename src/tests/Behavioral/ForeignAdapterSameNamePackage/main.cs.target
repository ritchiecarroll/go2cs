namespace go;

using gojson = encoding.json_package;
using fmt = fmt_package;
using json = ForeignAdapterSameNamePackage.json_package;
using ForeignAdapterSameNamePackage;
using encoding;

partial class main_package {

internal static partial void main() {
    ref var r = ref heap<jsonꓸRawMessage>((jsonꓸRawMessage)slice<byte>((@string)@"{""a"":1}"u8), out var Ꮡr);
    var empty = (jsonꓸRawMessage)default;

    fmt.Println(json.Encode(json.FromPointer(Ꮡr)));
    fmt.Println(json.Encode(json.FromValue(r)));
    fmt.Println(json.Encode(json.FromValue(empty)));

    json.Marshaler byValue = new json_RawMessageᴠMarshaler(r);
    json.Marshaler byPointer = new json_RawMessageжMarshaler(Ꮡr);

    fmt.Println(json.Encode(byValue));
    fmt.Println(json.Encode(byPointer));

    gojson.Marshaler std = r;
    var (b, _) = std.MarshalJSON();
    fmt.Println((@string)b);
}

} // end main_package
