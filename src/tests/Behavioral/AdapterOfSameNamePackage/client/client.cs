namespace go.AdapterOfSameNamePackage;

using stdcrypto = crypto_package;
using mlkem = go.crypto.mlkem_package;
using errors = errors_package;
using awshttp = go.AdapterOfSameNamePackage.aws.http_package;
using crypto = go.AdapterOfSameNamePackage.kem.crypto_package;
using smithyhttp = go.AdapterOfSameNamePackage.smithy.http_package;
using go.AdapterOfSameNamePackage.kem;
using go.crypto;

partial class client_package {

public static (@string body, error err) Get(nint status) {
    @string body = default;

    switch (ᐧ) {
    case {} when status is < 200: {
        return (body, new awshttp.ResponseErrorжerror(Ꮡ(new awshttp.ResponseError(
            ΔResponseError: Ꮡ(new smithyhttp.ResponseError(Status: status, Err: errors.New("early"))),
            RequestID: "1"
        ))));
    }
    case {} when status is >= 300: {
        return (body, new http_ResponseErrorжerror(Ꮡ(new smithyhttp.ResponseError(Status: status, Err: errors.New("late")))));
    }}

    return ("ok", default);
}

public static slice<error> Codes(nint n) { return [new awshttp.Code(N: n), new http_Codeᴠerror(new smithyhttp.Code(N: n))]; }

public static slice<awshttp.Coder> Coders(nint status) {
    var s = Ꮡ(new smithyhttp.ResponseError(Status: status));
    return [new awshttp.ResponseErrorжCoder(Ꮡ(new awshttp.ResponseError(ΔResponseError: s))), new http_ResponseErrorжCoder(s)];
}

public static (stdcrypto.Encapsulator, crypto.Encapsulator) Keys(ж<mlkem.EncapsulationKey768> k) { return (new mlkem.EncapsulationKey768жEncapsulator(k), new mlkem_EncapsulationKey768жEncapsulator(k)); }

} // end client_package
