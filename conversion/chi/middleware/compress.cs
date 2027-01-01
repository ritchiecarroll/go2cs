namespace go.github.com.go_chi.chi.v5;

using bufio = bufio_package;
using flate = compress.flate_package;
using gzip = compress.gzip_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using net = net_package;
using http = go.net.http_package;
using strings = strings_package;
using sync = sync_package;
using compress;
using go.net;
using ꓸꓸꓸstring = variadic<@string>;

partial class middleware_package {

internal static slice<@string> defaultCompressibleContentTypes = [
    "text/html",
    "text/css",
    "text/plain",
    "text/javascript",
    "text/markdown",
    "text/csv",
    "text/vtt",
    "application/javascript",
    "application/x-javascript",
    "application/json",
    "application/atom+xml",
    "application/rss+xml",
    "application/xml",
    "text/xml",
    "image/svg+xml"
];

public static Func<http.Handler, http.Handler> Compress(nint level, params ꓸꓸꓸstring typesʗp) {
    var types = typesʗp;

    var compressor = NewCompressor(level, types.ꓸꓸꓸ);
    return compressor.Handler;
}

partial struct Compressor {
    internal map<@string, EncoderFunc> encoders;
    internal map<@string, ж<sync.Pool>> pooledEncoders;
    internal map<@string, EmptyStruct> allowedTypes;
    internal map<@string, EmptyStruct> allowedWildcards;
    internal slice<@string> encodingPrecedence;
    internal nint level;
}

public static ж<Compressor> NewCompressor(nint level, params ꓸꓸꓸstring typesʗp) {
    var types = typesʗp.sslice();

    var allowedTypes = new map<@string, EmptyStruct>();
    var allowedWildcards = new map<@string, EmptyStruct>();
    if (len(types) > 0) {
        foreach (var (_, t) in range(types)) {
            if (strings.Contains(strings.TrimSuffix(t, "/*"), "*")) {
                throw panic(fmt.Sprintf("middleware/compress: Unsupported content-type wildcard pattern '%s'. Only '<type>/*' supported"u8, t));
            }
            var (before, ok) = strings.CutSuffix(t, "/*"); if (ok) {
                if (before == ""u8) {
                    throw panic(fmt.Sprintf("middleware/compress: Unsupported content-type wildcard pattern '%s'. Only '<type>/*' supported"u8, t));
                }
                allowedWildcards[before] = new EmptyStruct();
            } else {
                allowedTypes[t] = new EmptyStruct();
            }
        }
    } else {
        foreach (var (_, t) in range(defaultCompressibleContentTypes)) {
            allowedTypes[t] = new EmptyStruct();
        }
    }

    var c = Ꮡ(new Compressor(
        level: level,
        encoders: new map<@string, EncoderFunc>(),
        pooledEncoders: new map<@string, ж<sync.Pool>>(),
        allowedTypes: allowedTypes,
        allowedWildcards: allowedWildcards
    ));

    c.SetEncoder("deflate", new EncoderFunc(encoderDeflate));

    c.SetEncoder("gzip", new EncoderFunc(encoderGzip));

    return c;
}

internal static void SetEncoder⁔(/*this*/ ж<Compressor> Ꮡc, @string encoding, EncoderFunc fn) {
    ref var c = ref Ꮡc.DerefOrNull();

    encoding = strings.ToLower(encoding);
    if (encoding == ""u8) {
        throw panic("the encoding can not be empty");
    }
    if (fn == nil) {
        throw panic("attempted to set a nil encoder function");
    }

    delete(c.pooledEncoders, encoding);
    delete(c.encoders, encoding);

    var encoder = fn(io.Discard, c.level);
    {
        var (_, ok) = encoder._<ioResetterWriter>(ᐧ); if (ok) {
            var pool = Ꮡ(new sync.Pool(
                New: [GoFunc("(*Compressor).SetEncoder.func1")] () => fn(io.Discard, Ꮡc.Value.level)
            ));
            c.pooledEncoders[encoding] = pool;
        }
    }
    if (c.pooledEncoders[encoding, ꟷ] is not (_, true)) {
        c.encoders[encoding] = fn;
    }

    foreach (var (i, v) in range(c.encodingPrecedence)) {
        if (v == encoding) {
            c.encodingPrecedence = appendꓸꓸꓸ(c.encodingPrecedence.slice(0, i), c.encodingPrecedence.slice(i + 1));
        }
    }

    c.encodingPrecedence = appendꓸꓸꓸ(slice<@string>([encoding]), c.encodingPrecedence);
}

internal static http.Handler Handler⁔(/*this*/ ж<Compressor> Ꮡc, http.Handler next) {
    return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("(*Compressor).Handler.func1")] (http.ResponseWriter w, ж<http.Request> r) => { GoFrame ᒐ = default; try {
        ref var encoding = ref heap<@string>(out var Ꮡencoding);
        (var encoder, encoding, var cleanup) = Ꮡc.selectEncoder(r.Header, http_ResponseWriterᴠWriter.ᐧFrom(w));

        var cw = Ꮡ(new compressResponseWriter(
            ResponseWriter: w,
            w: http_ResponseWriterᴠWriter.ᐧFrom(w),
            contentTypes: Ꮡc.Value.allowedTypes,
            contentWildcards: Ꮡc.Value.allowedWildcards,
            encoding: encoding,
            compressible: false
        ));
        if (encoder != nil) {
            cw.w = encoder;
        }
        var cleanupʗ1 = cleanup;
        defer(cleanupʗ1, ref ᒐ);
        var cwʗ1 = cw;
        defer(() => cwʗ1.Close(), ref ᒐ);

        next.ServeHTTP(new compressResponseWriterжResponseWriter(cw), r);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }));
}

internal static (io.Writer, @string, Action) selectEncoder⁔(/*this*/ ref Compressor c, http.Header h, io.Writer w) {
    @string header = h.Get("Accept-Encoding");

    var accepted = strings.Split(strings.ToLower(header), ",");

    foreach (var (_, name) in range(c.encodingPrecedence)) {
        if (matchAcceptEncoding(accepted, name)) {
            {
                var (pool, ok) = c.pooledEncoders[name, ꟷ]; if (ok) {
                    var encoder = pool.Get()._<ioResetterWriter>();
                    var encoderʗ1 = encoder;
                    var poolʗ1 = pool;
                    var cleanup = [GoFunc("(*Compressor).selectEncoder.func1")] () => {
                        poolʗ1.Put(encoderʗ1);
                    };
                    encoder.Reset(w);
                    return (encoder, name, cleanup);
                }
            }
            {
                var (fn, ok) = c.encoders[name, ꟷ]; if (ok) {
                    return (fn(w, c.level), name, [GoFunc("(*Compressor).selectEncoder.func2")] () => {
                    });
                }
            }
        }
    }

    return (default, "", [GoFunc("(*Compressor).selectEncoder.func3")] () => {
    });
}

internal static bool matchAcceptEncoding(slice<@string> accepted, @string encoding) {
    foreach (var (_, v) in range(accepted)) {
        if (strings.Contains(v, encoding)) {
            return true;
        }
    }
    return false;
}

public delegate io.Writer EncoderFunc(io.Writer w, nint level);

partial interface ioResetterWriter :
    io.Writer
{
    void Reset(io.Writer w);
}

partial struct compressResponseWriter {
    /*embed*/ public go.net.http_package.ResponseWriter ResponseWriter;
    internal io.Writer w;
    internal map<@string, EmptyStruct> contentTypes;
    internal map<@string, EmptyStruct> contentWildcards;
    internal @string encoding;
    internal bool wroteHeader;
    internal bool compressible;
}

// Go method set entry for the promoted 'ResponseWriter.Header()' - provided ONLY by the embedded
// interface field in *compressResponseWriter's method set; see the pointer-only satisfaction record.
internal static http.Header Header⁔(/*this*/ compressResponseWriter recvᴛ) => recvᴛ.ResponseWriter.Header();

internal static bool isCompressible⁔(/*this*/ ref compressResponseWriter cw) {
    @string contentType = cw.ResponseWriter.Header().Get("Content-Type");
    (contentType, _, _) = strings.Cut(contentType, ";");

    if (cw.contentTypes[contentType, ꟷ] is (_, true)) {
        return true;
    }
    var (contentTypeΔ1, _, hadSlash) = strings.Cut(contentType, "/"); if (hadSlash) {
        var (_, ok) = cw.contentWildcards[contentTypeΔ1, ꟷ];
        return ok;
    }
    return false;
}

internal static void WriteHeader⁔(/*this*/ ж<compressResponseWriter> Ꮡcw, nint code) { GoFrame ᒐ = default; try {
    ref var cw = ref Ꮡcw.DerefOrNull();

    if (cw.wroteHeader) {
        cw.ResponseWriter.WriteHeader(code);
        return;
    }
    cw.wroteHeader = true;
    defer(Ꮡcw.Value.ResponseWriter.WriteHeader, code, ref ᒐ);

    if (cw.ResponseWriter.Header().Get("Content-Encoding") != ""u8) {
        return;
    }

    if (!cw.isCompressible()) {
        cw.compressible = false;
        return;
    }

    if (cw.encoding != ""u8) {
        cw.compressible = true;
        cw.ResponseWriter.Header().Set("Content-Encoding", cw.encoding);
        cw.ResponseWriter.Header().Add("Vary", "Accept-Encoding");

        cw.ResponseWriter.Header().Del("Content-Length");
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial (nint, error) Write⁔(/*this*/ ж<compressResponseWriter> Ꮡcw, slice<byte> p) {
    ref var cw = ref Ꮡcw.DerefOrNull();

    if (!cw.wroteHeader) {
        Ꮡcw.WriteHeader(http.StatusOK);
    }

    return cw.writer().Write(p);
}

internal static io.Writer writer⁔(/*this*/ ref compressResponseWriter cw) {
    if (cw.compressible) {
        return cw.w;
    }
    return http_ResponseWriterᴠWriter.ᐧFrom(cw.ResponseWriter);
}

partial interface compressFlusher {
    error Flush();
}

internal static partial void Flush⁔(/*this*/ ref compressResponseWriter cw) {
    {
        var (f, ok) = cw.writer()._<http.Flusher>(ᐧ); if (ok) {
            f.Flush();
        }
    }
    {
        var (f, ok) = cw.writer()._<compressFlusher>(ᐧ); if (ok) {
            f.Flush();

            var (fΔ1, okΔ1) = cw.ResponseWriter._<http.Flusher>(ᐧ); if (okΔ1) {
                fΔ1.Flush();
            }
        }
    }
}

internal static partial (net.Conn, ж<bufio.ReadWriter>, error) Hijack⁔(/*this*/ ref compressResponseWriter cw) {
    var (hj, ok) = cw.writer()._<http.Hijacker>(ᐧ); if (ok) {
        return hj.Hijack();
    }
    return (default, default, errors.New("chi/middleware: http.Hijacker is unavailable on the writer"));
}

internal static partial error Push⁔(/*this*/ ref compressResponseWriter cw, @string target, ж<http.PushOptions> opts) {
    var (ps, ok) = cw.writer()._<http.Pusher>(ᐧ); if (ok) {
        return ps.Push(target, opts);
    }
    return errors.New("chi/middleware: http.Pusher is unavailable on the writer");
}

internal static partial error Close⁔(/*this*/ ref compressResponseWriter cw) {
    var (c, ok) = cw.writer()._<io.WriteCloser>(ᐧ); if (ok) {
        return c.Close();
    }
    return errors.New("chi/middleware: io.WriteCloser is unavailable on the writer");
}

internal static http.ResponseWriter Unwrap⁔(/*this*/ ref compressResponseWriter cw) {
    return cw.ResponseWriter;
}

internal static io.Writer encoderGzip(io.Writer w, nint level) {
    var (gw, err) = gzip.NewWriterLevel(w, level);
    if (err != nil) {
        return default;
    }
    return new gzip_WriterжWriter(gw);
}

internal static io.Writer encoderDeflate(io.Writer w, nint level) {
    var (dw, err) = flate.NewWriter(w, level);
    if (err != nil) {
        return default;
    }
    return new flate_WriterжWriter(dw);
}

} // end middleware_package
