// Copyright (c) 2021 Uber Technologies, Inc.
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

using bufio = bufio_package;
using sync = sync_package;
using time = time_package;
using multierr = global::go.go.uber.org.multierr_package;
using global::go.go.uber.org;
using io = io_package;

partial class zapcore_package {

internal static UntypedInt _defaultBufferSize => /* 256 * 1024 */ 262144;
internal static time.Duration _defaultFlushInterval => /* 30 * time.Second */ 30000000000;

partial struct BufferedWriteSyncer {
    public WriteSyncer WS;
    public nint Size;
    public time.Duration FlushInterval;
    public Clock Clock;
    internal sync.Mutex mu;
    internal bool initialized;
    internal bool stopped;
    internal ж<bufio.Writer> writer;
    internal ж<time.Ticker> ticker;
    internal channel<EmptyStruct> stop;
    internal channel<EmptyStruct> done;
}

internal static partial void initialize⁔(/*this*/ ж<BufferedWriteSyncer> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    nint size = s.Size;
    if (size == 0) {
        size = _defaultBufferSize;
    }

    var flushInterval = s.FlushInterval;
    if (flushInterval == 0) {
        flushInterval = _defaultFlushInterval;
    }

    if (s.Clock == nil) {
        s.Clock = DefaultClock;
    }

    s.ticker = s.Clock.NewTicker(flushInterval);
    s.writer = bufio.NewWriterSize(s.WS, size);
    s.stop = new channel<EmptyStruct>(0);
    s.done = new channel<EmptyStruct>(0);
    s.initialized = true;
    goǃ(Ꮡs.flushLoop);
}

internal static (nint, error) Write⁔(/*this*/ ж<BufferedWriteSyncer> Ꮡs, slice<byte> bs) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.mu.Lock();
    /* defer s.mu.Unlock() */ ᒐd1 = true;

    if (!s.initialized) {
        Ꮡs.initialize();
    }

    if (len(bs) > s.writer.Available() && s.writer.Buffered() > 0) {
        var err = s.writer.Flush(); if (err != nil) {
            return (0, err);
        }
    }

    return s.writer.Write(bs);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡs.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static error Sync⁔(/*this*/ ж<BufferedWriteSyncer> Ꮡs) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.mu.Lock();
    /* defer s.mu.Unlock() */ ᒐd1 = true;

    error err = default;
    if (s.initialized) {
        err = s.writer.Flush();
    }

    return multierr.Append(err, s.WS.Sync());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡs.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static void flushLoop⁔(/*this*/ ж<BufferedWriteSyncer> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    defer(ᴛ1 => close(ᴛ1), Ꮡs.Value.done, ref ᒐ);

    for (;;) {
        var selᴛ1 = s.ticker.C;
        var selᴛ2 = s.stop;
        switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out _): {
            _ = Ꮡs.Sync();
            break;
        }
        case 1 when selᴛ2.ꟷᐳ(out _): {
            return;
        }}
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static error /*err*/ Stop⁔(/*this*/ ж<BufferedWriteSyncer> Ꮡs) {
    error err = default;
    ref var s = ref Ꮡs.DerefOrNull();

    var stopped = func([GoFunc("(*BufferedWriteSyncer).Stop.func1")] bool () => { GoFrame ᒐ = default; try {
        Ꮡs.Value.mu.Lock();
        defer(Ꮡs.Ꮡmu.Unlock, ref ᒐ);

        if (!Ꮡs.Value.initialized) {
            return false;
        }

        if (Ꮡs.Value.stopped) {
            return false;
        }
        Ꮡs.Value.stopped = true;

        Ꮡs.Value.ticker.Stop();
        close(Ꮡs.Value.stop);
        return true;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } })();

    if (!stopped) {
        return err;
    }

    ᐸꟷ(s.done);

    return Ꮡs.Sync();
}

} // end zapcore_package
