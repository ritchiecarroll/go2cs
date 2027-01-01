namespace go.github.com.go_chi.chi.v5;

using http = net.http_package;
using net;

partial class chi_package {

public static Middlewares Chain(params variadic<Func<http.Handler, http.Handler>> middlewaresʗp) {
    var middlewares = middlewaresʗp.slice();

    return (Middlewares)middlewares;
}

internal static http.Handler Handler⁔(/*this*/ Middlewares mws, http.Handler h) {
    return new ChainHandlerжHandler(Ꮡ(new ChainHandler(h, chain(mws, h), mws)));
}

internal static http.Handler HandlerFunc⁔(/*this*/ Middlewares mws, http.HandlerFunc h) {
    return new ChainHandlerжHandler(Ꮡ(new ChainHandler(new http_HandlerFuncᴠHandler(h), chain(mws, new http_HandlerFuncᴠHandler(h)), mws)));
}

partial struct ChainHandler {
    public http.Handler Endpoint;
    internal http.Handler chain;
    public Middlewares Middlewares;
}

internal static partial void ServeHTTP⁔(/*this*/ ref ChainHandler c, http.ResponseWriter w, ж<http.Request> r) {
    c.chain.ServeHTTP(w, r);
}

internal static http.Handler chain(slice<Func<http.Handler, http.Handler>> middlewares, http.Handler endpoint) {
    if (len(middlewares) == 0) {
        return endpoint;
    }

    var h = middlewares[len(middlewares) - 1](endpoint);
    for (nint i = len(middlewares) - 2; i >= 0; i--) {
        h = middlewares[i](h);
    }

    return h;
}

} // end chi_package
