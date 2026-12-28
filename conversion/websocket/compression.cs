// Copyright 2017 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using flate = compress.flate_package;
using errors = errors_package;
using io = io_package;
using strings = strings_package;
using sync = sync_package;
using compress;

partial class websocket_package {

internal static UntypedInt minCompressionLevel => -2;
internal static UntypedInt maxCompressionLevel => /* flate.BestCompression */ 9;
internal static UntypedInt defaultCompressionLevel => 1;

internal static readonly ж<array<sync.Pool>> ᏑflateWriterPools = new StaticBox<array<sync.Pool>>(new array<sync.Pool>(12));
internal static ref array<sync.Pool> flateWriterPools => ref ((StaticBox<array<sync.Pool>>)ᏑflateWriterPools).ValueSlot;
[GoLazy] partial class lazyᴛflateReaderPool { internal static readonly ж<sync.Pool> ᏑflateReaderPool = new StaticBox<sync.Pool>(new sync.Pool(New: [GoFunc("init.func1")] () => flate.NewReader(default)
)); }
internal static ref sync.Pool flateReaderPool => ref ((StaticBox<sync.Pool>)ᏑflateReaderPool).ValueSlot;

internal static partial io.ReadCloser decompressNoContextTakeover(io.Reader r) {
    @string tail = ((@string)(new byte[]{0x00, 0x00, 0xff, 0xff, 0x01, 0x00, 0x00, 0xff, 0xff}));

    var (fr, _) = ᏑflateReaderPool.Get()._<io.ReadCloser>(ᐧ);
    fr._<flate.Resetter>().Reset(io.MultiReader(r, new strings_ReaderжReader(strings.NewReader(tail))), default);
    return new flateReadWrapperжReadCloser(Ꮡ(new flateReadWrapper(fr)));
}

internal static bool isValidCompressionLevel(nint level) {
    return minCompressionLevel <= level && level <= maxCompressionLevel;
}

internal static io.WriteCloser compressNoContextTakeover(io.WriteCloser w, nint level) {
    var p = ᏑflateWriterPools.at<sync.Pool>(level - (nint)minCompressionLevel);
    var tw = Ꮡ(new truncWriter(w: w));
    var (fw, _) = p.Get()._<ж<flate.Writer>>(ᐧ);
    if (fw == nil) {
        (fw, _) = flate.NewWriter(new truncWriterжWriter(tw), level);
    } else {
        fw.Reset(new truncWriterжWriter(tw));
    }
    return new flateWriteWrapperжWriteCloser(Ꮡ(new flateWriteWrapper(fw: fw, tw: tw, p: p)));
}

partial struct truncWriter {
    internal io.WriteCloser w;
    internal nint n;
    internal array<byte> p = new(4);
}

internal static partial (nint, error) Write⁔(/*this*/ ref truncWriter w, slice<byte> p) {
    nint n = 0;

    if (w.n < len(w.p)) {
        n = copy(w.p.slice(w.n), p);
        p = p.slice(n);
        w.n += n;
        if (len(p) == 0) {
            return (n, default);
        }
    }

    nint m = len(p);
    if (m > len(w.p)) {
        m = len(w.p);
    }

    var (nnΔ1, errΔ1) = w.w.Write(w.p.slice(0, m)); if (errΔ1 != nil) {
        return (n + nnΔ1, errΔ1);
    }

    copy(w.p[..], w.p.slice(m));
    copy(w.p.slice(len(w.p) - m), p.slice(len(p) - m));
    var (nn, err) = w.w.Write(p.slice(0, len(p) - m));
    return (n + nn, err);
}

partial struct flateWriteWrapper {
    internal ж<flate.Writer> fw;
    internal ж<truncWriter> tw;
    internal ж<sync.Pool> p;
}

internal static (nint, error) Write⁔(/*this*/ ref flateWriteWrapper w, slice<byte> p) {
    if (w.fw == nil) {
        return (0, errWriteClosed);
    }
    return w.fw.Write(p);
}

internal static partial error Close⁔(/*this*/ ref flateWriteWrapper w) {
    if (w.fw == nil) {
        return errWriteClosed;
    }
    var err1 = w.fw.Flush();
    w.p.Put(w.fw.OrTypedNil());
    w.fw = default;
    if (w.tw.p != array<byte>([0, 0, 0xff, 0xff])) {
        return errors.New("websocket: internal error, unexpected bytes at end of flate stream");
    }
    var err2 = w.tw.w.Close();
    if (err1 != nil) {
        return err1;
    }
    return err2;
}

partial struct flateReadWrapper {
    internal io.ReadCloser fr;
}

internal static partial (nint, error) Read⁔(/*this*/ ref flateReadWrapper r, slice<byte> p) {
    if (r.fr == nil) {
        return (0, io.ErrClosedPipe);
    }
    var (n, err) = r.fr.Read(p);
    if (AreEqual(err, io.EOF)) {
        r.Close();
    }
    return (n, err);
}

internal static partial error Close⁔(/*this*/ ref flateReadWrapper r) {
    if (r.fr == nil) {
        return io.ErrClosedPipe;
    }
    var err = r.fr.Close();
    ᏑflateReaderPool.Put(r.fr);
    r.fr = default;
    return err;
}

} // end websocket_package
