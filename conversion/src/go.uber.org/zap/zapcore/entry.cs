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
using runtime = runtime_package;
using strings = strings_package;
using time = time_package;
using multierr = global::go.go.uber.org.multierr_package;
using bufferpool = global::go.go.uber.org.zap.@internal.bufferpool_package;
using exit = global::go.go.uber.org.zap.@internal.exit_package;
using pool = global::go.go.uber.org.zap.@internal.pool_package;
using buffer = global::go.go.uber.org.zap.buffer_package;
using global::go.go.uber.org;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;
using io = io_package;
using ꓸꓸꓸField = variadic<zapcore_package.Field>;

partial class zapcore_package {

internal static ж<pool.Pool<ж<CheckedEntry>>> _cePool;
internal static void initᴛ_cePool() { _cePool = pool.New([GoFunc("init.func2")] ж<CheckedEntry> () => Ꮡ(new CheckedEntry(
        cores: new slice<Core>(4)
    ))); }

internal static ж<CheckedEntry> getCheckedEntry() {
    var ce = _cePool.Get();
    ce.reset();
    return ce;
}

internal static void putCheckedEntry(ж<CheckedEntry> ce) {
    if (ce == nil) {
        return;
    }
    _cePool.Put(ce);
}

public static EntryCaller NewEntryCaller(uintptr pc, @string @file, nint line, bool ok) {
    if (!ok) {
        return new EntryCaller();
    }
    return new EntryCaller(
        PC: pc,
        File: @file,
        Line: line,
        Defined: true
    );
}

partial struct EntryCaller {
    public bool Defined;
    public uintptr PC;
    public @string File;
    public nint Line;
    public @string Function;
}

internal static partial @string String⁔(/*this*/ EntryCaller ec) {
    return ec.FullPath();
}

internal static partial @string FullPath⁔(/*this*/ EntryCaller ec) {
    if (!ec.Defined) {
        return "undefined";
    }
    var buf = bufferpool.Get();
    buf.AppendString(ec.File);
    buf.AppendByte((byte)':');
    buf.AppendInt((int64)ec.Line);
    @string caller = buf.String();
    buf.Free();
    return caller;
}

internal static partial @string TrimmedPath⁔(/*this*/ EntryCaller ec) {
    if (!ec.Defined) {
        return "undefined";
    }
    nint idx = strings.LastIndexByte(ec.File, (byte)'/');
    if (idx == -1) {
        return ec.FullPath();
    }
    idx = strings.LastIndexByte(ec.File.slice(0, idx), (byte)'/');
    if (idx == -1) {
        return ec.FullPath();
    }
    var buf = bufferpool.Get();
    buf.AppendString(ec.File.slice(idx + 1));
    buf.AppendByte((byte)':');
    buf.AppendInt((int64)ec.Line);
    @string caller = buf.String();
    buf.Free();
    return caller;
}

partial struct Entry {
    public Level Level;
    public time.Time Time;
    public @string LoggerName;
    public @string Message;
    public EntryCaller Caller;
    public @string Stack;
}

partial interface CheckWriteHook {
    void OnWrite(ж<CheckedEntry> _Δp0, slice<Field> _Δp1);
}

partial struct CheckWriteAction /*num:uint8*/;

public static CheckWriteAction WriteThenNoop => /* iota */ 0;
public static CheckWriteAction WriteThenGoexit => 1;
public static CheckWriteAction WriteThenPanic => 2;
public static CheckWriteAction WriteThenFatal => 3;

internal static void OnWrite⁔(/*this*/ CheckWriteAction a, ж<CheckedEntry> Ꮡce, slice<Field> _) {
    ref var ce = ref Ꮡce.DerefOrNull();

    switch (a) {
    case var ᴛ when ᴛ == WriteThenGoexit: {
        runtime.Goexit();
        break;
    }
    case var ᴛ when ᴛ == WriteThenPanic: {
        throw panic(ce.Message);
        break;
    }
    case var ᴛ when ᴛ == WriteThenFatal: {
        exit.With(1);
        break;
    }}

}

internal static CheckWriteHook _ᴛ3ʗ = ((CheckWriteAction)0);

public delegate (Entry, slice<Field>) CheckPreWriteHook(Entry _Δp0, slice<Field> _Δp1);

partial struct CheckedEntry {
    /*embed*/ public Entry Entry;
    public WriteSyncer ErrorOutput;
    internal bool dirty;
    internal CheckWriteHook after;
    internal slice<Core> cores;
    internal slice<CheckPreWriteHook> before;
}

internal static void reset⁔(/*this*/ ref CheckedEntry ce) {
    ce.Entry = new Entry();
    ce.ErrorOutput = default;
    ce.dirty = false;
    ce.after = default;
    foreach (var i in range(len(ce.cores))) {
        ce.cores[i] = default;
    }
    ce.cores = ce.cores[..0];
    foreach (var i in range(len(ce.before))) {
        ce.before[i] = default;
    }
    ce.before = ce.before[..0];
}

internal static void Write⁔(/*this*/ ж<CheckedEntry> Ꮡce, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp.slice();
    ref var ce = ref Ꮡce.DerefOrNull();

    if (Ꮡce == nil) {
        return;
    }

    if (ce.dirty) {
        if (ce.ErrorOutput != nil) {
            (_, _) = fmt.Fprintf(
                ce.ErrorOutput,
                "%v Unsafe CheckedEntry re-use near Entry %+v.\n"u8,
                ce.Time,
                ce.Entry);
            _ = ce.ErrorOutput.Sync();
        }
        return;
    }
    ce.dirty = true;

    var ent = ce.Entry;
    foreach (var i in range(len(ce.before))) {
        (ent, fields) = ce.before[i](ent, fields);
    }

    error err = default;
    foreach (var i in range(len(ce.cores))) {
        err = multierr.Append(err, ce.cores[i].Write(ent, fields));
    }
    if (err != nil && ce.ErrorOutput != nil) {
        (_, _) = fmt.Fprintf(
            ce.ErrorOutput,
            "%v write error: %v\n"u8,
            ce.Time,
            err);
        _ = ce.ErrorOutput.Sync();
    }

    var hook = ce.after;
    if (hook != nil) {
        hook.OnWrite(Ꮡce, fields);
    }
    putCheckedEntry(Ꮡce);
}

internal static ж<CheckedEntry> AddCore⁔(/*this*/ ж<CheckedEntry> Ꮡce, Entry ent, Core core) {
    ref var ce = ref Ꮡce.DerefOrNull();

    if (Ꮡce == nil) {
        Ꮡce = getCheckedEntry(); ce = ref Ꮡce.DerefOrNull();
        ce.Entry = ent;
    }
    ce.cores = append(ce.cores, core);
    return Ꮡce;
}

internal static ж<CheckedEntry> Should⁔(/*this*/ ж<CheckedEntry> Ꮡce, Entry ent, CheckWriteAction should) {
    return Ꮡce.After(ent, should);
}

internal static ж<CheckedEntry> Before⁔(/*this*/ ж<CheckedEntry> Ꮡce, Entry ent, CheckPreWriteHook hook) {
    ref var ce = ref Ꮡce.DerefOrNull();

    if (Ꮡce == nil) {
        Ꮡce = getCheckedEntry(); ce = ref Ꮡce.DerefOrNull();
        ce.Entry = ent;
    }
    ce.before = append(ce.before, hook);
    return Ꮡce;
}

internal static ж<CheckedEntry> After⁔(/*this*/ ж<CheckedEntry> Ꮡce, Entry ent, CheckWriteHook hook) {
    ref var ce = ref Ꮡce.DerefOrNull();

    if (Ꮡce == nil) {
        Ꮡce = getCheckedEntry(); ce = ref Ꮡce.DerefOrNull();
        ce.Entry = ent;
    }
    ce.after = hook;
    return Ꮡce;
}

} // end zapcore_package
