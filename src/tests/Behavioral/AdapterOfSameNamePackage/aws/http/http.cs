namespace go.AdapterOfSameNamePackage.aws;

using errors = errors_package;
using fmt = fmt_package;
using smithyhttp = go.AdapterOfSameNamePackage.smithy.http_package;
using go.AdapterOfSameNamePackage.smithy;
using http = go.AdapterOfSameNamePackage.smithy.http_package;

partial class http_package {

partial interface Coder {
    nint StatusCode();
}

partial struct ResponseError {
    /*embed*/ public ж<go.AdapterOfSameNamePackage.smithy.http_package.ResponseError> ΔResponseError;
    public @string RequestID;
}

internal static @string Error⁔(/*this*/ ref ResponseError e) {
    var evalᴛ1 = e.ΔResponseError.Error();
    return "request "u8 + e.RequestID + ", "u8 + evalᴛ1;
}

internal static bool As⁔(/*this*/ ref ResponseError e, any target) { return errors.As(new http_ResponseErrorжerror(e.ΔResponseError), target); }

partial struct Code {
    public nint N;
}

internal static @string Error⁔(/*this*/ Code c) { return fmt.Sprint("aws code ", c.N); }

public static error Wrap(nint status) {
    return new ResponseErrorжerror(Ꮡ(new ResponseError(Ꮡ(new smithyhttp.ResponseError(Status: status, Err: errors.New("bad"))), "7")));
}

public static Coder AsCoder(ж<ResponseError> e) { return new ResponseErrorжCoder(e); }

public static error Fail(nint n) { return new Code(n); }

} // end http_package
