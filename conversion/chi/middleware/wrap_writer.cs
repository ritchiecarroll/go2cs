namespace go.github.com.go_chi.chi.v5;

using bufio = bufio_package;
using io = io_package;
using net = net_package;
using http = go.net.http_package;
using go.net;

partial class middleware_package {

public static WrapResponseWriter NewWrapResponseWriter(http.ResponseWriter w, nint protoMajor) {
    var (_, fl) = w._<http.Flusher>(ᐧ);

    ref var bw = ref heap<basicWriter>(new basicWriter(ResponseWriter: w), out var Ꮡbw);

    if (protoMajor == 2) {
        var (_, ps) = w._<http.Pusher>(ᐧ);
        if (fl && ps) {
            return new http2FancyWriterжWrapResponseWriter(Ꮡ(new http2FancyWriter(bw)));
        }
    } else {
        var (_, hj) = w._<http.Hijacker>(ᐧ);
        var (_, rf) = w._<io.ReaderFrom>(ᐧ);
        if (fl && hj && rf) {
            return new httpFancyWriterжWrapResponseWriter(Ꮡ(new httpFancyWriter(bw)));
        }
        if (fl && hj) {
            return new flushHijackWriterжWrapResponseWriter(Ꮡ(new flushHijackWriter(bw)));
        }
        if (hj) {
            return new hijackWriterжWrapResponseWriter(Ꮡ(new hijackWriter(bw)));
        }
    }

    if (fl) {
        return new flushWriterжWrapResponseWriter(Ꮡ(new flushWriter(bw)));
    }

    return new basicWriterжWrapResponseWriter(Ꮡbw);
}

partial interface WrapResponseWriter :
    http.ResponseWriter
{
    nint Status();
    nint BytesWritten();
    void Tee(io.Writer _);
    http.ResponseWriter Unwrap();
    void Discard();
}

partial struct basicWriter {
    /*embed*/ public go.net.http_package.ResponseWriter ResponseWriter;
    internal io.Writer tee;
    internal nint code;
    internal nint bytes;
    internal bool wroteHeader;
    internal bool discard;
}

// Go method set entry for the promoted 'ResponseWriter.Header()' - provided ONLY by the embedded
// interface field in *basicWriter's method set; see the pointer-only satisfaction record.
internal static http.Header Header⁔(/*this*/ basicWriter recvᴛ) => recvᴛ.ResponseWriter.Header();

internal static partial void WriteHeader⁔(/*this*/ ref basicWriter b, nint code) {
    if (code >= 100 && code <= 199 && code != http.StatusSwitchingProtocols) {
        if (!b.discard) {
            b.ResponseWriter.WriteHeader(code);
        }
    } else if (!b.wroteHeader) {
        b.code = code;
        b.wroteHeader = true;
        if (!b.discard) {
            b.ResponseWriter.WriteHeader(code);
        }
    }
}

internal static partial (nint n, error err) Write⁔(/*this*/ ref basicWriter b, slice<byte> buf) {
    nint n = default;
    error err = default;

    b.maybeWriteHeader();
    if (!b.discard) {
        (n, err) = b.ResponseWriter.Write(buf);
        if (b.tee != nil) {
            var (_, err2) = b.tee.Write(buf.slice(0, n));
            if (err == nil) {
                err = err2;
            }
        }
    } else if (b.tee != nil) {
        (n, err) = b.tee.Write(buf);
    } else {
        (n, err) = io.Discard.Write(buf);
    }
    b.bytes += n;
    return (n, err);
}

internal static void maybeWriteHeader⁔(/*this*/ ref basicWriter b) {
    if (!b.wroteHeader) {
        b.WriteHeader(http.StatusOK);
    }
}

internal static partial void flush⁔(/*this*/ ref basicWriter b) {
    b.maybeWriteHeader();
    if (!b.discard) {
        b.ResponseWriter._<http.Flusher>().Flush();
    }
}

internal static nint Status⁔(/*this*/ ref basicWriter b) {
    return b.code;
}

internal static nint BytesWritten⁔(/*this*/ ref basicWriter b) {
    return b.bytes;
}

internal static void Tee⁔(/*this*/ ref basicWriter b, io.Writer w) {
    b.tee = w;
}

internal static http.ResponseWriter Unwrap⁔(/*this*/ ref basicWriter b) {
    return b.ResponseWriter;
}

internal static void Discard⁔(/*this*/ ref basicWriter b) {
    b.discard = true;
}

partial struct flushWriter {
    /*embed*/ internal basicWriter basicWriter;
}

// Go method set entry for the promoted 'ResponseWriter.Header()' - selected through an interface embedded
// below a struct embed of flushWriter; the struct or a shallower embed supplies its other methods.
internal static http.Header Header⁔(/*this*/ flushWriter recvᴛ) => recvᴛ.ResponseWriter.Header();

internal static partial void Flush⁔(/*this*/ ref flushWriter f) {
    f.basicWriter.flush();
}

internal static http.Flusher _ᴛ1ʗ = new flushWriterжFlusher(Ꮡ(new flushWriter()));

partial struct hijackWriter {
    /*embed*/ internal basicWriter basicWriter;
}

// Go method set entry for the promoted 'ResponseWriter.Header()' - selected through an interface embedded
// below a struct embed of hijackWriter; the struct or a shallower embed supplies its other methods.
internal static http.Header Header⁔(/*this*/ hijackWriter recvᴛ) => recvᴛ.ResponseWriter.Header();

internal static partial (net.Conn, ж<bufio.ReadWriter>, error) Hijack⁔(/*this*/ ref hijackWriter f) {
    var hj = f.basicWriter.ResponseWriter._<http.Hijacker>();
    return hj.Hijack();
}

internal static http.Hijacker _ᴛ2ʗ = new hijackWriterжHijacker(Ꮡ(new hijackWriter()));

partial struct flushHijackWriter {
    /*embed*/ internal basicWriter basicWriter;
}

// Go method set entry for the promoted 'ResponseWriter.Header()' - selected through an interface embedded
// below a struct embed of flushHijackWriter; the struct or a shallower embed supplies its other methods.
internal static http.Header Header⁔(/*this*/ flushHijackWriter recvᴛ) => recvᴛ.ResponseWriter.Header();

internal static partial void Flush⁔(/*this*/ ref flushHijackWriter f) {
    f.basicWriter.flush();
}

internal static partial (net.Conn, ж<bufio.ReadWriter>, error) Hijack⁔(/*this*/ ref flushHijackWriter f) {
    var hj = f.basicWriter.ResponseWriter._<http.Hijacker>();
    return hj.Hijack();
}

internal static http.Flusher _ᴛ3ʗ = new flushHijackWriterжFlusher(Ꮡ(new flushHijackWriter()));
internal static http.Hijacker _ᴛ4ʗ = new flushHijackWriterжHijacker(Ꮡ(new flushHijackWriter()));

partial struct httpFancyWriter {
    /*embed*/ internal basicWriter basicWriter;
}

// Go method set entry for the promoted 'ResponseWriter.Header()' - selected through an interface embedded
// below a struct embed of httpFancyWriter; the struct or a shallower embed supplies its other methods.
internal static http.Header Header⁔(/*this*/ httpFancyWriter recvᴛ) => recvᴛ.ResponseWriter.Header();

internal static partial void Flush⁔(/*this*/ ref httpFancyWriter f) {
    f.basicWriter.flush();
}

internal static partial (net.Conn, ж<bufio.ReadWriter>, error) Hijack⁔(/*this*/ ref httpFancyWriter f) {
    var hj = f.basicWriter.ResponseWriter._<http.Hijacker>();
    return hj.Hijack();
}

internal static partial error Push⁔(/*this*/ ref http2FancyWriter f, @string target, ж<http.PushOptions> opts) {
    return f.basicWriter.ResponseWriter._<http.Pusher>().Push(target, opts);
}

internal static partial (int64, error) ReadFrom⁔(/*this*/ ж<httpFancyWriter> Ꮡf, io.Reader r) {
    ref var f = ref Ꮡf.DerefOrNull();

    if (f.basicWriter.tee != nil || f.basicWriter.discard) {
        var (nΔ1, errΔ1) = io.Copy(new basicWriterжWriter(Ꮡf.ᏑbasicWriter), r);
        return (nΔ1, errΔ1);
    }
    var rf = f.basicWriter.ResponseWriter._<io.ReaderFrom>();
    f.basicWriter.maybeWriteHeader();
    var (n, err) = rf.ReadFrom(r);
    f.basicWriter.bytes += (nint)n;
    return (n, err);
}

internal static http.Flusher _ᴛ5ʗ = new httpFancyWriterжFlusher(Ꮡ(new httpFancyWriter()));
internal static http.Hijacker _ᴛ6ʗ = new httpFancyWriterжHijacker(Ꮡ(new httpFancyWriter()));
internal static http.Pusher _ᴛ7ʗ = new http2FancyWriterжPusher(Ꮡ(new http2FancyWriter()));
internal static io.ReaderFrom _ᴛ8ʗ = new httpFancyWriterжReaderFrom(Ꮡ(new httpFancyWriter()));

partial struct http2FancyWriter {
    /*embed*/ internal basicWriter basicWriter;
}

// Go method set entry for the promoted 'ResponseWriter.Header()' - selected through an interface embedded
// below a struct embed of http2FancyWriter; the struct or a shallower embed supplies its other methods.
internal static http.Header Header⁔(/*this*/ http2FancyWriter recvᴛ) => recvᴛ.ResponseWriter.Header();

internal static partial void Flush⁔(/*this*/ ref http2FancyWriter f) {
    f.basicWriter.flush();
}

internal static http.Flusher _ᴛ9ʗ = new http2FancyWriterжFlusher(Ꮡ(new http2FancyWriter()));

} // end middleware_package
