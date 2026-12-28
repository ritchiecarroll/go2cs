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

using io = io_package;
using sync = sync_package;
using multierr = global::go.go.uber.org.multierr_package;
using global::go.go.uber.org;
using ꓸꓸꓸWriteSyncer = variadic<zapcore_package.WriteSyncer>;

partial class zapcore_package {

partial interface WriteSyncer :
    io.Writer
{
    error Sync();
}

public static WriteSyncer AddSync(io.Writer w) {
    switch (w.type()) {
    case {} ΔwΔ1 when ΔwΔ1._<WriteSyncer>(out var wΔ1): {
        return wΔ1;
    }
    default: {
        var wΔ1 = w;
        return new writerWrapper(wΔ1);
    }}
}

partial struct lockedWriteSyncer {
    /*embed*/ public sync_package.Mutex Mutex;
    internal WriteSyncer ws;
}

public static WriteSyncer Lock(WriteSyncer ws) {
    var (_, ok) = ws._<ж<lockedWriteSyncer>>(ᐧ); if (ok) {
        return ws;
    }
    return new lockedWriteSyncerжWriteSyncer(Ꮡ(new lockedWriteSyncer(ws: ws)));
}

internal static partial (nint, error) Write⁔(/*this*/ ж<lockedWriteSyncer> Ꮡs, slice<byte> bs) {
    ref var s = ref Ꮡs.DerefOrNull();

    Ꮡs.of(lockedWriteSyncer.ᏑMutex).Lock();
    var (n, err) = s.ws.Write(bs);
    Ꮡs.of(lockedWriteSyncer.ᏑMutex).Unlock();
    return (n, err);
}

internal static partial error Sync⁔(/*this*/ ж<lockedWriteSyncer> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    Ꮡs.of(lockedWriteSyncer.ᏑMutex).Lock();
    var err = s.ws.Sync();
    Ꮡs.of(lockedWriteSyncer.ᏑMutex).Unlock();
    return err;
}

partial struct writerWrapper {
    /*embed*/ public io_package.Writer Writer;
}

internal static error Sync⁔(/*this*/ writerWrapper w) {
    return default;
}

partial struct multiWriteSyncer /*[]WriteSyncer*/;

public static WriteSyncer NewMultiWriteSyncer(params ꓸꓸꓸWriteSyncer wsʗp) {
    var ws = wsʗp.slice();

    if (len(ws) == 1) {
        return ws[0];
    }
    return ((multiWriteSyncer)ws);
}

internal static (nint, error) Write⁔(/*this*/ multiWriteSyncer ws, slice<byte> p) {
    error writeErr = default;
    nint nWritten = 0;
    foreach (var (_, w) in range<WriteSyncer>(ws)) {
        var (n, err) = w.Write(p);
        writeErr = multierr.Append(writeErr, err);
        if (nWritten == 0 && n != 0) {
            nWritten = n;
        } else if (n < nWritten) {
            nWritten = n;
        }
    }
    return (nWritten, writeErr);
}

internal static error Sync⁔(/*this*/ multiWriteSyncer ws) {
    error err = default;
    foreach (var (_, w) in range<WriteSyncer>(ws)) {
        err = multierr.Append(err, w.Sync());
    }
    return err;
}

} // end zapcore_package
