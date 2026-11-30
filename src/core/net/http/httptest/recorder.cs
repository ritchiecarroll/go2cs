// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.net.http;

using bytes = bytes_package;
using fmt = fmt_package;
using io = io_package;
using http = go.net.http_package;
using textproto = go.net.textproto_package;
using strconv = strconv_package;
using strings = strings_package;
using httpguts = vendor.golang.org.x.net.http.httpguts_package;
using go.net;
using iter = iter_package;
using vendor.golang.org.x.net.http;

partial class httptest_package {

// ResponseRecorder is an implementation of [http.ResponseWriter] that
// records its mutations for later inspection in tests.
partial struct ResponseRecorder {
    // Code is the HTTP response code set by WriteHeader.
    //
    // Note that if a Handler never calls WriteHeader or Write,
    // this might end up being 0, rather than the implicit
    // http.StatusOK. To get the implicit value, use the Result
    // method.
    public nint Code;
    // HeaderMap contains the headers explicitly set by the Handler.
    // It is an internal detail.
    //
    // Deprecated: HeaderMap exists for historical compatibility
    // and should not be used. To access the headers returned by a handler,
    // use the Response.Header map as returned by the Result method.
    public http.Header HeaderMap;
    // Body is the buffer to which the Handler's Write calls are sent.
    // If nil, the Writes are silently discarded.
    public ж<bytes.Buffer> Body;
    // Flushed is whether the Handler called Flush.
    public bool Flushed;
    internal ж<http.Response> result; // cache of Result's return value
    internal http.Header snapHeader;  // snapshot of HeaderMap at first Write
    internal bool wroteHeader;
}

// NewRecorder returns an initialized [ResponseRecorder].
public static ж<ResponseRecorder> NewRecorder() {
    return Ꮡ(new ResponseRecorder(
        HeaderMap: new http.Header(0),
        Body: @new<bytes.Buffer>(),
        Code: 200
    ));
}

// DefaultRemoteAddr is the default remote address to return in RemoteAddr if
// an explicit DefaultRemoteAddr isn't set on [ResponseRecorder].
public static ref readonly @string DefaultRemoteAddr => ref DefaultRemoteAddrᵇ;
private static readonly @string DefaultRemoteAddrᵇ = "1.2.3.4"u8;

// Header implements [http.ResponseWriter]. It returns the response
// headers to mutate within a handler. To test the headers that were
// written after a handler completes, use the [ResponseRecorder.Result] method and see
// the returned Response value's Header.
internal static http.Header Header⁔(/*this*/ ref ResponseRecorder rw) {
    var m = rw.HeaderMap;
    if (m == nil) {
        m = new http.Header(0);
        rw.HeaderMap = m;
    }
    return m;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string contentTypeˢ => ref contentTypeˢᵇ;
private static readonly @string contentTypeˢᵇ = "Content-Type"u8;
internal static ref readonly @string transferEncodingˢ => ref transferEncodingˢᵇ;
private static readonly @string transferEncodingˢᵇ = "Transfer-Encoding"u8;

// writeHeader writes a header if it was not written yet and
// detects Content-Type if needed.
//
// bytes or str are the beginning of the response body.
// We pass both to avoid unnecessarily generate garbage
// in rw.WriteString which was created for performance reasons.
// Non-nil bytes win.
internal static void writeHeader⁔(/*this*/ ref ResponseRecorder rw, slice<byte> b, @string str) {
    if (rw.wroteHeader) {
        return;
    }
    if (len(str) > 512) {
        str = str[..512];
    }

    var m = rw.Header();

    var (_, hasType) = m[contentTypeˢ, ꟷ];
    var hasTE = m.Get(transferEncodingˢ) != ""u8;
    if (!hasType && !hasTE) {
        if (b == nil) {
            b = slice<byte>(str);
        }
        m.Set(contentTypeˢ, http.DetectContentType(b));
    }

    rw.WriteHeader(200);
}

// Write implements http.ResponseWriter. The data in buf is written to
// rw.Body, if not nil.
internal static (nint, error) Write⁔(/*this*/ ref ResponseRecorder rw, slice<byte> buf) {
    // Record the write, even if we're going to return an error.
    rw.writeHeader(buf, ""u8);
    if (rw.Body != nil) {
        rw.Body.Write(buf);
    }
    if (!bodyAllowedForStatus(rw.Code)) {
        return (0, http.ErrBodyNotAllowed);
    }
    return (len(buf), default);
}

// WriteString implements [io.StringWriter]. The data in str is written
// to rw.Body, if not nil.
internal static (nint, error) WriteString⁔(/*this*/ ref ResponseRecorder rw, @string str) {
    // Record the write, even if we're going to return an error.
    rw.writeHeader(default, str);
    if (rw.Body != nil) {
        rw.Body.WriteString(str);
    }
    if (!bodyAllowedForStatus(rw.Code)) {
        return (0, http.ErrBodyNotAllowed);
    }
    return (len(str), default);
}

// bodyAllowedForStatus reports whether a given response status code
// permits a body. See RFC 7230, section 3.3.
internal static bool bodyAllowedForStatus(nint status) {
    switch (ᐧ) {
    case {} when status >= 100 && status <= 199: {
        return false;
    }
    case {} when status is 204: {
        return false;
    }
    case {} when status is 304: {
        return false;
    }}
    return true;
}

internal static void checkWriteHeaderCode(nint code) {
    // Issue 22880: require valid WriteHeader status codes.
    // For now we only enforce that it's three digits.
    // In the future we might block things over 599 (600 and above aren't defined
    // at https://httpwg.org/specs/rfc7231.html#status.codes)
    // and we might block under 200 (once we have more mature 1xx support).
    // But for now any three digits.
    //
    // We used to send "HTTP/1.1 000 0" on the wire in responses but there's
    // no equivalent bogus thing we can realistically send in HTTP/2,
    // so we'll consistently panic instead and help people find their bugs
    // early. (We can't return an error from WriteHeader even if we wanted to.)
    if (code < 100 || code > 999) {
        throw panic(fmt.Sprintf("invalid WriteHeader code %v"u8, code));
    }
}

// WriteHeader implements [http.ResponseWriter].
internal static void WriteHeader⁔(/*this*/ ref ResponseRecorder rw, nint code) {
    if (rw.wroteHeader) {
        return;
    }

    checkWriteHeaderCode(code);
    rw.Code = code;
    rw.wroteHeader = true;
    if (rw.HeaderMap == nil) {
        rw.HeaderMap = new http.Header(0);
    }
    rw.snapHeader = rw.HeaderMap.Clone();
}

// Flush implements [http.Flusher]. To test whether Flush was
// called, see rw.Flushed.
internal static void Flush⁔(/*this*/ ref ResponseRecorder rw) {
    if (!rw.wroteHeader) {
        rw.WriteHeader(200);
    }
    rw.Flushed = true;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string contentLengthˢ => ref contentLengthˢᵇ;
private static readonly @string contentLengthˢᵇ = "Content-Length"u8;
internal static ref readonly @string trailerˢ => ref trailerˢᵇ;
private static readonly @string trailerˢᵇ = "Trailer"u8;

// Result returns the response generated by the handler.
//
// The returned Response will have at least its StatusCode,
// Header, Body, and optionally Trailer populated.
// More fields may be populated in the future, so callers should
// not DeepEqual the result in tests.
//
// The Response.Header is a snapshot of the headers at the time of the
// first write call, or at the time of this call, if the handler never
// did a write.
//
// The Response.Body is guaranteed to be non-nil and Body.Read call is
// guaranteed to not return any error other than [io.EOF].
//
// Result must only be called after the handler has finished running.
internal static ж<http.Response> Result⁔(/*this*/ ж<ResponseRecorder> Ꮡrw) {
    ref var rw = ref Ꮡrw.DerefOrNull();

    if (rw.result != nil) {
        return rw.result;
    }
    if (rw.snapHeader == nil) {
        var evalᴛ1 = rw.HeaderMap.Clone();
        rw.snapHeader = evalᴛ1;
    }
    var res = Ꮡ(new http.Response(
        Proto: "HTTP/1.1",
        ProtoMajor: 1,
        ProtoMinor: 1,
        StatusCode: rw.Code,
        Header: rw.snapHeader
    ));
    rw.result = res;
    if (res.StatusCode == 0) {
        res.StatusCode = 200;
    }
    var evalᴛ2 = http.StatusText(res.StatusCode);
    var evalᴛ3 = fmt.Sprintf("%03d %s"u8, res.StatusCode, evalᴛ2);
    res.Status = evalᴛ3;
    if (rw.Body != nil) {
        var evalᴛ4 = rw.Body.Bytes();
        var evalᴛ5 = bytes.NewReader(evalᴛ4);
        var evalᴛ6 = io.NopCloser(new bytes_ReaderжReader(evalᴛ5));
        res.Body = evalᴛ6;
    } else {
        res.Body = http.NoBody;
    }
    var evalᴛ7 = res.Header.Get(contentLengthˢ);
    var evalᴛ8 = parseContentLength(evalᴛ7);
    res.ContentLength = evalᴛ8;

    {
        var (trailers, ok) = rw.snapHeader[trailerˢ, ꟷ]; if (ok) {
            res.Trailer = new http.Header(len(trailers));
            foreach (var (_, k) in range(trailers)) {
                // for k := range strings.SplitSeq(k, ",")
                var seqᴛ1 = strings.SplitSeq(k, ",");
                var rangeᴛ1 = new golib.RangeFuncState();
                var resʗ1 = res;
                seqᴛ1([GoFunc("(*ResponseRecorder).Result-range1")] (@string kΔ1) => {
                    rangeᴛ1.Enter();
                    kΔ1 = http.CanonicalHeaderKey(textproto.TrimString(kΔ1));
                    if (!httpguts.ValidTrailerHeader(kΔ1)) {
                        // Ignore since forbidden by RFC 7230, section 4.1.2.
                        return rangeᴛ1.Continue();
                    }
                    var (vv, okΔ1) = Ꮡrw.Value.HeaderMap[kΔ1, ꟷ];
                    if (!okΔ1) {
                        return rangeᴛ1.Continue();
                    }
                    var vv2 = new slice<@string>(len(vv));
                    copy(vv2, vv);
                    resʗ1.Trailer[kΔ1] = vv2;
                    return rangeᴛ1.Continue();
                });
                rangeᴛ1.Exit();
            }
        }
    }
    foreach (var (k, vv) in rw.HeaderMap) {
        if (!strings.HasPrefix(k, http.TrailerPrefix)) {
            continue;
        }
        if (res.Trailer == nil) {
            res.Trailer = new http.Header(0);
        }
        foreach (var (_, v) in range(vv)) {
            var evalᴛ9 = strings.TrimPrefix(k, http.TrailerPrefix);
            res.Trailer.Add(evalᴛ9, v);
        }
    }
    return res;
}

// parseContentLength trims whitespace from s and returns -1 if no value
// is set, or the value if it's >= 0.
//
// This a modified version of same function found in net/http/transfer.go. This
// one just ignores an invalid header.
internal static int64 parseContentLength(@string cl) {
    cl = textproto.TrimString(cl);
    if (cl == ""u8) {
        return -1;
    }
    var (n, err) = strconv.ParseUint(cl, 10, 63);
    if (err != nil) {
        return -1;
    }
    return (int64)n;
}

} // end httptest_package
