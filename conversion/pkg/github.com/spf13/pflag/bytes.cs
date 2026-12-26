// Converted from Go source: "bytes.go" in module github.com/spf13/pflag@v1.0.9.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

using base64 = go.encoding.base64_package;
using hex = go.encoding.hex_package;
using fmt = fmt_package;
using strings = strings_package;
using go.encoding;

partial class pflag_package {

partial struct bytesHexValue /*[]byte*/;

internal static @string String⁔(/*this*/ bytesHexValue bytesHex) {
    return fmt.Sprintf("%X"u8, (slice<byte>)bytesHex);
}

internal static error Set⁔(/*this*/ ref bytesHexValue bytesHex, @string value) {
    var (bin, err) = hex.DecodeString(strings.TrimSpace(value));

    if (err != nil) {
        return err;
    }

    bytesHex = bin;

    return default;
}

internal static @string Type⁔(/*this*/ ref bytesHexValue _) {
    return "bytesHex";
}

internal static ж<bytesHexValue> newBytesHexValue(slice<byte> val, ж<slice<byte>> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = val;
    return Ꮡp.Reinterpret<slice<byte>, bytesHexValue>();
}

internal static (any, error) bytesHexConv(@string sval) {
    var (bin, err) = hex.DecodeString(sval);

    if (err == nil) {
        return (bin, default);
    }

    return (default, fmt.Errorf("invalid string being converted to Bytes: %s %s"u8, sval, err));
}

internal static (slice<byte>, error) GetBytesHex⁔(/*this*/ ж<FlagSet> Ꮡf, @string name) {
    var (val, err) = Ꮡf.getFlagType(name, "bytesHex", bytesHexConv);

    if (err != nil) {
        return (slice<byte>([]), err);
    }

    return (val._<slice<byte>>(), default);
}

internal static partial void BytesHexVar⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<byte>> p, @string name, slice<byte> value, @string usage) {
    Ꮡf.VarP(new bytesHexValueжValue(newBytesHexValue(value, p)), name, "", usage);
}

internal static partial void BytesHexVarP⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<byte>> p, @string name, @string shorthand, slice<byte> value, @string usage) {
    Ꮡf.VarP(new bytesHexValueжValue(newBytesHexValue(value, p)), name, shorthand, usage);
}

public static partial void BytesHexVar(ж<slice<byte>> p, @string name, slice<byte> value, @string usage) {
    var evalᴛ1 = newBytesHexValue(value, p);
    CommandLine.VarP(new bytesHexValueжValue(evalᴛ1), name, "", usage);
}

public static partial void BytesHexVarP(ж<slice<byte>> p, @string name, @string shorthand, slice<byte> value, @string usage) {
    var evalᴛ1 = newBytesHexValue(value, p);
    CommandLine.VarP(new bytesHexValueжValue(evalᴛ1), name, shorthand, usage);
}

internal static ж<slice<byte>> BytesHex⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, slice<byte> value, @string usage) {
    var p = @new<slice<byte>>();
    Ꮡf.BytesHexVarP(p, name, "", value, usage);
    return p;
}

internal static ж<slice<byte>> BytesHexP⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<byte> value, @string usage) {
    var p = @new<slice<byte>>();
    Ꮡf.BytesHexVarP(p, name, shorthand, value, usage);
    return p;
}

public static ж<slice<byte>> BytesHex(@string name, slice<byte> value, @string usage) {
    return CommandLine.BytesHexP(name, "", value, usage);
}

public static ж<slice<byte>> BytesHexP(@string name, @string shorthand, slice<byte> value, @string usage) {
    return CommandLine.BytesHexP(name, shorthand, value, usage);
}

partial struct bytesBase64Value /*[]byte*/;

internal static @string String⁔(/*this*/ bytesBase64Value bytesBase64) {
    return base64.StdEncoding.EncodeToString((slice<byte>)bytesBase64);
}

internal static error Set⁔(/*this*/ ref bytesBase64Value bytesBase64, @string value) {
    var evalᴛ1 = strings.TrimSpace(value);
    var (bin, err) = base64.StdEncoding.DecodeString(evalᴛ1);

    if (err != nil) {
        return err;
    }

    bytesBase64 = bin;

    return default;
}

internal static @string Type⁔(/*this*/ ref bytesBase64Value _) {
    return "bytesBase64";
}

internal static ж<bytesBase64Value> newBytesBase64Value(slice<byte> val, ж<slice<byte>> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = val;
    return Ꮡp.Reinterpret<slice<byte>, bytesBase64Value>();
}

internal static (any, error) bytesBase64ValueConv(@string sval) {
    var (bin, err) = base64.StdEncoding.DecodeString(sval);
    if (err == nil) {
        return (bin, default);
    }

    return (default, fmt.Errorf("invalid string being converted to Bytes: %s %s"u8, sval, err));
}

internal static (slice<byte>, error) GetBytesBase64⁔(/*this*/ ж<FlagSet> Ꮡf, @string name) {
    var (val, err) = Ꮡf.getFlagType(name, "bytesBase64", bytesBase64ValueConv);

    if (err != nil) {
        return (slice<byte>([]), err);
    }

    return (val._<slice<byte>>(), default);
}

internal static partial void BytesBase64Var⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<byte>> p, @string name, slice<byte> value, @string usage) {
    Ꮡf.VarP(new bytesBase64ValueжValue(newBytesBase64Value(value, p)), name, "", usage);
}

internal static partial void BytesBase64VarP⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<byte>> p, @string name, @string shorthand, slice<byte> value, @string usage) {
    Ꮡf.VarP(new bytesBase64ValueжValue(newBytesBase64Value(value, p)), name, shorthand, usage);
}

public static partial void BytesBase64Var(ж<slice<byte>> p, @string name, slice<byte> value, @string usage) {
    var evalᴛ1 = newBytesBase64Value(value, p);
    CommandLine.VarP(new bytesBase64ValueжValue(evalᴛ1), name, "", usage);
}

public static partial void BytesBase64VarP(ж<slice<byte>> p, @string name, @string shorthand, slice<byte> value, @string usage) {
    var evalᴛ1 = newBytesBase64Value(value, p);
    CommandLine.VarP(new bytesBase64ValueжValue(evalᴛ1), name, shorthand, usage);
}

internal static ж<slice<byte>> BytesBase64⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, slice<byte> value, @string usage) {
    var p = @new<slice<byte>>();
    Ꮡf.BytesBase64VarP(p, name, "", value, usage);
    return p;
}

internal static ж<slice<byte>> BytesBase64P⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<byte> value, @string usage) {
    var p = @new<slice<byte>>();
    Ꮡf.BytesBase64VarP(p, name, shorthand, value, usage);
    return p;
}

public static ж<slice<byte>> BytesBase64(@string name, slice<byte> value, @string usage) {
    return CommandLine.BytesBase64P(name, "", value, usage);
}

public static ж<slice<byte>> BytesBase64P(@string name, @string shorthand, slice<byte> value, @string usage) {
    return CommandLine.BytesBase64P(name, shorthand, value, usage);
}

} // end pflag_package
