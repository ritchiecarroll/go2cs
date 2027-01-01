namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strconv = strconv_package;
using time = time_package;
using go.net;
using ꓸꓸꓸstring = variadic<@string>;

partial class middleware_package {

public static Func<http.Handler, http.Handler> Deprecation(time.Time deprecatedAt, params ꓸꓸꓸstring linksʗp) {
    var links = linksʗp.slice();

    if (deprecatedAt.IsZero()) {
        throw panic("middleware.Deprecation: deprecatedAt must not be zero");
    }

    @string value = "@"u8 + strconv.FormatInt(deprecatedAt.Unix(), 10);

    var linksʗ1 = links;
    return [GoFunc("Deprecation.func1")] (http.Handler next) => {
        var linksʗ2 = linksʗ1;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("Deprecation.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            w.Header().Set("Deprecation", value);

            foreach (var (_, link) in range(linksʗ2)) {
                w.Header().Add("Link", link);
            }
            next.ServeHTTP(w, r);
        }));
    };
}

} // end middleware_package
