namespace go.github.com.stretchr.testify;

using http = net.http_package;
using net;

partial class http_package {

partial struct TestResponseWriter {
    public nint StatusCode;
    public @string Output;
    internal http.Header header;
}

internal static http.Header Header⁔(/*this*/ ref TestResponseWriter rw) {
    if (rw.header == nil) {
        rw.header = new http.Header(0);
    }

    return rw.header;
}

internal static (nint, error) Write⁔(/*this*/ ref TestResponseWriter rw, slice<byte> bytes) {
    if (rw.StatusCode == 0) {
        rw.WriteHeader(200);
    }

    rw.Output += ((@string)bytes);

    return (0, default);
}

internal static void WriteHeader⁔(/*this*/ ref TestResponseWriter rw, nint i) {
    rw.StatusCode = i;
}

} // end http_package
