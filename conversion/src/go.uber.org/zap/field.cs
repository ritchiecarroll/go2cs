// Copyright (c) 2016 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

global using Field = go.go.uber.org.zap.zapcore_package.Field;

namespace go.go.uber.org;

using fmt = fmt_package;
using math = math_package;
using time = time_package;
using stacktrace = global::go.go.uber.org.zap.@internal.stacktrace_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;
using ꓸꓸꓸField = variadic<Field>;

partial class zap_package {

internal static time.Time _minTimeInt64;
internal static void initᴛ_minTimeInt64() { _minTimeInt64 = time.Unix(0, math.MinInt64); }
internal static time.Time _maxTimeInt64;
internal static void initᴛ_maxTimeInt64() { _maxTimeInt64 = time.Unix(0, math.MaxInt64); }

public static Field Skip() {
    return new Field(Type: zapcore.SkipType);
}

internal static Field nilField(@string key) { return Reflect(key, default); }

public static Field Binary(@string key, slice<byte> val) {
    return new Field(Key: key, Type: zapcore.BinaryType, Interface: val);
}

public static Field Bool(@string key, bool val) {
    int64 ival = default;
    if (val) {
        ival = 1;
    }
    return new Field(Key: key, Type: zapcore.BoolType, Integer: ival);
}

public static Field Boolp(@string key, ж<bool> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Bool(key, val);
}

public static Field ByteString(@string key, slice<byte> val) {
    return new Field(Key: key, Type: zapcore.ByteStringType, Interface: val);
}

public static Field Complex128(@string key, complex128 val) {
    return new Field(Key: key, Type: zapcore.Complex128Type, Interface: val);
}

public static Field Complex128p(@string key, ж<complex128> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Complex128(key, val);
}

public static Field Complex64(@string key, complex64 val) {
    return new Field(Key: key, Type: zapcore.Complex64Type, Interface: val);
}

public static Field Complex64p(@string key, ж<complex64> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Complex64(key, val);
}

public static Field Float64(@string key, float64 val) {
    return new Field(Key: key, Type: zapcore.Float64Type, Integer: (int64)math.Float64bits(val));
}

public static Field Float64p(@string key, ж<float64> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Float64(key, val);
}

public static Field Float32(@string key, float32 val) {
    return new Field(Key: key, Type: zapcore.Float32Type, Integer: (int64)math.Float32bits(val));
}

public static Field Float32p(@string key, ж<float32> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Float32(key, val);
}

public static Field Int(@string key, nint val) {
    return Int64(key, (int64)val);
}

public static Field Intp(@string key, ж<nint> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Int(key, val);
}

public static Field Int64(@string key, int64 val) {
    return new Field(Key: key, Type: zapcore.Int64Type, Integer: val);
}

public static Field Int64p(@string key, ж<int64> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Int64(key, val);
}

public static Field Int32(@string key, int32 val) {
    return new Field(Key: key, Type: zapcore.Int32Type, Integer: (int64)val);
}

public static Field Int32p(@string key, ж<int32> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Int32(key, val);
}

public static Field Int16(@string key, int16 val) {
    return new Field(Key: key, Type: zapcore.Int16Type, Integer: (int64)val);
}

public static Field Int16p(@string key, ж<int16> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Int16(key, val);
}

public static Field Int8(@string key, int8 val) {
    return new Field(Key: key, Type: zapcore.Int8Type, Integer: (int64)val);
}

public static Field Int8p(@string key, ж<int8> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Int8(key, val);
}

public static Field String(@string key, @string val) {
    return new Field(Key: key, Type: zapcore.StringType, String: val);
}

public static Field Stringp(@string key, ж<@string> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return String(key, val);
}

public static Field Uint(@string key, nuint val) {
    return Uint64(key, (uint64)val);
}

public static Field Uintp(@string key, ж<nuint> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Uint(key, val);
}

public static Field Uint64(@string key, uint64 val) {
    return new Field(Key: key, Type: zapcore.Uint64Type, Integer: (int64)val);
}

public static Field Uint64p(@string key, ж<uint64> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Uint64(key, val);
}

public static Field Uint32(@string key, uint32 val) {
    return new Field(Key: key, Type: zapcore.Uint32Type, Integer: (int64)val);
}

public static Field Uint32p(@string key, ж<uint32> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Uint32(key, val);
}

public static Field Uint16(@string key, uint16 val) {
    return new Field(Key: key, Type: zapcore.Uint16Type, Integer: (int64)val);
}

public static Field Uint16p(@string key, ж<uint16> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Uint16(key, val);
}

public static Field Uint8(@string key, uint8 val) {
    return new Field(Key: key, Type: zapcore.Uint8Type, Integer: (int64)val);
}

public static Field Uint8p(@string key, ж<uint8> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Uint8(key, val);
}

public static Field Uintptr(@string key, uintptr val) {
    return new Field(Key: key, Type: zapcore.UintptrType, Integer: (int64)val);
}

public static Field Uintptrp(@string key, ж<uintptr> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Uintptr(key, val);
}

public static Field Reflect(@string key, any val) {
    return new Field(Key: key, Type: zapcore.ReflectType, Interface: val);
}

public static Field Namespace(@string key) {
    return new Field(Key: key, Type: zapcore.NamespaceType);
}

public static Field Stringer(@string key, fmt.Stringer val) {
    return new Field(Key: key, Type: zapcore.StringerType, Interface: val);
}

public static Field Time(@string key, time.Time val) {
    if (val.Before(_minTimeInt64) || val.After(_maxTimeInt64)) {
        return new Field(Key: key, Type: zapcore.TimeFullType, Interface: val);
    }
    return new Field(Key: key, Type: zapcore.TimeType, Integer: val.UnixNano(), Interface: val.Location().OrTypedNil());
}

public static Field Timep(@string key, ж<time.Time> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Time(key, val);
}

public static partial Field Stack(@string key) {
    return StackSkip(key, 1);
}

public static partial Field StackSkip(@string key, nint skip) {
    return String(key, stacktrace.Take(skip + 1));
}

public static Field Duration(@string key, time.Duration val) {
    return new Field(Key: key, Type: zapcore.DurationType, Integer: (int64)val);
}

public static Field Durationp(@string key, ж<time.Duration> Ꮡval) {
    ref var val = ref Ꮡval.DerefOrNull();

    if (Ꮡval == nil) {
        return nilField(key);
    }
    return Duration(key, val);
}

public static Field Object(@string key, zapcore.ObjectMarshaler val) {
    if (val == nil) {
        return nilField(key);
    }
    return new Field(Key: key, Type: zapcore.ObjectMarshalerType, Interface: val);
}

public static Field Inline(zapcore.ObjectMarshaler val) {
    return new zapcore.Field(
        Type: zapcore.InlineMarshalerType,
        Interface: val
    );
}

public static Field Dict(@string key, params ꓸꓸꓸField valʗp) {
    var val = valʗp.slice();

    return dictField(key, val);
}

internal static Field dictField(@string key, slice<Field> val) {
    return Object(key, (dictObject)val);
}

partial struct dictObject /*[]Field*/;

internal static error MarshalLogObject⁔(/*this*/ dictObject d, zapcore.ObjectEncoder enc) {
    foreach (var (_, f) in range<Field>(d)) {
        f.AddTo(enc);
    }
    return default;
}

public static zapcore.ObjectMarshaler DictObject(params ꓸꓸꓸField valʗp) {
    var val = valʗp.slice();

    return ((dictObject)val);
}

internal delegate Field anyFieldC<T>(@string _Δp0, T _Δp1);

internal static partial Field Any⁔<T>(/*this*/ anyFieldC<T> f, @string key, any val) {
    var (v, _) = val._<T>(ᐧ);
    return f(key, v);
}

internal partial interface Any_c /*dyn*/ {
    Field Any(@string _Δp0, any _Δp1);
}

public static Field Any(@string key, any value) {
    Any_c c = default;

    switch (value.type()) {
    case {} ᴛ0 when ᴛ0._<zapcore.ObjectMarshaler>(out var _): {
        c = new anyFieldCᴠAny_c<zapcore.ObjectMarshaler>(new anyFieldC<zapcore.ObjectMarshaler>(Object));
        break;
    }
    case {} ᴛ0 when ᴛ0._<zapcore.ArrayMarshaler>(out var _): {
        c = new anyFieldCᴠAny_c<zapcore.ArrayMarshaler>(new anyFieldC<zapcore.ArrayMarshaler>(Array));
        break;
    }
    case slice<Field>: {
        c = new anyFieldCᴠAny_c<slice<Field>>(new anyFieldC<slice<Field>>(dictField));
        break;
    }
    case bool: {
        c = new anyFieldCᴠAny_c<bool>(new anyFieldC<bool>(Bool));
        break;
    }
    case ж<bool>: {
        c = new anyFieldCᴠAny_c<ж<bool>>(new anyFieldC<ж<bool>>(Boolp));
        break;
    }
    case slice<bool>: {
        c = new anyFieldCᴠAny_c<slice<bool>>(new anyFieldC<slice<bool>>(Bools));
        break;
    }
    case complex128: {
        c = new anyFieldCᴠAny_c<complex128>(new anyFieldC<complex128>(Complex128));
        break;
    }
    case ж<complex128>: {
        c = new anyFieldCᴠAny_c<ж<complex128>>(new anyFieldC<ж<complex128>>(Complex128p));
        break;
    }
    case slice<complex128>: {
        c = new anyFieldCᴠAny_c<slice<complex128>>(new anyFieldC<slice<complex128>>(Complex128s));
        break;
    }
    case complex64: {
        c = new anyFieldCᴠAny_c<complex64>(new anyFieldC<complex64>(Complex64));
        break;
    }
    case ж<complex64>: {
        c = new anyFieldCᴠAny_c<ж<complex64>>(new anyFieldC<ж<complex64>>(Complex64p));
        break;
    }
    case slice<complex64>: {
        c = new anyFieldCᴠAny_c<slice<complex64>>(new anyFieldC<slice<complex64>>(Complex64s));
        break;
    }
    case float64: {
        c = new anyFieldCᴠAny_c<float64>(new anyFieldC<float64>(Float64));
        break;
    }
    case ж<float64>: {
        c = new anyFieldCᴠAny_c<ж<float64>>(new anyFieldC<ж<float64>>(Float64p));
        break;
    }
    case slice<float64>: {
        c = new anyFieldCᴠAny_c<slice<float64>>(new anyFieldC<slice<float64>>(Float64s));
        break;
    }
    case float32: {
        c = new anyFieldCᴠAny_c<float32>(new anyFieldC<float32>(Float32));
        break;
    }
    case ж<float32>: {
        c = new anyFieldCᴠAny_c<ж<float32>>(new anyFieldC<ж<float32>>(Float32p));
        break;
    }
    case slice<float32>: {
        c = new anyFieldCᴠAny_c<slice<float32>>(new anyFieldC<slice<float32>>(Float32s));
        break;
    }
    case nint: {
        c = new anyFieldCᴠAny_c<nint>(new anyFieldC<nint>(Int));
        break;
    }
    case ж<nint>: {
        c = new anyFieldCᴠAny_c<ж<nint>>(new anyFieldC<ж<nint>>(Intp));
        break;
    }
    case slice<nint>: {
        c = new anyFieldCᴠAny_c<slice<nint>>(new anyFieldC<slice<nint>>(Ints));
        break;
    }
    case int64: {
        c = new anyFieldCᴠAny_c<int64>(new anyFieldC<int64>(Int64));
        break;
    }
    case ж<int64>: {
        c = new anyFieldCᴠAny_c<ж<int64>>(new anyFieldC<ж<int64>>(Int64p));
        break;
    }
    case slice<int64>: {
        c = new anyFieldCᴠAny_c<slice<int64>>(new anyFieldC<slice<int64>>(Int64s));
        break;
    }
    case int32: {
        c = new anyFieldCᴠAny_c<int32>(new anyFieldC<int32>(Int32));
        break;
    }
    case ж<int32>: {
        c = new anyFieldCᴠAny_c<ж<int32>>(new anyFieldC<ж<int32>>(Int32p));
        break;
    }
    case slice<int32>: {
        c = new anyFieldCᴠAny_c<slice<int32>>(new anyFieldC<slice<int32>>(Int32s));
        break;
    }
    case int16: {
        c = new anyFieldCᴠAny_c<int16>(new anyFieldC<int16>(Int16));
        break;
    }
    case ж<int16>: {
        c = new anyFieldCᴠAny_c<ж<int16>>(new anyFieldC<ж<int16>>(Int16p));
        break;
    }
    case slice<int16>: {
        c = new anyFieldCᴠAny_c<slice<int16>>(new anyFieldC<slice<int16>>(Int16s));
        break;
    }
    case int8: {
        c = new anyFieldCᴠAny_c<int8>(new anyFieldC<int8>(Int8));
        break;
    }
    case ж<int8>: {
        c = new anyFieldCᴠAny_c<ж<int8>>(new anyFieldC<ж<int8>>(Int8p));
        break;
    }
    case slice<int8>: {
        c = new anyFieldCᴠAny_c<slice<int8>>(new anyFieldC<slice<int8>>(Int8s));
        break;
    }
    case @string: {
        c = new anyFieldCᴠAny_c<@string>(new anyFieldC<@string>(String));
        break;
    }
    case ж<@string>: {
        c = new anyFieldCᴠAny_c<ж<@string>>(new anyFieldC<ж<@string>>(Stringp));
        break;
    }
    case slice<@string>: {
        c = new anyFieldCᴠAny_c<slice<@string>>(new anyFieldC<slice<@string>>(Strings));
        break;
    }
    case nuint: {
        c = new anyFieldCᴠAny_c<nuint>(new anyFieldC<nuint>(Uint));
        break;
    }
    case ж<nuint>: {
        c = new anyFieldCᴠAny_c<ж<nuint>>(new anyFieldC<ж<nuint>>(Uintp));
        break;
    }
    case slice<nuint>: {
        c = new anyFieldCᴠAny_c<slice<nuint>>(new anyFieldC<slice<nuint>>(Uints));
        break;
    }
    case uint64: {
        c = new anyFieldCᴠAny_c<uint64>(new anyFieldC<uint64>(Uint64));
        break;
    }
    case ж<uint64>: {
        c = new anyFieldCᴠAny_c<ж<uint64>>(new anyFieldC<ж<uint64>>(Uint64p));
        break;
    }
    case slice<uint64>: {
        c = new anyFieldCᴠAny_c<slice<uint64>>(new anyFieldC<slice<uint64>>(Uint64s));
        break;
    }
    case uint32: {
        c = new anyFieldCᴠAny_c<uint32>(new anyFieldC<uint32>(Uint32));
        break;
    }
    case ж<uint32>: {
        c = new anyFieldCᴠAny_c<ж<uint32>>(new anyFieldC<ж<uint32>>(Uint32p));
        break;
    }
    case slice<uint32>: {
        c = new anyFieldCᴠAny_c<slice<uint32>>(new anyFieldC<slice<uint32>>(Uint32s));
        break;
    }
    case uint16: {
        c = new anyFieldCᴠAny_c<uint16>(new anyFieldC<uint16>(Uint16));
        break;
    }
    case ж<uint16>: {
        c = new anyFieldCᴠAny_c<ж<uint16>>(new anyFieldC<ж<uint16>>(Uint16p));
        break;
    }
    case slice<uint16>: {
        c = new anyFieldCᴠAny_c<slice<uint16>>(new anyFieldC<slice<uint16>>(Uint16s));
        break;
    }
    case uint8: {
        c = new anyFieldCᴠAny_c<uint8>(new anyFieldC<uint8>(Uint8));
        break;
    }
    case ж<uint8>: {
        c = new anyFieldCᴠAny_c<ж<uint8>>(new anyFieldC<ж<uint8>>(Uint8p));
        break;
    }
    case slice<byte>: {
        c = new anyFieldCᴠAny_c<slice<byte>>(new anyFieldC<slice<byte>>(Binary));
        break;
    }
    case uintptr: {
        c = new anyFieldCᴠAny_c<uintptr>(new anyFieldC<uintptr>(Uintptr));
        break;
    }
    case ж<uintptr>: {
        c = new anyFieldCᴠAny_c<ж<uintptr>>(new anyFieldC<ж<uintptr>>(Uintptrp));
        break;
    }
    case slice<uintptr>: {
        c = new anyFieldCᴠAny_c<slice<uintptr>>(new anyFieldC<slice<uintptr>>(Uintptrs));
        break;
    }
    case time.Time: {
        c = new anyFieldCᴠAny_c<time.Time>(new anyFieldC<time.Time>(Time));
        break;
    }
    case ж<time.Time>: {
        c = new anyFieldCᴠAny_c<ж<time.Time>>(new anyFieldC<ж<time.Time>>(Timep));
        break;
    }
    case slice<time.Time>: {
        c = new anyFieldCᴠAny_c<slice<time.Time>>(new anyFieldC<slice<time.Time>>(Times));
        break;
    }
    case time.Duration: {
        c = new anyFieldCᴠAny_c<time.Duration>(new anyFieldC<time.Duration>(Duration));
        break;
    }
    case ж<time.Duration>: {
        c = new anyFieldCᴠAny_c<ж<time.Duration>>(new anyFieldC<ж<time.Duration>>(Durationp));
        break;
    }
    case slice<time.Duration>: {
        c = new anyFieldCᴠAny_c<slice<time.Duration>>(new anyFieldC<slice<time.Duration>>(Durations));
        break;
    }
    case {} ᴛ0 when ᴛ0._<error>(out var _): {
        c = new anyFieldCᴠAny_c<error>(new anyFieldC<error>(NamedError));
        break;
    }
    case slice<error>: {
        c = new anyFieldCᴠAny_c<slice<error>>(new anyFieldC<slice<error>>(Errors));
        break;
    }
    case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _): {
        c = new anyFieldCᴠAny_c<fmt.Stringer>(new anyFieldC<fmt.Stringer>(Stringer));
        break;
    }
    default: {
        c = new anyFieldCᴠAny_c<any>(new anyFieldC<any>(Reflect));
        break;
    }}

    return c.Any(key, value);
}

} // end zap_package
