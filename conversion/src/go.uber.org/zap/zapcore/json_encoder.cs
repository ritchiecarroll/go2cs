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

using base64 = encoding.base64_package;
using math = math_package;
using time = time_package;
using utf8 = unicode.utf8_package;
using buffer = global::go.go.uber.org.zap.buffer_package;
using bufferpool = global::go.go.uber.org.zap.@internal.bufferpool_package;
using pool = global::go.go.uber.org.zap.@internal.pool_package;
using encoding;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;
using io = io_package;
using unicode;

partial class zapcore_package {

internal static readonly @string _hex = "0123456789abcdef"u8;

internal static ж<pool.Pool<ж<jsonEncoder>>> _jsonPool;
internal static void initᴛ_jsonPool() { _jsonPool = pool.New([GoFunc("init.func4")] ж<jsonEncoder> () => Ꮡ(new jsonEncoder())); }

internal static void putJSONEncoder(ж<jsonEncoder> Ꮡenc) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    if (enc.reflectBuf != nil) {
        enc.reflectBuf.Free();
    }
    enc.EncoderConfig = default;
    enc.buf = default;
    enc.spaced = false;
    enc.openNamespaces = 0;
    enc.reflectBuf = default;
    enc.reflectEnc = default;
    _jsonPool.Put(Ꮡenc);
}

partial struct jsonEncoder {
    /*embed*/ public ж<EncoderConfig> EncoderConfig;
    internal ж<buffer.Buffer> buf;
    internal bool spaced;
    internal nint openNamespaces;
    internal ж<buffer.Buffer> reflectBuf;
    internal ReflectedEncoder reflectEnc;
}

public static partial Encoder NewJSONEncoder(EncoderConfig cfg) {
    return new jsonEncoderжEncoder(newJSONEncoder(cfg, false));
}

internal static partial ж<jsonEncoder> newJSONEncoder(EncoderConfig cfgʗp, bool spaced) {
    ref var cfg = ref heap(cfgʗp, out var Ꮡcfg);

    if (cfg.SkipLineEnding) {
        cfg.LineEnding = "";
    } else if (cfg.LineEnding == ""u8) {
        cfg.LineEnding = DefaultLineEnding;
    }

    if (cfg.NewReflectedEncoder == nil) {
        cfg.NewReflectedEncoder = defaultReflectedEncoder;
    }

    return Ꮡ(new jsonEncoder(
        EncoderConfig: Ꮡcfg,
        buf: bufferpool.Get(),
        spaced: spaced
    ));
}

internal static error AddArray⁔(/*this*/ ж<jsonEncoder> Ꮡenc, @string key, ArrayMarshaler arr) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    enc.addKey(key);
    return Ꮡenc.AppendArray(arr);
}

internal static error AddObject⁔(/*this*/ ж<jsonEncoder> Ꮡenc, @string key, ObjectMarshaler obj) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    enc.addKey(key);
    return Ꮡenc.AppendObject(obj);
}

internal static void AddBinary⁔(/*this*/ ref jsonEncoder enc, @string key, slice<byte> val) {
    enc.AddString(key, base64.StdEncoding.EncodeToString(val));
}

internal static void AddByteString⁔(/*this*/ ref jsonEncoder enc, @string key, slice<byte> val) {
    enc.addKey(key);
    enc.AppendByteString(val);
}

internal static void AddBool⁔(/*this*/ ref jsonEncoder enc, @string key, bool val) {
    enc.addKey(key);
    enc.AppendBool(val);
}

internal static void AddComplex128⁔(/*this*/ ref jsonEncoder enc, @string key, complex128 val) {
    enc.addKey(key);
    enc.AppendComplex128(val);
}

internal static void AddComplex64⁔(/*this*/ ref jsonEncoder enc, @string key, complex64 val) {
    enc.addKey(key);
    enc.AppendComplex64(val);
}

internal static void AddDuration⁔(/*this*/ ж<jsonEncoder> Ꮡenc, @string key, time.Duration val) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    enc.addKey(key);
    Ꮡenc.AppendDuration(val);
}

internal static void AddFloat64⁔(/*this*/ ref jsonEncoder enc, @string key, float64 val) {
    enc.addKey(key);
    enc.AppendFloat64(val);
}

internal static void AddFloat32⁔(/*this*/ ref jsonEncoder enc, @string key, float32 val) {
    enc.addKey(key);
    enc.AppendFloat32(val);
}

internal static void AddInt64⁔(/*this*/ ref jsonEncoder enc, @string key, int64 val) {
    enc.addKey(key);
    enc.AppendInt64(val);
}

internal static partial void resetReflectBuf⁔(/*this*/ ref jsonEncoder enc) {
    if (enc.reflectBuf == nil) {
        enc.reflectBuf = bufferpool.Get();
        enc.reflectEnc = enc.NewReflectedEncoder(new buffer_BufferжWriter(enc.reflectBuf));
    } else {
        enc.reflectBuf.Reset();
    }
}

internal static slice<byte> nullLiteralBytes = slice<byte>("null"u8);

internal static partial (slice<byte>, error) encodeReflected⁔(/*this*/ ref jsonEncoder enc, any obj) {
    if (obj == nil) {
        return (nullLiteralBytes, default);
    }
    enc.resetReflectBuf();
    var err = enc.reflectEnc.Encode(obj); if (err != nil) {
        return (default, err);
    }
    enc.reflectBuf.TrimNewline();
    return (enc.reflectBuf.Bytes(), default);
}

internal static error AddReflected⁔(/*this*/ ref jsonEncoder enc, @string key, any obj) {
    var (valueBytes, err) = enc.encodeReflected(obj);
    if (err != nil) {
        return err;
    }
    enc.addKey(key);
    (_, err) = enc.buf.Write(valueBytes);
    return err;
}

internal static void OpenNamespace⁔(/*this*/ ref jsonEncoder enc, @string key) {
    enc.addKey(key);
    enc.buf.AppendByte((byte)'{');
    enc.openNamespaces++;
}

internal static void AddString⁔(/*this*/ ref jsonEncoder enc, @string key, @string val) {
    enc.addKey(key);
    enc.AppendString(val);
}

internal static void AddTime⁔(/*this*/ ж<jsonEncoder> Ꮡenc, @string key, time.Time val) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    enc.addKey(key);
    Ꮡenc.AppendTime(val);
}

internal static void AddUint64⁔(/*this*/ ref jsonEncoder enc, @string key, uint64 val) {
    enc.addKey(key);
    enc.AppendUint64(val);
}

internal static partial error AppendArray⁔(/*this*/ ж<jsonEncoder> Ꮡenc, ArrayMarshaler arr) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    enc.addElementSeparator();
    enc.buf.AppendByte((byte)'[');
    var err = arr.MarshalLogArray(new jsonEncoderжArrayEncoder(Ꮡenc));
    enc.buf.AppendByte((byte)']');
    return err;
}

internal static partial error AppendObject⁔(/*this*/ ж<jsonEncoder> Ꮡenc, ObjectMarshaler obj) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    nint old = enc.openNamespaces;
    enc.openNamespaces = 0;
    enc.addElementSeparator();
    enc.buf.AppendByte((byte)'{');
    var err = obj.MarshalLogObject(new jsonEncoderжObjectEncoder(Ꮡenc));
    enc.buf.AppendByte((byte)'}');
    enc.closeOpenNamespaces();
    enc.openNamespaces = old;
    return err;
}

internal static void AppendBool⁔(/*this*/ ref jsonEncoder enc, bool val) {
    enc.addElementSeparator();
    enc.buf.AppendBool(val);
}

internal static void AppendByteString⁔(/*this*/ ref jsonEncoder enc, slice<byte> val) {
    enc.addElementSeparator();
    enc.buf.AppendByte((byte)'"');
    enc.safeAddByteString(val);
    enc.buf.AppendByte((byte)'"');
}

internal static void appendComplex⁔(/*this*/ ref jsonEncoder enc, complex128 val, nint precision) {
    enc.addElementSeparator();
    var (r, i) = ((float64)real(val), (float64)imag(val));
    enc.buf.AppendByte((byte)'"');
    enc.buf.AppendFloat(r, precision);
    if (i >= 0D) {
        enc.buf.AppendByte((byte)'+');
    }
    enc.buf.AppendFloat(i, precision);
    enc.buf.AppendByte((byte)'i');
    enc.buf.AppendByte((byte)'"');
}

internal static partial void AppendDuration⁔(/*this*/ ж<jsonEncoder> Ꮡenc, time.Duration val) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    nint cur = enc.buf.Len();
    var e = enc.EncodeDuration; if (e != nil) {
        e(val, new jsonEncoderжPrimitiveArrayEncoder(Ꮡenc));
    }
    if (cur == enc.buf.Len()) {
        enc.AppendInt64((int64)val);
    }
}

internal static void AppendInt64⁔(/*this*/ ref jsonEncoder enc, int64 val) {
    enc.addElementSeparator();
    enc.buf.AppendInt(val);
}

internal static error AppendReflected⁔(/*this*/ ref jsonEncoder enc, any val) {
    var (valueBytes, err) = enc.encodeReflected(val);
    if (err != nil) {
        return err;
    }
    enc.addElementSeparator();
    (_, err) = enc.buf.Write(valueBytes);
    return err;
}

internal static void AppendString⁔(/*this*/ ref jsonEncoder enc, @string val) {
    enc.addElementSeparator();
    enc.buf.AppendByte((byte)'"');
    enc.safeAddString(val);
    enc.buf.AppendByte((byte)'"');
}

internal static void AppendTimeLayout⁔(/*this*/ ref jsonEncoder enc, time.Time timeΔ1, @string layout) {
    enc.addElementSeparator();
    enc.buf.AppendByte((byte)'"');
    enc.buf.AppendTime(timeΔ1, layout);
    enc.buf.AppendByte((byte)'"');
}

internal static partial void AppendTime⁔(/*this*/ ж<jsonEncoder> Ꮡenc, time.Time val) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    nint cur = enc.buf.Len();
    var e = enc.EncodeTime; if (e != nil) {
        e(val, new jsonEncoderжPrimitiveArrayEncoder(Ꮡenc));
    }
    if (cur == enc.buf.Len()) {
        enc.AppendInt64(val.UnixNano());
    }
}

internal static void AppendUint64⁔(/*this*/ ref jsonEncoder enc, uint64 val) {
    enc.addElementSeparator();
    enc.buf.AppendUint(val);
}

internal static void AddInt⁔(/*this*/ ref jsonEncoder enc, @string k, nint v) { enc.AddInt64(k, (int64)v); }
internal static void AddInt32⁔(/*this*/ ref jsonEncoder enc, @string k, int32 v) { enc.AddInt64(k, (int64)v); }
internal static void AddInt16⁔(/*this*/ ref jsonEncoder enc, @string k, int16 v) { enc.AddInt64(k, (int64)v); }
internal static void AddInt8⁔(/*this*/ ref jsonEncoder enc, @string k, int8 v) { enc.AddInt64(k, (int64)v); }
internal static void AddUint⁔(/*this*/ ref jsonEncoder enc, @string k, nuint v) { enc.AddUint64(k, (uint64)v); }
internal static void AddUint32⁔(/*this*/ ref jsonEncoder enc, @string k, uint32 v) { enc.AddUint64(k, (uint64)v); }
internal static void AddUint16⁔(/*this*/ ref jsonEncoder enc, @string k, uint16 v) { enc.AddUint64(k, (uint64)v); }
internal static void AddUint8⁔(/*this*/ ref jsonEncoder enc, @string k, uint8 v) { enc.AddUint64(k, (uint64)v); }
internal static void AddUintptr⁔(/*this*/ ref jsonEncoder enc, @string k, uintptr v) { enc.AddUint64(k, (uint64)v); }
internal static void AppendComplex64⁔(/*this*/ ref jsonEncoder enc, complex64 v) { enc.appendComplex((complex128)v, 32); }
internal static void AppendComplex128⁔(/*this*/ ref jsonEncoder enc, complex128 v) { enc.appendComplex((complex128)v, 64); }
internal static void AppendFloat64⁔(/*this*/ ref jsonEncoder enc, float64 v) { enc.appendFloat(v, 64); }
internal static void AppendFloat32⁔(/*this*/ ref jsonEncoder enc, float32 v) { enc.appendFloat((float64)v, 32); }
internal static void AppendInt⁔(/*this*/ ref jsonEncoder enc, nint v) { enc.AppendInt64((int64)v); }
internal static void AppendInt32⁔(/*this*/ ref jsonEncoder enc, int32 v) { enc.AppendInt64((int64)v); }
internal static void AppendInt16⁔(/*this*/ ref jsonEncoder enc, int16 v) { enc.AppendInt64((int64)v); }
internal static void AppendInt8⁔(/*this*/ ref jsonEncoder enc, int8 v) { enc.AppendInt64((int64)v); }
internal static void AppendUint⁔(/*this*/ ref jsonEncoder enc, nuint v) { enc.AppendUint64((uint64)v); }
internal static void AppendUint32⁔(/*this*/ ref jsonEncoder enc, uint32 v) { enc.AppendUint64((uint64)v); }
internal static void AppendUint16⁔(/*this*/ ref jsonEncoder enc, uint16 v) { enc.AppendUint64((uint64)v); }
internal static void AppendUint8⁔(/*this*/ ref jsonEncoder enc, uint8 v) { enc.AppendUint64((uint64)v); }
internal static void AppendUintptr⁔(/*this*/ ref jsonEncoder enc, uintptr v) { enc.AppendUint64((uint64)v); }

internal static Encoder Clone⁔(/*this*/ ref jsonEncoder enc) {
    var clone = enc.clone();
    var evalᴛ1 = enc.buf.Bytes();
    clone.buf.Write(evalᴛ1);
    return new jsonEncoderжEncoder(clone);
}

internal static partial ж<jsonEncoder> clone⁔(/*this*/ ref jsonEncoder enc) {
    var clone = _jsonPool.Get();
    clone.EncoderConfig = enc.EncoderConfig;
    clone.spaced = enc.spaced;
    clone.openNamespaces = enc.openNamespaces;
    clone.buf = bufferpool.Get();
    return clone;
}

internal static partial (ж<buffer.Buffer>, error) EncodeEntry⁔(/*this*/ ref jsonEncoder enc, Entry ent, slice<Field> fields) {
    var final = enc.clone();
    final.buf.AppendByte((byte)'{');

    if (final.LevelKey != ""u8 && final.EncodeLevel != nil) {
        final.addKey(final.LevelKey);
        nint cur = final.buf.Len();
        final.EncodeLevel(ent.Level, new jsonEncoderжPrimitiveArrayEncoder(final));
        if (cur == final.buf.Len()) {
            final.AppendString(ent.Level.String());
        }
    }
    if (final.TimeKey != ""u8 && !ent.Time.IsZero()) {
        final.AddTime(final.TimeKey, ent.Time);
    }
    if (ent.LoggerName != ""u8 && final.NameKey != ""u8) {
        final.addKey(final.NameKey);
        nint cur = final.buf.Len();
        var nameEncoder = final.EncodeName;

        if (nameEncoder == nil) {
            nameEncoder = FullNameEncoder;
        }

        nameEncoder(ent.LoggerName, new jsonEncoderжPrimitiveArrayEncoder(final));
        if (cur == final.buf.Len()) {
            final.AppendString(ent.LoggerName);
        }
    }
    if (ent.Caller.Defined) {
        if (final.CallerKey != ""u8) {
            final.addKey(final.CallerKey);
            nint cur = final.buf.Len();
            final.EncodeCaller(ent.Caller, new jsonEncoderжPrimitiveArrayEncoder(final));
            if (cur == final.buf.Len()) {
                final.AppendString(ent.Caller.String());
            }
        }
        if (final.FunctionKey != ""u8) {
            final.addKey(final.FunctionKey);
            final.AppendString(ent.Caller.Function);
        }
    }
    if (final.MessageKey != ""u8) {
        final.addKey(enc.MessageKey);
        final.AppendString(ent.Message);
    }
    if (enc.buf.Len() > 0) {
        final.addElementSeparator();
        var evalᴛ1 = enc.buf.Bytes();
        final.buf.Write(evalᴛ1);
    }
    addFields(new jsonEncoderжObjectEncoder(final), fields);
    final.closeOpenNamespaces();
    if (ent.Stack != ""u8 && final.StacktraceKey != ""u8) {
        final.AddString(final.StacktraceKey, ent.Stack);
    }
    final.buf.AppendByte((byte)'}');
    final.buf.AppendString(final.LineEnding);

    var ret = final.buf;
    putJSONEncoder(final);
    return (ret, default);
}

internal static void truncate⁔(/*this*/ ref jsonEncoder enc) {
    enc.buf.Reset();
}

internal static void closeOpenNamespaces⁔(/*this*/ ref jsonEncoder enc) {
    for (nint i = 0; i < enc.openNamespaces; i++) {
        enc.buf.AppendByte((byte)'}');
    }
    enc.openNamespaces = 0;
}

internal static void addKey⁔(/*this*/ ref jsonEncoder enc, @string key) {
    enc.addElementSeparator();
    enc.buf.AppendByte((byte)'"');
    enc.safeAddString(key);
    enc.buf.AppendByte((byte)'"');
    enc.buf.AppendByte((byte)':');
    if (enc.spaced) {
        enc.buf.AppendByte((byte)' ');
    }
}

internal static void addElementSeparator⁔(/*this*/ ref jsonEncoder enc) {
    nint last = enc.buf.Len() - 1;
    if (last < 0) {
        return;
    }
    switch (enc.buf.Bytes()[last]) {
    case (byte)'{' or (byte)'[' or (byte)':' or (byte)',' or (byte)' ': {
        return;
    }
    default: {
        enc.buf.AppendByte((byte)',');
        if (enc.spaced) {
            enc.buf.AppendByte((byte)' ');
        }
        break;
    }}

}

internal static void appendFloat⁔(/*this*/ ref jsonEncoder enc, float64 val, nint bitSize) {
    enc.addElementSeparator();
    switch (ᐧ) {
    case {} when math.IsNaN(val): {
        enc.buf.AppendString(@"""NaN""");
        break;
    }
    case {} when math.IsInf(val, 1): {
        enc.buf.AppendString(@"""+Inf""");
        break;
    }
    case {} when math.IsInf(val, -1): {
        enc.buf.AppendString(@"""-Inf""");
        break;
    }
    default: {
        enc.buf.AppendFloat(val, bitSize);
        break;
    }}

}

internal static void safeAddString⁔(/*this*/ ref jsonEncoder enc, @string s) {
    safeAppendStringLike<@string>(
        ((Action<ж<buffer.Buffer>, @string>)(global::go.go.uber.org.zap.bufferᴛBuffer.AppendString)),
        utf8.DecodeRuneInStringᶠ,
        enc.buf,
        s);
}

internal static void safeAddByteString⁔(/*this*/ ref jsonEncoder enc, slice<byte> s) {
    safeAppendStringLike<slice<byte>>(
        ((Action<ж<buffer.Buffer>, slice<byte>>)(global::go.go.uber.org.zap.bufferᴛBuffer.AppendBytes)),
        utf8.DecodeRune,
        enc.buf,
        s);
}

internal static void safeAppendStringLike<S>(Action<ж<buffer.Buffer>, S> appendTo, Func<S, (rune, nint)> decodeRune, ж<buffer.Buffer> Ꮡbuf, S s)
    where S : /* []byte | string */ IByteSeq<S, byte>, new()
{
    ref var buf = ref Ꮡbuf.DerefOrNull();

    nint last = 0;
    for (nint i = 0; i < len(s); ) {
        if (s[i] >= utf8.RuneSelf) {
            var (r, size) = decodeRune(s.slice(i));
            if (r != utf8.RuneError || size != 1) {
                i += size;
                continue;
            }

            appendTo(Ꮡbuf, s.slice(last, i));
            buf.AppendString(@"\ufffd");

            i++;
            last = i;
        } else {
            if (s[i] >= 0x20 && s[i] != '\\' && s[i] != '"') {
                i++;
                continue;
            }

            appendTo(Ꮡbuf, s.slice(last, i));
            switch (s[i]) {
            case (byte)'\\' or (byte)'"': {
                buf.AppendByte((byte)'\\');
                buf.AppendByte(s[i]);
                break;
            }
            case (byte)'\n': {
                buf.AppendByte((byte)'\\');
                buf.AppendByte((byte)'n');
                break;
            }
            case (byte)'\r': {
                buf.AppendByte((byte)'\\');
                buf.AppendByte((byte)'r');
                break;
            }
            case (byte)'\t': {
                buf.AppendByte((byte)'\\');
                buf.AppendByte((byte)'t');
                break;
            }
            default: {
                buf.AppendString(@"\u00");
                buf.AppendByte(_hex[(s[i] >> 4)]);
                buf.AppendByte(_hex[(byte)(s[i] & 0xF)]);
                break;
            }}

            i++;
            last = i;
        }
    }

    appendTo(Ꮡbuf, s.slice(last));
}

} // end zapcore_package
