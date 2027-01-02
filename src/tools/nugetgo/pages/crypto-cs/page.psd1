# The hand-written parts of the pages of crypto-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the Go project''s further packages for cryptography'
    Source  = 'https://github.com/golang/crypto'
    About   = '[golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto) has what Go''s own crypto packages leave out: SSH as client and server, the password hashes bcrypt, scrypt and argon2, ChaCha20-Poly1305, and certificates by ACME, the protocol of Let''s Encrypt.'
    NewCode = 'New C# code has `System.Security.Cryptography`, and SSH.NET for SSH.'
    Limits  = @(
        'The ciphers and hashes run in their portable Go form, converted to C#. They can be much slower than Go''s, which are written in assembly for the processor.'
        'The package has not been reviewed for use with secrets. It gives the results of Go''s tests, and nobody has measured whether its time depends on a key.'
    )
    Tested  = @(
        'The disclosed test makes a slice of 4 GB over one variable, which .NET has no room for.'
    )
    Thanks  = 'The library is the work of The Go Authors: [golang.org/x/crypto](https://github.com/golang/crypto). Thank you.'
}
