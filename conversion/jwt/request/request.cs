namespace go.github.com.golang_jwt.jwt.v5;

using http = net.http_package;
using jwt = go.github.com.golang_jwt.jwt.v5.jwt_package;
using go.github.com.golang_jwt.jwt.v5;
using net;
using ꓸꓸꓸParseFromRequestOption = variadic<request_package.ParseFromRequestOption>;

partial class request_package {

public static (ж<jwt.Token> token, error err) ParseFromRequest(ж<http.Request> req, Extractor extractor, jwt.Keyfunc keyFunc, params ꓸꓸꓸParseFromRequestOption optionsʗp) {
    error err = default;
    var options = optionsʗp.sslice();

    var p = Ꮡ(new fromRequestParser(req, extractor, default, nil));

    foreach (var (_, option) in range(options)) {
        option(p);
    }

    if (p.claims == nil) {
        p.claims = new jwt.MapClaims(new map<@string, any>{});
    }
    if (p.parser == nil) {
        p.parser = Ꮡ(new jwt.Parser());
    }

    (var tokenString, err) = p.extractor.ExtractToken(req);
    if (err != nil) {
        return (default, err);
    }

    return p.parser.ParseWithClaims(tokenString, p.claims, keyFunc);
}

public static (ж<jwt.Token> token, error err) ParseFromRequestWithClaims(ж<http.Request> req, Extractor extractor, jwt.Claims claims, jwt.Keyfunc keyFunc) {
    return ParseFromRequest(req, extractor, keyFunc, WithClaims(claims));
}

public partial struct fromRequestParser {
    internal ж<http.Request> req;
    internal Extractor extractor;
    internal jwt.Claims claims;
    internal ж<jwt.Parser> parser;
}

public delegate void ParseFromRequestOption(ж<fromRequestParser> _);

public static ParseFromRequestOption WithClaims(jwt.Claims claims) {
    return [GoFunc("WithClaims.func1")] (ж<fromRequestParser> p) => {
        p.claims = claims;
    };
}

public static ParseFromRequestOption WithParser(ж<jwt.Parser> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    return [GoFunc("WithParser.func1")] (ж<fromRequestParser> p) => {
        p.parser = Ꮡparser;
    };
}

} // end request_package
