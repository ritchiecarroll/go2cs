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

namespace go.go.uber.org;

using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using http = net.http_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using encoding;
using global::go.go.uber.org.zap;
using net;

partial class zap_package {

internal static partial void ServeHTTP⁔(/*this*/ AtomicLevel lvl, http.ResponseWriter w, ж<http.Request> r) {
    var err = lvl.serveHTTP(w, r); if (err != nil) {
        w.WriteHeader(http.StatusInternalServerError);
        (_, _) = fmt.Fprintf(http_ResponseWriterᴠWriter.ᐧFrom(w), "internal error: %v"u8, err);
    }
}

internal partial struct serveHTTP_errorResponse /*dyn*/ {
    public @string Error; /*`json:"error"`*/
}

internal partial struct serveHTTP_payload /*dyn*/ {
    public zapcore.Level Level; /*`json:"level"`*/
}

internal static error serveHTTP⁔(/*this*/ AtomicLevel lvl, http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var enc = json.NewEncoder(http_ResponseWriterᴠWriter.ᐧFrom(w));

    var exprᴛ1 = r.Method;
    switch (ᐧ) {
    case {} when exprᴛ1 == http.MethodGet: {
        return enc.Encode(new serveHTTP_payload(Level: lvl.Level()));
    }
    case {} when exprᴛ1 == http.MethodPut: {
        var (requestedLvl, err) = decodePutRequest(r.Header.Get("Content-Type"), Ꮡr);
        if (err != nil) {
            w.WriteHeader(http.StatusBadRequest);
            return enc.Encode(new serveHTTP_errorResponse(Error: err.Error()));
        }
        lvl.SetLevel(requestedLvl);
        return enc.Encode(new serveHTTP_payload(Level: lvl.Level()));
    }
    default: {
        w.WriteHeader(http.StatusMethodNotAllowed);
        return enc.Encode(new serveHTTP_errorResponse(
            Error: "Only GET and PUT are supported."
        ));
    }}

}

internal static (zapcore.Level, error) decodePutRequest(@string contentType, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (contentType == "application/x-www-form-urlencoded"u8) {
        return decodePutURL(Ꮡr);
    }
    return decodePutJSON(r.Body);
}

internal static (zapcore.Level, error) decodePutURL(ж<http.Request> r) {
    @string lvl = r.FormValue("level");
    if (lvl == ""u8) {
        return (0, errors.New("must specify logging level"));
    }
    ref var l = ref heap(new zapcore.Level(), out var Ꮡl);
    var err = Ꮡl.UnmarshalText(slice<byte>(lvl)); if (err != nil) {
        return (0, err);
    }
    return (l, default);
}

internal partial struct decodePutJSON_pld /*dyn*/ {
    public ж<zapcore.Level> Level; /*`json:"level"`*/
}

internal static (zapcore.Level, error) decodePutJSON(io.Reader body) {
    ref var pld = ref heap(new decodePutJSON_pld(), out var Ꮡpld);
    var err = json.NewDecoder(body).Decode(Ꮡpld); if (err != nil) {
        return (0, fmt.Errorf("malformed request body: %v"u8, err));
    }
    if (pld.Level == nil) {
        return (0, errors.New("must specify logging level"));
    }
    return (pld.Level.Value, default);
}

} // end zap_package
