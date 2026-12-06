namespace go;

using fmt = fmt_package;
using Δio = io_package;
using Δnet = net_package;
using http = go.net.http_package;
using httptest = go.net.http.httptest_package;
using strings = strings_package;
using go.net;
using go.net.http;

partial class main_package {

partial interface Served {
    void ServeHTTP(http.ResponseWriter w, ж<http.Request> r);
}

partial interface Stream :
    Δio.Reader,
    Δio.Writer
{
}

internal static partial void main() {
    var hf = new http.HandlerFunc([GoFunc("main.func1")] (http.ResponseWriter wΔ1, ж<http.Request> r) => {
        Δio.WriteString(http_ResponseWriterᴠWriter.ᐧFrom(wΔ1), "hello "u8 + r.URL.Path);
    });
    http.Handler h = new http_HandlerFuncᴠHandler(hf);
    Served s = http_HandlerᴠServed.ᐧFrom(h);
    var h2 = ServedᴠHandler.ᐧFrom(s);
    http.Handler h3 = ServedᴠHandler.ᐧFrom(s);
    fmt.Printf("%%T: %T %T %T %T\n"u8, h, s, h2, h3);
    var (_, isFunc) = h2._ᶠ<http.HandlerFunc>(ᐧ);
    fmt.Println("assert func:", isFunc);
    foreach (var (i, hh) in range(slice<http.Handler>([h, h2, h3]))) {
        var rec = httptest.NewRecorder();
        hh.ServeHTTP(new httptest_ResponseRecorderжResponseWriter(rec), httptest.NewRequest("GET", fmt.Sprintf("/p%d"u8, i), default));
        fmt.Println("call:", rec.Body.String());
    }
    var hʗ1 = h;
    var h2ʗ1 = h2;
    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func2.1")] () => {
            fmt.Println("compare:", recover());
        }, ref ᒐ);
        fmt.Println("eq:", AreEqual(h2ʗ1, hʗ1));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    http.Handler nh = default;
    Served ns = http_HandlerᴠServed.ᐧFrom(nh);
    fmt.Println("nil chain:", ns == nil, ServedᴠHandler.ᐧFrom(ns) == nil);

    var (c1, c2) = Δnet.Pipe();
    Stream st = net_ConnᴠStream.ᐧFrom(c2);
    var done = new channel<@string>(0);
    var doneʗ1 = done;
    var stʗ1 = st;
    goǃ([GoFunc("main.func3")] () => {
        ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);
        var (nΔ1, errΔ1) = Δio.Copy(new strings_BuilderжWriter(Ꮡsb), (Δio.Reader)stʗ1);
        var evalᴛ1 = sb.String();
        var evalᴛ2 = fmt.Sprint(nΔ1, " ", errΔ1, " ", evalᴛ1);
        doneʗ1.ᐸꟷ(evalᴛ2);
    });
    Δio.Writer w = net_ConnᴠWriter.ᐧFrom(c1);
    Stream ws = net_ConnᴠStream.ᐧFrom(c1);
    var (n, err) = Δio.Copy((Δio.Writer)ws, new strings_ReaderжReader(strings.NewReader("over the pipe")));
    fmt.Println("copied:", n, err, AreEqual(w, net_ConnᴠWriter.ᐧFrom(c1)));
    c1.Close();
    fmt.Println("received:", ᐸꟷ(done));
    Δnet.Conn conn = c2;
    fmt.Println("conn eq:", AreEqual(((Δio.Reader)st), net_ConnᴠReader.ᐧFrom(conn)));
    c2.Close();
}

} // end main_package
