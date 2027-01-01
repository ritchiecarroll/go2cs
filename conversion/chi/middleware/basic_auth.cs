namespace go.github.com.go_chi.chi.v5;

using subtle = crypto.subtle_package;
using fmt = fmt_package;
using http = go.net.http_package;
using crypto;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> BasicAuth(@string realm, map<@string, @string> creds) {
    var credsʗ1 = creds;
    return [GoFunc("BasicAuth.func1")] (http.Handler next) => {
        var credsʗ2 = credsʗ1;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("BasicAuth.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            var (user, pass, ok) = r.BasicAuth();
            if (!ok) {
                basicAuthFailed(w, realm);
                return;
            }

            var (credPass, credUserOk) = credsʗ2[user, ꟷ];
            if (!credUserOk || subtle.ConstantTimeCompare(slice<byte>(pass), slice<byte>(credPass)) != 1) {
                basicAuthFailed(w, realm);
                return;
            }

            next.ServeHTTP(w, r);
        }));
    };
}

internal static partial void basicAuthFailed(http.ResponseWriter w, @string realm) {
    w.Header().Add("WWW-Authenticate", fmt.Sprintf(@"Basic realm=""%s"""u8, realm));
    w.WriteHeader(http.StatusUnauthorized);
}

} // end middleware_package
