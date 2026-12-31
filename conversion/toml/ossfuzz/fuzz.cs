namespace go.github.com.BurntSushi.toml;

using bytes = bytes_package;
using fmt = fmt_package;
using toml = go.github.com.BurntSushi.toml_package;
using go.github.com.BurntSushi;
using io = io_package;

partial class ossfuzz_package {

public static nint FuzzToml(slice<byte> data) {
    if (len(data) >= 2048) {
        return 0;
    }

    ref var v = ref heap<any>(out var Ꮡv);
    var (_, err) = toml.Decode((@string)data, Ꮡv);
    if (err != nil) {
        return 0;
    }

    var buf = @new<bytes.Buffer>();
    err = toml.NewEncoder(new bytes_BufferжWriter(buf)).Encode(v);
    if (err != nil) {
        throw panic(fmt.Sprintf("failed to encode decoded document: %s"u8, err));
    }

    ref var v2 = ref heap<any>(out var Ꮡv2);
    (_, err) = toml.Decode(buf.String(), Ꮡv2);
    if (err != nil) {
        throw panic(fmt.Sprintf("failed round trip: %s"u8, err));
    }

    return 1;
}

} // end ossfuzz_package
