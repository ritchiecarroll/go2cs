# The hand-written parts of the pages of edwards25519-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the arithmetic of the curve under Ed25519, in Go'
    Source  = 'https://github.com/FiloSottile/edwards25519'
    AboutHead = 'About filippo.io/edwards25519'
    About   = '[filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519) is the arithmetic of the curve under Ed25519: points, scalars and, in its package field, the field elements. It is for a protocol that needs more than signing and verifying, which crypto/ed25519 does. The Go original is written to run in constant time; the C# has not been measured for that, so do not rely on it where a secret must not show in the time an operation takes.

2 of the module''s 81 tests are disclosed: they ask for no memory allocation at all, and the C# allocates where Go does not. The results of the calculations are equal.'
    Limits  = @(
        'The Go original is written to run in constant time. The C# has not been measured for that: do not use it where the time an operation takes could show a secret.'
        'Two tests differ: they ask for no memory allocation at all, and the C# allocates. The results of the calculations are equal.'
    )
    Thanks  = 'The library is the work of The Go Authors: [filippo.io/edwards25519](https://github.com/FiloSottile/edwards25519). Thank you.'
}
