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

using fmt = fmt_package;
using buffer = global::go.go.uber.org.zap.buffer_package;
using bufferpool = global::go.go.uber.org.zap.@internal.bufferpool_package;
using pool = global::go.go.uber.org.zap.@internal.pool_package;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;
using io = io_package;
using time = time_package;

partial class zapcore_package {

internal static ж<pool.Pool<ж<sliceArrayEncoder>>> _sliceEncoderPool;
internal static void initᴛ_sliceEncoderPool() { _sliceEncoderPool = pool.New([GoFunc("init.func1")] ж<sliceArrayEncoder> () => Ꮡ(new sliceArrayEncoder(
        elems: new slice<any>(0, 2)
    ))); }

internal static ж<sliceArrayEncoder> getSliceEncoder() {
    return _sliceEncoderPool.Get();
}

internal static void putSliceEncoder(ж<sliceArrayEncoder> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    e.elems = e.elems[..0];
    _sliceEncoderPool.Put(Ꮡe);
}

partial struct consoleEncoder {
    /*embed*/ internal ж<jsonEncoder> jsonEncoder;
}

public static Encoder NewConsoleEncoder(EncoderConfig cfg) {
    if (cfg.ConsoleSeparator == ""u8) {
        cfg.ConsoleSeparator = "\t";
    }
    return new consoleEncoder(newJSONEncoder(cfg, true));
}

internal static Encoder Clone⁔(/*this*/ consoleEncoder c) {
    return new consoleEncoder(c.jsonEncoder.Clone()._<ж<jsonEncoder>>());
}

internal static (ж<buffer.Buffer>, error) EncodeEntry⁔(/*this*/ consoleEncoder c, Entry ent, slice<Field> fields) {
    var line = bufferpool.Get();

    var arr = getSliceEncoder();
    if (c.TimeKey != ""u8 && c.EncodeTime != nil && !ent.Time.IsZero()) {
        c.EncodeTime(ent.Time, new sliceArrayEncoderжPrimitiveArrayEncoder(arr));
    }
    if (c.LevelKey != ""u8 && c.EncodeLevel != nil) {
        c.EncodeLevel(ent.Level, new sliceArrayEncoderжPrimitiveArrayEncoder(arr));
    }
    if (ent.LoggerName != ""u8 && c.NameKey != ""u8) {
        var nameEncoder = c.EncodeName;

        if (nameEncoder == nil) {
            nameEncoder = FullNameEncoder;
        }

        nameEncoder(ent.LoggerName, new sliceArrayEncoderжPrimitiveArrayEncoder(arr));
    }
    if (ent.Caller.Defined) {
        if (c.CallerKey != ""u8 && c.EncodeCaller != nil) {
            c.EncodeCaller(ent.Caller, new sliceArrayEncoderжPrimitiveArrayEncoder(arr));
        }
        if (c.FunctionKey != ""u8) {
            arr.AppendString(ent.Caller.Function);
        }
    }
    foreach (var i in range(len(arr.elems))) {
        if (i > 0) {
            line.AppendString(c.ConsoleSeparator);
        }
        (_, _) = fmt.Fprint(new buffer_BufferжWriter(line), arr.elems[i]);
    }
    putSliceEncoder(arr);

    if (c.MessageKey != ""u8) {
        c.addSeparatorIfNecessary(line);
        line.AppendString(ent.Message);
    }

    c.writeContext(line, fields);

    if (ent.Stack != ""u8 && c.StacktraceKey != ""u8) {
        line.AppendByte((byte)'\n');
        line.AppendString(ent.Stack);
    }

    line.AppendString(c.LineEnding);
    return (line, default);
}

internal static void writeContext⁔(/*this*/ consoleEncoder c, ж<buffer.Buffer> Ꮡline, slice<Field> extra) { GoFrame ᒐ = default; try {
    ref var line = ref Ꮡline.DerefOrNull();

    var context = c.jsonEncoder.Clone()._<ж<jsonEncoder>>();
    var contextʗ1 = context;
    defer([GoFunc("consoleEncoder.writeContext.func1")] () => {
        contextʗ1.buf.Free();
        putJSONEncoder(contextʗ1);
    }, ref ᒐ);

    addFields(new jsonEncoderжObjectEncoder(context), extra);
    context.closeOpenNamespaces();
    if (context.buf.Len() == 0) {
        return;
    }

    c.addSeparatorIfNecessary(Ꮡline);
    line.AppendByte((byte)'{');
    line.Write(context.buf.Bytes());
    line.AppendByte((byte)'}');
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void addSeparatorIfNecessary⁔(/*this*/ consoleEncoder c, ж<buffer.Buffer> Ꮡline) {
    ref var line = ref Ꮡline.DerefOrNull();

    if (line.Len() > 0) {
        line.AppendString(c.ConsoleSeparator);
    }
}

} // end zapcore_package
