namespace go;

using mlkem = go.crypto.mlkem_package;
using errors = errors_package;
using fmt = fmt_package;
using awshttp = AdapterOfSameNamePackage.aws.http_package;
using client = AdapterOfSameNamePackage.client_package;
using Δcrypto = AdapterOfSameNamePackage.kem.crypto_package;
using smithyhttp = AdapterOfSameNamePackage.smithy.http_package;
using AdapterOfSameNamePackage;
using AdapterOfSameNamePackage.aws;
using AdapterOfSameNamePackage.kem;
using go.crypto;

partial class main_package {

internal static partial void main() {
    foreach (var (_, status) in range(slice<nint>([100, 200, 404]))) {
        var (body, errΔ1) = client.Get(status);

        ref var s = ref heap<ж<smithyhttp.ResponseError>>(out var Ꮡs);
        ref var a = ref heap<ж<awshttp.ResponseError>>(out var Ꮡa);

        fmt.Printf("%d %q %v aws=%t smithy=%t\n"u8, status, body, errΔ1, errors.As(errΔ1, Ꮡa), errors.As(errΔ1, Ꮡs));
    }

    fmt.Println(awshttp.Wrap(500), "|", awshttp.Fail(3));

    foreach (var (_, errΔ2) in range(client.Codes(4))) {
        var (_, isAws) = errΔ2._<awshttp.Code>(ᐧ);
        var (_, isSmithy) = errΔ2._<smithyhttp.Code>(ᐧ);
        fmt.Printf("%v %T aws=%t smithy=%t\n"u8, errΔ2, errΔ2, isAws, isSmithy);
    }

    foreach (var (_, c) in range(append(client.Coders(418), awshttp.AsCoder(Ꮡ(new awshttp.ResponseError(ΔResponseError: Ꮡ(new smithyhttp.ResponseError(Status: 9)))))))) {
        var (_, isSmithy) = c._<ж<smithyhttp.ResponseError>>(ᐧ);
        fmt.Println(c.StatusCode(), isSmithy);
    }

    error err = new http_ResponseErrorжerror(Ꮡ(new smithyhttp.ResponseError(Status: 1, Err: errors.New("main"))));
    fmt.Println(err);
    err = new awshttp.ResponseErrorжerror(Ꮡ(new awshttp.ResponseError(ΔResponseError: Ꮡ(new smithyhttp.ResponseError(Status: 2, Err: errors.New("main"))), RequestID: "m")));
    fmt.Println(err);

    var (d, kerr) = mlkem.GenerateKey768();
    if (kerr != nil) {
        throw panic(kerr);
    }

    var (std, own) = client.Keys(d.EncapsulationKey());
    var (shared, @sealed) = own.Encapsulate();
    var (opened, derr) = d.Decapsulate(@sealed);
    fmt.Println(len(std.Bytes()), len(own.Bytes()), len(shared), ((sstring)shared) == ((sstring)opened), derr);

    var (_, isKey) = own._<ж<mlkem.EncapsulationKey768>>(ᐧ);
    fmt.Println(isKey, AreEqual(((any)std), ((any)own)), AreEqual(Δcrypto.New(d.EncapsulationKey()), own));
}

} // end main_package
