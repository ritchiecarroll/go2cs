namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using time = time_package;
using go.net;
using ꓸꓸꓸstring = variadic<@string>;

partial class middleware_package {

public static Func<http.Handler, http.Handler> Sunset(time.Time sunsetAt, params ꓸꓸꓸstring linksʗp) {
    var links = linksʗp.slice();

    if (sunsetAt.IsZero()) {
        throw panic("middleware.Sunset: sunsetAt must not be zero");
    }

    var linksʗ1 = links;
    var sunsetAtʗ1 = sunsetAt;
    return [GoFunc("Sunset.func1")] (http.Handler next) => {
        var linksʗ2 = linksʗ1;
        var sunsetAtʗ2 = sunsetAtʗ1;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("Sunset.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            w.Header().Set("Sunset", sunsetAtʗ2.UTC().Format(http.TimeFormat));

            foreach (var (_, link) in range(linksʗ2)) {
                w.Header().Add("Link", link);
            }
            next.ServeHTTP(w, r);
        }));
    };
}

} // end middleware_package
