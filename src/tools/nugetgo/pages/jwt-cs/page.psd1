# The hand-written parts of the pages of jwt-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go library that signs, reads and checks JSON Web Tokens'
    Source  = 'https://github.com/golang-jwt/jwt'
    AboutHead = 'About golang-jwt/jwt'
    About   = '[golang-jwt/jwt](https://github.com/golang-jwt/jwt) is a widely used Go implementation of JSON Web Tokens. It builds, signs, parses and verifies tokens with HMAC, RSA, RSA-PSS, ECDSA and Ed25519 signing methods, checks the standard registered claims such as expiry, not-before, issuer and audience, and lets an application add claims of its own. Its request package reads a token from an HTTP request.'
    Limits  = @(
        'A signing method is passed in a wrapper, as in the example: `new jwt.SigningMethodHMACжSigningMethod(jwt.SigningMethodHS256)`.'
    )
    Thanks  = 'The library is the work of the golang-jwt maintainers and the contributors: [github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt). Thank you.'
}
