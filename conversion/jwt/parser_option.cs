namespace go.github.com.golang_jwt.jwt.v5;

using time = time_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class jwt_package {

public delegate void ParserOption(ж<Parser> _);

public static ParserOption WithValidMethods(slice<@string> methods) {
    var methodsʗ1 = methods;
    return [GoFunc("WithValidMethods.func1")] (ж<Parser> p) => {
        p.validMethods = methodsʗ1;
    };
}

public static ParserOption WithJSONNumber() {
    return [GoFunc("WithJSONNumber.func1")] (ж<Parser> p) => {
        p.useJSONNumber = true;
    };
}

public static ParserOption WithoutClaimsValidation() {
    return [GoFunc("WithoutClaimsValidation.func1")] (ж<Parser> p) => {
        p.skipClaimsValidation = true;
    };
}

public static ParserOption WithLeeway(time.Duration leeway) {
    return [GoFunc("WithLeeway.func1")] (ж<Parser> p) => {
        p.validator.leeway = leeway;
    };
}

public static ParserOption WithTimeFunc(Func<time.Time> f) {
    return [GoFunc("WithTimeFunc.func1")] (ж<Parser> p) => {
        p.validator.timeFunc = f;
    };
}

public static ParserOption WithIssuedAt() {
    return [GoFunc("WithIssuedAt.func1")] (ж<Parser> p) => {
        p.validator.verifyIat = true;
    };
}

public static ParserOption WithExpirationRequired() {
    return [GoFunc("WithExpirationRequired.func1")] (ж<Parser> p) => {
        p.validator.requireExp = true;
    };
}

public static ParserOption WithNotBeforeRequired() {
    return [GoFunc("WithNotBeforeRequired.func1")] (ж<Parser> p) => {
        p.validator.requireNbf = true;
    };
}

public static ParserOption WithAudience(params ꓸꓸꓸstring audʗp) {
    var aud = audʗp.slice();

    var audʗ1 = aud;
    return [GoFunc("WithAudience.func1")] (ж<Parser> p) => {
        p.validator.expectedAud = audʗ1;
    };
}

public static ParserOption WithAllAudiences(params ꓸꓸꓸstring audʗp) {
    var aud = audʗp.slice();

    var audʗ1 = aud;
    return [GoFunc("WithAllAudiences.func1")] (ж<Parser> p) => {
        p.validator.expectedAud = audʗ1;
        p.validator.expectAllAud = true;
    };
}

public static ParserOption WithIssuer(@string iss) {
    return [GoFunc("WithIssuer.func1")] (ж<Parser> p) => {
        p.validator.expectedIss = iss;
    };
}

public static ParserOption WithSubject(@string sub) {
    return [GoFunc("WithSubject.func1")] (ж<Parser> p) => {
        p.validator.expectedSub = sub;
    };
}

public static ParserOption WithPaddingAllowed() {
    return [GoFunc("WithPaddingAllowed.func1")] (ж<Parser> p) => {
        p.decodePaddingAllowed = true;
    };
}

public static ParserOption WithStrictDecoding() {
    return [GoFunc("WithStrictDecoding.func1")] (ж<Parser> p) => {
        p.decodeStrict = true;
    };
}

} // end jwt_package
