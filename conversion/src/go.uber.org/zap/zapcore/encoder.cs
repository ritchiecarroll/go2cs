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

namespace go.go.uber.org.zap;

using json = encoding.json_package;
using io = io_package;
using time = time_package;
using buffer = global::go.go.uber.org.zap.buffer_package;
using System.Runtime.CompilerServices;
using encoding;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;

partial class zapcore_package {

public static readonly @string DefaultLineEnding = "\n"u8;

public static readonly @string OmitKey = ""u8;

public delegate void LevelEncoder(Level _Δp0, PrimitiveArrayEncoder _Δp1);

public static partial void LowercaseLevelEncoder(Level l, PrimitiveArrayEncoder enc) {
    enc.AppendString(l.String());
}

public static partial void LowercaseColorLevelEncoder(Level l, PrimitiveArrayEncoder enc) {
    var (s, ok) = _levelToLowercaseColorString[l, ꟷ];
    if (!ok) {
        var evalᴛ1 = l.String();
        s = _unknownLevelColor.Add(evalᴛ1);
    }
    enc.AppendString(s);
}

public static partial void CapitalLevelEncoder(Level l, PrimitiveArrayEncoder enc) {
    enc.AppendString(l.CapitalString());
}

public static partial void CapitalColorLevelEncoder(Level l, PrimitiveArrayEncoder enc) {
    var (s, ok) = _levelToCapitalColorString[l, ꟷ];
    if (!ok) {
        var evalᴛ1 = l.CapitalString();
        s = _unknownLevelColor.Add(evalᴛ1);
    }
    enc.AppendString(s);
}

internal static error UnmarshalText⁔(/*this*/ ж<LevelEncoder> Ꮡe, slice<byte> text) {
    ref var e = ref Ꮡe.DerefOrNull();

    var exprᴛ1 = ((sstring)text);
    switch (ᐧ) {
    case {} when exprᴛ1 == "capital"u8: {
        e = CapitalLevelEncoder;
        break;
    }
    case {} when exprᴛ1 == "capitalColor"u8: {
        e = CapitalColorLevelEncoder;
        break;
    }
    case {} when exprᴛ1 == "color"u8: {
        e = LowercaseColorLevelEncoder;
        break;
    }
    default: {
        e = LowercaseLevelEncoder;
        break;
    }}

    return default;
}

public delegate void TimeEncoder(time.Time _Δp0, PrimitiveArrayEncoder _Δp1);

public static partial void EpochTimeEncoder(time.Time t, PrimitiveArrayEncoder enc) {
    var nanos = t.UnixNano();
    var sec = (float64)nanos / (float64)time.Second;
    enc.AppendFloat64(sec);
}

public static partial void EpochMillisTimeEncoder(time.Time t, PrimitiveArrayEncoder enc) {
    var nanos = t.UnixNano();
    var millis = (float64)nanos / (float64)time.Millisecond;
    enc.AppendFloat64(millis);
}

public static partial void EpochNanosTimeEncoder(time.Time t, PrimitiveArrayEncoder enc) {
    enc.AppendInt64(t.UnixNano());
}

internal partial interface encodeTimeLayout_appendTimeEncoder /*dyn*/ {
    void AppendTimeLayout(time.Time _Δp0, @string _Δp1);
}

internal static partial void encodeTimeLayout(time.Time t, @string layout, PrimitiveArrayEncoder enc) {
    var (encΔ1, ok) = enc._<encodeTimeLayout_appendTimeEncoder>(ᐧ); if (ok) {
        encΔ1.AppendTimeLayout(t, layout);
        return;
    }

    enc.AppendString(t.Format(layout));
}

public static partial void ISO8601TimeEncoder(time.Time t, PrimitiveArrayEncoder enc) {
    encodeTimeLayout(t, "2006-01-02T15:04:05.000Z0700", enc);
}

public static partial void RFC3339TimeEncoder(time.Time t, PrimitiveArrayEncoder enc) {
    encodeTimeLayout(t, time.RFC3339, enc);
}

public static partial void RFC3339NanoTimeEncoder(time.Time t, PrimitiveArrayEncoder enc) {
    encodeTimeLayout(t, time.RFC3339Nano, enc);
}

public static TimeEncoder TimeEncoderOfLayout(@string layout) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TimeEncoderOfLayout.func1")] (time.Time t, PrimitiveArrayEncoder enc) => {
        encodeTimeLayout(t, layout, enc);
    };
}

internal static error UnmarshalText⁔(/*this*/ ж<TimeEncoder> Ꮡe, slice<byte> text) {
    ref var e = ref Ꮡe.DerefOrNull();

    var exprᴛ1 = ((sstring)text);
    switch (ᐧ) {
    case {} when exprᴛ1 == "rfc3339nano"u8 || exprᴛ1 == "RFC3339Nano"u8: {
        e = RFC3339NanoTimeEncoder;
        break;
    }
    case {} when exprᴛ1 == "rfc3339"u8 || exprᴛ1 == "RFC3339"u8: {
        e = RFC3339TimeEncoder;
        break;
    }
    case {} when exprᴛ1 == "iso8601"u8 || exprᴛ1 == "ISO8601"u8: {
        e = ISO8601TimeEncoder;
        break;
    }
    case {} when exprᴛ1 == "millis"u8: {
        e = EpochMillisTimeEncoder;
        break;
    }
    case {} when exprᴛ1 == "nanos"u8: {
        e = EpochNanosTimeEncoder;
        break;
    }
    default: {
        e = EpochTimeEncoder;
        break;
    }}

    return default;
}

internal partial struct UnmarshalYAML_o /*dyn*/ {
    public @string Layout; /*`json:"layout" yaml:"layout"`*/
}

internal static partial error UnmarshalYAML⁔(/*this*/ ж<TimeEncoder> Ꮡe, Func<any, error> unmarshal) {
    ref var e = ref Ꮡe.DerefOrNull();

    ref var o = ref heap(new UnmarshalYAML_o(), out var Ꮡo);
    {
        var err = unmarshal(Ꮡo); if (err == nil) {
            e = TimeEncoderOfLayout(o.Layout);
            return default;
        }
    }

    ref var s = ref heap(new @string(), out var Ꮡs);
    {
        var err = unmarshal(Ꮡs); if (err != nil) {
            return err;
        }
    }
    return Ꮡe.UnmarshalText(slice<byte>(s));
}

internal static partial error UnmarshalJSON⁔(/*this*/ ж<TimeEncoder> Ꮡe, slice<byte> data) {
    var dataʗ1 = data;
    return Ꮡe.UnmarshalYAML([GoFunc("(*TimeEncoder).UnmarshalJSON.func1")] (any v) => json.Unmarshal(dataʗ1, v));
}

public delegate void DurationEncoder(time.Duration _Δp0, PrimitiveArrayEncoder _Δp1);

public static partial void SecondsDurationEncoder(time.Duration d, PrimitiveArrayEncoder enc) {
    enc.AppendFloat64((float64)d / (float64)time.Second);
}

public static partial void NanosDurationEncoder(time.Duration d, PrimitiveArrayEncoder enc) {
    enc.AppendInt64((int64)d);
}

public static partial void MillisDurationEncoder(time.Duration d, PrimitiveArrayEncoder enc) {
    enc.AppendInt64(d.Nanoseconds() / 1000000);
}

public static partial void StringDurationEncoder(time.Duration d, PrimitiveArrayEncoder enc) {
    enc.AppendString(d.String());
}

internal static error UnmarshalText⁔(/*this*/ ж<DurationEncoder> Ꮡe, slice<byte> text) {
    ref var e = ref Ꮡe.DerefOrNull();

    var exprᴛ1 = ((sstring)text);
    switch (ᐧ) {
    case {} when exprᴛ1 == "string"u8: {
        e = StringDurationEncoder;
        break;
    }
    case {} when exprᴛ1 == "nanos"u8: {
        e = NanosDurationEncoder;
        break;
    }
    case {} when exprᴛ1 == "ms"u8: {
        e = MillisDurationEncoder;
        break;
    }
    default: {
        e = SecondsDurationEncoder;
        break;
    }}

    return default;
}

public delegate void CallerEncoder(EntryCaller _Δp0, PrimitiveArrayEncoder _Δp1);

public static partial void FullCallerEncoder(EntryCaller caller, PrimitiveArrayEncoder enc) {
    enc.AppendString(caller.String());
}

public static partial void ShortCallerEncoder(EntryCaller caller, PrimitiveArrayEncoder enc) {
    enc.AppendString(caller.TrimmedPath());
}

internal static error UnmarshalText⁔(/*this*/ ж<CallerEncoder> Ꮡe, slice<byte> text) {
    ref var e = ref Ꮡe.DerefOrNull();

    var exprᴛ1 = ((sstring)text);
    switch (ᐧ) {
    case {} when exprᴛ1 == "full"u8: {
        e = FullCallerEncoder;
        break;
    }
    default: {
        e = ShortCallerEncoder;
        break;
    }}

    return default;
}

public delegate void NameEncoder(@string _Δp0, PrimitiveArrayEncoder _Δp1);

public static partial void FullNameEncoder(@string loggerName, PrimitiveArrayEncoder enc) {
    enc.AppendString(loggerName);
}

internal static error UnmarshalText⁔(/*this*/ ж<NameEncoder> Ꮡe, slice<byte> text) {
    ref var e = ref Ꮡe.DerefOrNull();

    var exprᴛ1 = ((sstring)text);
    switch (ᐧ) {
    case {} when exprᴛ1 == "full"u8: {
        e = FullNameEncoder;
        break;
    }
    default: {
        e = FullNameEncoder;
        break;
    }}

    return default;
}

partial struct EncoderConfig {
    public @string MessageKey; /*`json:"messageKey" yaml:"messageKey"`*/
    public @string LevelKey; /*`json:"levelKey" yaml:"levelKey"`*/
    public @string TimeKey; /*`json:"timeKey" yaml:"timeKey"`*/
    public @string NameKey; /*`json:"nameKey" yaml:"nameKey"`*/
    public @string CallerKey; /*`json:"callerKey" yaml:"callerKey"`*/
    public @string FunctionKey; /*`json:"functionKey" yaml:"functionKey"`*/
    public @string StacktraceKey; /*`json:"stacktraceKey" yaml:"stacktraceKey"`*/
    public bool SkipLineEnding; /*`json:"skipLineEnding" yaml:"skipLineEnding"`*/
    public @string LineEnding; /*`json:"lineEnding" yaml:"lineEnding"`*/
    public LevelEncoder EncodeLevel; /*`json:"levelEncoder" yaml:"levelEncoder"`*/
    public TimeEncoder EncodeTime; /*`json:"timeEncoder" yaml:"timeEncoder"`*/
    public DurationEncoder EncodeDuration; /*`json:"durationEncoder" yaml:"durationEncoder"`*/
    public CallerEncoder EncodeCaller; /*`json:"callerEncoder" yaml:"callerEncoder"`*/
    public NameEncoder EncodeName; /*`json:"nameEncoder" yaml:"nameEncoder"`*/
    public Func<io.Writer, ReflectedEncoder> NewReflectedEncoder; /*`json:"-" yaml:"-"`*/
    public @string ConsoleSeparator; /*`json:"consoleSeparator" yaml:"consoleSeparator"`*/
}

partial interface ObjectEncoder {
    error AddArray(@string key, ArrayMarshaler marshaler);
    error AddObject(@string key, ObjectMarshaler marshaler);
    void AddBinary(@string key, slice<byte> value);
    void AddByteString(@string key, slice<byte> value);
    void AddBool(@string key, bool value);
    void AddComplex128(@string key, complex128 value);
    void AddComplex64(@string key, complex64 value);
    void AddDuration(@string key, time.Duration value);
    void AddFloat64(@string key, float64 value);
    void AddFloat32(@string key, float32 value);
    void AddInt(@string key, nint value);
    void AddInt64(@string key, int64 value);
    void AddInt32(@string key, int32 value);
    void AddInt16(@string key, int16 value);
    void AddInt8(@string key, int8 value);
    void AddString(@string key, @string value);
    void AddTime(@string key, time.Time value);
    void AddUint(@string key, nuint value);
    void AddUint64(@string key, uint64 value);
    void AddUint32(@string key, uint32 value);
    void AddUint16(@string key, uint16 value);
    void AddUint8(@string key, uint8 value);
    void AddUintptr(@string key, uintptr value);
    error AddReflected(@string key, any value);
    void OpenNamespace(@string key);
}

partial interface ArrayEncoder :
    PrimitiveArrayEncoder
{
    void AppendDuration(time.Duration _);
    void AppendTime(time.Time _);
    error AppendArray(ArrayMarshaler _);
    error AppendObject(ObjectMarshaler _);
    error AppendReflected(any value);
}

partial interface PrimitiveArrayEncoder {
    void AppendBool(bool _);
    void AppendByteString(slice<byte> _);
    void AppendComplex128(complex128 _);
    void AppendComplex64(complex64 _);
    void AppendFloat64(float64 _);
    void AppendFloat32(float32 _);
    void AppendInt(nint _);
    void AppendInt64(int64 _);
    void AppendInt32(int32 _);
    void AppendInt16(int16 _);
    void AppendInt8(int8 _);
    void AppendString(@string _);
    void AppendUint(nuint _);
    void AppendUint64(uint64 _);
    void AppendUint32(uint32 _);
    void AppendUint16(uint16 _);
    void AppendUint8(uint8 _);
    void AppendUintptr(uintptr _);
}

partial interface Encoder :
    ObjectEncoder
{
    Encoder Clone();
    (ж<buffer.Buffer>, error) EncodeEntry(Entry _Δp0, slice<Field> _Δp1);
}

} // end zapcore_package
