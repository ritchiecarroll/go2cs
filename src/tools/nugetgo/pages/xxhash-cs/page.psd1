# The hand-written parts of the pages of xxhash-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the fast hash XXH64 in Go'
    Source  = 'https://github.com/cespare/xxhash'
    AboutHead = 'About cespare/xxhash'
    About   = '[cespare/xxhash](https://github.com/cespare/xxhash) computes the 64-bit hash XXH64 of bytes or text, at once or in parts. It is for tables and checks, not for secrets.'
    NewCode = 'New C# code has `System.IO.Hashing.XxHash64`.'
    Limits  = @(
        'The package has the portable Go form, converted to C#, and not the assembly that Go uses on amd64 and arm64. The numbers are the same.'
        '4 tests count the objects that a function allocates, and the number is higher in C#. Each hash they make is Go''s.'
    )
    Tested  = @(
        'The 6 disclosed tests are those 4 and the two tests that hold them.'
    )
    Thanks  = 'The library is the work of Caleb Spare and the contributors: [github.com/cespare/xxhash](https://github.com/cespare/xxhash). Thank you.'
}
