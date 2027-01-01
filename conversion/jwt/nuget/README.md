# nugetgo.github.com.golang-jwt.jwt.v5

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt/tree/v5.3.1) v5.3.1, built on the Go 1.26.12 standard library; not affiliated with or endorsed by the golang-jwt maintainers or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-189_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/jwt-cs/blob/nuget-5.3.1.7/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@5.3.1.7-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/jwt-cs/tree/nuget-5.3.1.7)\
[![Go module](https://img.shields.io/badge/Go_module-@v5.3.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/golang-jwt/jwt/v5@v5.3.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt/tree/v5.3.1) source to C# in [ritchiecarroll/jwt-cs](https://github.com/ritchiecarroll/jwt-cs/tree/nuget-5.3.1.7); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/jwt-cs/blob/nuget-5.3.1.7/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About golang-jwt/jwt

[golang-jwt/jwt](https://github.com/golang-jwt/jwt) is a widely used Go implementation of JSON Web Tokens. It builds, signs, parses and verifies tokens with HMAC, RSA, RSA-PSS, ECDSA and Ed25519 signing methods, checks the standard registered claims such as expiry, not-before, issuer and audience, and lets an application add claims of its own. Its request package reads a token from an HTTP request.

## Install

```
dotnet add package nugetgo.github.com.golang-jwt.jwt.v5
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using go.github.com.golang_jwt.jwt.v5;
using jwt = go.github.com.golang_jwt.jwt.v5.jwt_package;

var secret = "a secret of the server"u8.ToArray().slice();
var claims = new jwt.MapClaims(1) { ["sub"] = (@string)"ann" };
var (text, err) = jwt.NewWithClaims(new jwt.SigningMethodHMACжSigningMethod(jwt.SigningMethodHS256), claims).Value.SignedString(secret);
if (err != null) throw new Exception(err.Error());

var (token, failure) = jwt.Parse(text, _ => (secret, default!), jwt.WithValidMethods(new @string[] { "HS256" }.slice()));
Console.WriteLine(failure == null ? $"valid: {token.Value.Valid}" : failure.Error());

(_, failure) = jwt.Parse(text, _ => ("another secret"u8.ToArray().slice(), default!));
Console.WriteLine(failure.Error());
```

It prints:

```text
valid: True
token signature is invalid: signature is invalid
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- A signing method is passed in a wrapper, as in the example: `new jwt.SigningMethodHMACжSigningMethod(jwt.SigningMethodHS256)`.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v5.3.1 https://github.com/golang-jwt/jwt
cd jwt
go2cs -recurse=nuget . ../jwt-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of the golang-jwt maintainers and the contributors: [github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt). Thank you.
