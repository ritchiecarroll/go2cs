# The hand-written parts of the pages of uuid-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'Google''s Go package for creating, parsing and formatting UUIDs'
    Source  = 'https://github.com/google/uuid'
    About   = '[google/uuid](https://github.com/google/uuid) is Google''s Go package for creating, parsing and formatting universally unique identifiers. It makes random version 4 UUIDs, time-ordered version 6 and version 7 UUIDs, name-based UUIDs hashed with MD5 or SHA-1, and the older time-based and DCE Security forms, and it reads the usual text forms back. A UUID is a 16-byte array, so two values compare with == and one can serve as a map key.'
    NewCode = 'New C# code has `System.Guid`, which makes version 4 and version 7 identifiers.'
    Limits  = @(
        '`TestVersion6` fails in some runs. In uuid v1.6.0 two version 6 identifiers made right after each other can read as if time ran backwards, in Go as well; in C# it happens more often. Use version 7 when the order matters.'
    )
    Tested  = @(
        'The disclosed test, `TestVersion6`, depends on the clock: it passes in some runs and fails in others.'
    )
    Thanks  = 'The library is the work of Google Inc. and the contributors: [github.com/google/uuid](https://github.com/google/uuid). Thank you.'
}
