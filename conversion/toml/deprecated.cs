global using TextMarshaler = go.encoding_package.TextMarshaler;
global using TextUnmarshaler = go.encoding_package.TextUnmarshaler;

namespace go.github.com.BurntSushi;

using encoding = encoding_package;
using io = io_package;
using reflect = reflect_package;

partial class toml_package {

public static partial (MetaData, error) DecodeReader(io.Reader r, any v) { return NewDecoder(r).Decode(v); }

public static error PrimitiveDecode(Primitive primValue, any v) {
    ref var md = ref heap<MetaData>(new MetaData(decoded: new map<@string, EmptyStruct>()), out var Ꮡmd);
    return Ꮡmd.unify(primValue.undecoded, rvalue(v));
}

} // end toml_package
