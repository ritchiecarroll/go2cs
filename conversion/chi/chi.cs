namespace go.github.com.go_chi.chi.v5;

using http = net.http_package;
using net;

partial class chi_package {

public static ж<Mux> NewRouter() {
    return NewMux();
}

partial interface Router :
    http.Handler,
    Routes
{
    void Use(params variadic<Func<http.Handler, http.Handler>> middlewaresʗp);
    Router With(params variadic<Func<http.Handler, http.Handler>> middlewaresʗp);
    Router Group(Action<Router> fn);
    Router Route(@string pattern, Action<Router> fn);
    void Mount(@string pattern, http.Handler h);
    void Handle(@string pattern, http.Handler h);
    void HandleFunc(@string pattern, http.HandlerFunc h);
    void Method(@string method, @string pattern, http.Handler h);
    void MethodFunc(@string method, @string pattern, http.HandlerFunc h);
    void Connect(@string pattern, http.HandlerFunc h);
    void Delete(@string pattern, http.HandlerFunc h);
    void Get(@string pattern, http.HandlerFunc h);
    void Head(@string pattern, http.HandlerFunc h);
    void Options(@string pattern, http.HandlerFunc h);
    void Patch(@string pattern, http.HandlerFunc h);
    void Post(@string pattern, http.HandlerFunc h);
    void Put(@string pattern, http.HandlerFunc h);
    void Query(@string pattern, http.HandlerFunc h);
    void Trace(@string pattern, http.HandlerFunc h);
    void NotFound(http.HandlerFunc h);
    void MethodNotAllowed(http.HandlerFunc h);
}

partial interface Routes {
    slice<Route> Routes();
    Middlewares Middlewares();
    bool Match(ж<Context> rctx, @string method, @string path);
    @string Find(ж<Context> rctx, @string method, @string path);
}

partial struct Middlewares /*[]Func<global::go.net.http_package.Handler, global::go.net.http_package.Handler>*/;

} // end chi_package
